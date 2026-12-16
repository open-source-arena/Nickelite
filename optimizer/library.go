package main

import (
	"database/sql"
	"errors"

	_ "github.com/mattn/go-sqlite3"
)

// Only copy book-level data. Nickel owns the new chapter rows, MIME type,
// image ID and all renderer-dependent addresses.
const fields = `Title,Attribution,Subtitle,Series,SeriesNumber,SeriesID,SeriesNumberFloat,DateAdded,DateLastRead,ReadStatus,___PercentRead,TimeSpentReading,TimesStartedReading,FirstTimeReading,LastTimeStartedReading,LastTimeFinishedReading`
const position = `ChapterIDBookmarked,ParagraphBookmarked,BookmarkWordOffset,CurrentChapterProgress`
const active = `lower(_IsDeleted) IN ('false','0')`
const eligible = `BookID IS NULL AND ContentType=6 AND IsDownloaded=1 AND isAdobeDrm=0 AND isLcpEpub=0`
const epub = "application/epub+zip"
const kepubMime = "application/x-kobo-epub+zip"

func require(tx *sql.Tx, query string, args ...any) error {
	var ok bool
	if err := tx.QueryRow("SELECT "+query, args...).Scan(&ok); err != nil {
		return err
	}
	if !ok {
		return errors.New("library verification failed")
	}
	return nil
}

func validBook(tx *sql.Tx, id, mime string) error {
	return require(tx, `count(*)=1 FROM content WHERE ContentID=? AND MimeType=? AND `+eligible, id, mime)
}

// Compare sets in both directions. Counting links alone accepts a different
// collection, and a dangling ShelfContent link is not a usable collection.
func verify(tx *sql.Tx, id string) error {
	// Only the original can use its locators. Never discard the snapshot
	// after a rollback if a conflicting bookmark or event was skipped.
	if err := require(tx, `NOT EXISTS (SELECT 1 FROM saved.book WHERE ContentID=?1) OR (
		NOT EXISTS (SELECT `+position+` FROM saved.book EXCEPT SELECT `+position+` FROM content WHERE ContentID=?1)
		AND NOT EXISTS (SELECT * FROM saved.Bookmark EXCEPT SELECT * FROM main.Bookmark WHERE VolumeID=?1)
		AND NOT EXISTS (SELECT * FROM saved.Event EXCEPT SELECT * FROM main.Event WHERE ContentID=?1))`, id); err != nil {
		return err
	}
	for _, pair := range [][2]string{
		{`SELECT ` + fields + ` FROM saved.book`, `SELECT ` + fields + ` FROM content WHERE ContentID=?1`},
		{`SELECT * FROM prefs`, `SELECT * FROM content_settings WHERE ContentID=?1`},
	} {
		a, b := pair[0], pair[1]
		if err := require(tx, `NOT EXISTS (`+a+` EXCEPT `+b+`) AND NOT EXISTS (`+b+` EXCEPT `+a+`)`, id); err != nil {
			return err
		}
	}
	return verifyShelves(tx, id)
}

func verifyShelves(tx *sql.Tx, id string) error {
	const saved = `SELECT ShelfName FROM saved.links WHERE ` + active
	const live = `SELECT ShelfName FROM ShelfContent WHERE ContentID=?1 AND ` + active
	return require(tx, `NOT EXISTS (`+saved+` EXCEPT `+live+` AND ShelfName IN (SELECT Name FROM Shelf WHERE `+active+`))
		AND NOT EXISTS (`+live+` EXCEPT `+saved+`)`, id)
}

func transaction(db *sql.DB, fn func(*sql.Tx) error) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func vacant(tx *sql.Tx, id string) error {
	for _, table := range []string{"content", "ShelfContent", "content_settings", "Event", "Bookmark"} {
		key := "ContentID"
		if table == "Bookmark" {
			key = "VolumeID"
		}
		if err := require(tx, `NOT EXISTS (SELECT 1 FROM main.`+table+` WHERE `+key+`=?)`, id); err != nil {
			return err
		}
	}
	return nil
}

// USB-visible snapshots are not trusted. Check the owner of every row and
// column order before reusing the original-format rollback transaction.
func loadReading(db *sql.DB, path, id string) error {
	if _, err := db.Exec(`PRAGMA trusted_schema=OFF`); err != nil {
		return err
	}
	if _, err := db.Exec(`ATTACH DATABASE ? AS saved`, "file:"+path+"?mode=ro&immutable=1"); err != nil {
		return err
	}
	return transaction(db, func(tx *sql.Tx) error {
		if err := require(tx, `count(*)=5 AND sum(type='table' AND sql LIKE 'CREATE TABLE %')=5 FROM saved.sqlite_master`); err != nil {
			return err
		}
		if err := require(tx, `count(*)=1 AND min(ContentID COLLATE BINARY IS ?)=1 FROM saved.book`, id); err != nil {
			return err
		}
		for _, pair := range [][2]string{{"links", "ShelfContent"}, {"settings", "content_settings"}, {"Bookmark", "Bookmark"}, {"Event", "Event"}} {
			key := "ContentID"
			if pair[0] == "Bookmark" {
				key = "VolumeID"
			}
			if err := require(tx, `NOT EXISTS(SELECT 1 FROM saved.`+pair[0]+` WHERE `+key+` COLLATE BINARY IS NOT ?)`, id); err != nil {
				return err
			}
			if err := require(tx, `NOT EXISTS(SELECT cid,lower(name) FROM pragma_table_info(?,'main') EXCEPT SELECT cid,lower(name) FROM pragma_table_info(?,'saved'))`, pair[1], pair[0]); err != nil {
				return err
			}
		}
		if err := require(tx, `NOT EXISTS(SELECT 1 FROM saved.links WHERE ShelfName IS NULL OR _IsDeleted IS NULL OR lower(_IsDeleted) NOT IN ('0','1','true','false'))`); err != nil {
			return err
		}
		_, err := tx.Exec(`CREATE TEMP TABLE prefs AS SELECT * FROM saved.settings`)
		return err
	})
}

func snapshot(db *sql.DB, old, mime, next, path string) error {
	if _, err := db.Exec(`ATTACH DATABASE ? AS saved`, path); err != nil {
		return err
	}
	return transaction(db, func(tx *sql.Tx) error {
		if err := validBook(tx, old, mime); err != nil {
			return err
		}
		if next != "" {
			if err := vacant(tx, next); err != nil {
				return err
			}
		}
		for _, q := range []string{
			`CREATE TABLE saved.book AS SELECT ContentID,` + fields + `,` + position + ` FROM content WHERE ContentID=?`,
			`CREATE TABLE saved.links AS SELECT * FROM ShelfContent WHERE ContentID=?`,
			`CREATE TABLE saved.settings AS SELECT * FROM content_settings WHERE ContentID=?`,
			`CREATE TABLE saved.Bookmark AS SELECT * FROM main.Bookmark WHERE VolumeID=?`,
			`CREATE TABLE saved.Event AS SELECT * FROM main.Event WHERE ContentID=?`,
		} {
			if _, err := tx.Exec(q, old); err != nil {
				return err
			}
		}
		if err := require(tx, `NOT EXISTS (SELECT 1 FROM saved.links WHERE ShelfName IS NULL OR _IsDeleted IS NULL OR lower(_IsDeleted) NOT IN ('0','1','true','false'))`); err != nil {
			return err
		}
		if _, err := tx.Exec(`CREATE TEMP TABLE prefs AS SELECT * FROM saved.settings`); err != nil {
			return err
		}
		return verify(tx, old)
	})
}

func restore(tx *sql.Tx, id string, original bool) error {
	cols := fields
	if original {
		cols += "," + position
	}
	if _, err := tx.Exec(`UPDATE content SET (`+cols+`)=(SELECT `+cols+` FROM saved.book) WHERE ContentID=?`, id); err != nil {
		return err
	}
	if original {
		for _, q := range []string{`INSERT OR IGNORE INTO main.Bookmark SELECT * FROM saved.Bookmark`, `INSERT OR IGNORE INTO main.Event SELECT * FROM saved.Event`, `INSERT OR IGNORE INTO ShelfContent SELECT * FROM saved.links`} {
			if _, err := tx.Exec(q); err != nil {
				return err
			}
		}
	} else {
		if _, err := tx.Exec(`INSERT INTO ShelfContent(ShelfName,ContentId,DateModified,_IsDeleted,_IsSynced) SELECT ShelfName,?,DateModified,'false','false' FROM saved.links WHERE `+active, id); err != nil {
			return err
		}
	}
	// Retain every preference, including columns added by the firmware. Keep
	// the recovery copy keyed to the original, not the new path.
	if _, err := tx.Exec(`UPDATE prefs SET ContentID=?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT OR REPLACE INTO content_settings SELECT * FROM prefs`); err != nil {
		return err
	}
	return verify(tx, id)
}
