package main

import (
	"archive/zip"
	"bytes"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

func TestDownloadPaths(t *testing.T) {
	for _, rel := range []string{".kobo/google_drive/Novels/Example.epub", ".kobo/dropbox/Example.EPUB"} {
		if !epubPath(rel) {
			t.Errorf("refused download %q", rel)
		}
	}
	for _, rel := range []string{".kobo/Example.epub", ".kobo/google_drive2/Example.epub", ".kobo/dropbox/.private/Example.epub", ".kobo/google_drive/../Example.epub", ".kobo/dropbox/Example.kepub.epub", ".adds/Example.epub", "Books/.hidden/Example.epub"} {
		if epubPath(rel) {
			t.Errorf("accepted %q", rel)
		}
	}
}

func TestOptimize(t *testing.T) {
	for _, scenario := range []string{"google_drive", "dropbox", "cloud rollback", "cloud conflict", "cloud symlink", "cloud offline", "convert", "delete", "restore interruption", "restore collision", "restore lost link", "cloud legacy", "conflict", "broken", "DRM", "scan failed", "wrong import", "missing shelf", "lost link", "changed source", "locked", "interrupted", "rollback failed", "stale rollback", "changed output", "bookmark conflict"} {
		t.Run(scenario, func(t *testing.T) {
			root := t.TempDir()
			src := filepath.Join(root, "A & B's book.epub")
			dst := src[:len(src)-5] + ".kepub.epub"
			check := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			input, e := os.ReadFile("../docs/test-fixtures/000-NickelMenuNG-6.0.279225-20261027.epub")
			check(e)
			check(os.Mkdir(filepath.Join(root, ".kobo"), 0700))
			cloud := scenario == "google_drive" || scenario == "dropbox" || strings.HasPrefix(scenario, "cloud ")
			if cloud {
				provider := "google_drive"
				if scenario == "dropbox" {
					provider = scenario
				}
				src = filepath.Join(root, ".kobo", provider, "Novels", filepath.Base(src))
				dst = filepath.Join(root, "Nickelite", provider, "Novels", filepath.Base(dst))
				check(os.MkdirAll(filepath.Dir(src), 0700))
			}
			old, newID := "file://"+src, "file://"+dst
			if scenario == "broken" {
				input = []byte("broken")
			}
			check(os.WriteFile(src, input, 0600))
			db, e := sql.Open("sqlite3", filepath.Join(root, ".kobo/KoboReader.sqlite"))
			check(e)
			defer db.Close()
			exec := func(q string, args ...any) { t.Helper(); _, e := db.Exec(q, args...); check(e) }
			exec(`CREATE TABLE content(ContentID TEXT PRIMARY KEY,BookID TEXT,ContentType INT DEFAULT 6,MimeType TEXT DEFAULT 'application/epub+zip',IsDownloaded INT DEFAULT 1,isAdobeDrm INT DEFAULT 0,isLcpEpub INT DEFAULT 0,Title,Attribution,Subtitle,Series,SeriesNumber,SeriesID,SeriesNumberFloat,DateAdded,DateLastRead,ReadStatus,___PercentRead,TimeSpentReading,TimesStartedReading,FirstTimeReading,LastTimeStartedReading,LastTimeFinishedReading,ChapterIDBookmarked,ParagraphBookmarked,BookmarkWordOffset,CurrentChapterProgress);
   CREATE TABLE Shelf(Name TEXT PRIMARY KEY,_IsDeleted BOOL);INSERT INTO Shelf VALUES ('A','false'),('B','false');
   CREATE TABLE ShelfContent(ShelfName TEXT,ContentId TEXT,DateModified TEXT,_IsDeleted BOOL,_IsSynced BOOL,PRIMARY KEY(ShelfName,ContentId));
   CREATE TABLE Bookmark(VolumeID TEXT,BookmarkID TEXT PRIMARY KEY,Text TEXT);
   CREATE TABLE Event(ContentID TEXT,EventType INT,PRIMARY KEY(ContentID,EventType));
   CREATE TABLE content_settings(ContentID TEXT,ContentType INT,ReadingFontSize INT,PRIMARY KEY(ContentID,ContentType));`)
			for _, id := range []string{old, "control"} {
				exec(`INSERT INTO content(ContentID,ReadStatus,___PercentRead,TimeSpentReading,ChapterIDBookmarked,Series) VALUES (?,1,37,654,'point(locator)','Test')`, id)
				exec(`INSERT INTO ShelfContent VALUES('A',?,'stamp','false','true'),('B',?,'stamp',0,0),('gone',?,'stamp','true',0)`, id, id, id)
				exec(`INSERT INTO content_settings VALUES(?,6,29)`, id)
				exec(`INSERT INTO Bookmark VALUES(?,?,'note')`, id, id)
			}
			switch scenario {
			case "cloud offline":
				exec("UPDATE content SET IsDownloaded=0 WHERE ContentID=?", old)
			case "cloud symlink":
				check(os.Symlink(filepath.Join(root, ".kobo"), filepath.Join(root, "Nickelite")))
			case "cloud conflict":
				check(os.MkdirAll(filepath.Dir(dst), 0700))
				check(os.WriteFile(dst, []byte("occupied"), 0600))
			case "cloud rollback":
				exec(`CREATE TRIGGER lose AFTER INSERT ON ShelfContent WHEN NEW.ContentId LIKE '%kepub.epub' BEGIN DELETE FROM ShelfContent WHERE ContentId=NEW.ContentId; END`)
			case "conflict":
				check(os.WriteFile(dst, []byte("occupied"), 0600))
			case "DRM":
				exec("UPDATE content SET isAdobeDrm=1 WHERE ContentID=?", old)
			case "locked":
				exec("BEGIN IMMEDIATE")
				defer db.Exec("ROLLBACK")
			}
			calls := 0
			scan := func() error {
				calls++
				if scenario == "scan failed" && calls == 1 {
					return errors.New("scan failed")
				}
				if calls == 1 {
					z, e := zip.OpenReader(dst)
					check(e)
					defer z.Close()
					exec(`INSERT INTO content(ContentID,MimeType) VALUES (?,'application/x-kobo-epub+zip')`, newID)
					switch scenario {
					case "wrong import":
						exec("UPDATE content SET MimeType='bad' WHERE ContentID=?", newID)
					case "missing shelf":
						exec("DELETE FROM Shelf WHERE Name='A'")
					case "changed source":
						check(os.WriteFile(src, []byte("new input"), 0600))
					}
				} else {
					for _, pair := range [][2]string{{src, old}, {dst, newID}} {
						if _, e := os.Stat(pair[0]); os.IsNotExist(e) {
							for _, table := range []string{"content", "content_settings", "ShelfContent"} {
								exec("DELETE FROM "+table+" WHERE ContentID=?", pair[1])
							}
							exec("DELETE FROM Bookmark WHERE VolumeID=?", pair[1])
						} else {
							mime := epub
							if pair[1] == newID {
								mime = kepubMime
							}
							exec("INSERT OR IGNORE INTO content(ContentID,MimeType) VALUES(?,?)", pair[1], mime)
						}
					}
					if calls == 2 && scenario == "changed output" {
						check(os.WriteFile(dst, []byte("other file"), 0600))
					}
					if calls == 2 && (scenario == "lost link" || scenario == "rollback failed" || scenario == "stale rollback") {
						exec("DELETE FROM ShelfContent WHERE ContentID=?", newID)
					}
					if calls == 3 && scenario == "rollback failed" {
						return errors.New("failed to restore")
					}
					if calls == 3 && scenario == "stale rollback" {
						exec("INSERT INTO content(ContentID) VALUES(?)", newID)
					}
					if calls == 3 && scenario == "bookmark conflict" {
						exec("INSERT INTO Bookmark VALUES(?,?,'other note')", old, old)
					}
					if calls == 2 && (scenario == "interrupted" || scenario == "bookmark conflict") {
						return errors.New("scan interrupted")
					}
				}
				return nil
			}
			err := optimize(root, src, scan)
			success := scenario == "convert" || scenario == "google_drive" || scenario == "dropbox" || scenario == "cloud legacy" || scenario == "delete" || strings.HasPrefix(scenario, "restore ")
			if cloud && !success {
				original, e := os.ReadFile(src)
				check(e)
				if !bytes.Equal(input, original) {
					t.Fatal("provider file changed")
				}
				var note string
				check(db.QueryRow(`SELECT Text FROM Bookmark WHERE VolumeID=? AND Text='note'`, old).Scan(&note))
				if scenario == "cloud rollback" && calls != 2 || scenario != "cloud rollback" && calls != 0 {
					t.Fatal("unexpected scan count", calls, err)
				}
			}
			if scenario == "rollback failed" || scenario == "stale rollback" || scenario == "changed output" || scenario == "bookmark conflict" {
				pending, e := filepath.Glob(root + "/.adds/nickelite/backups/*/pending")
				check(e)
				if !errors.Is(err, recovery) || len(pending) != 1 {
					t.Fatalf("expected recovery notice and retained snapshot: %v %v", err, pending)
				}
				original, e := os.ReadFile(src)
				check(e)
				if !bytes.Equal(original, input) {
					t.Fatal("original not restored")
				}
				if scenario == "changed output" {
					other, e := os.ReadFile(dst)
					check(e)
					if string(other) != "other file" {
						t.Fatal("overwrote changed output")
					}
				}
				return
			}
			if (err == nil) != success {
				t.Fatalf("unexpected result %v", err)
			}
			id := old
			if success {
				id = newID
				if _, e := os.Stat(src); !os.IsNotExist(e) || calls != 2 {
					t.Fatal("wrong source state or scan count")
				}
				backups, _ := filepath.Glob(root + "/.adds/nickelite/backups/*/original.epub.bak")
				if len(backups) != 1 {
					t.Fatal(backups)
				}
				saved, e := os.ReadFile(backups[0])
				check(e)
				if !bytes.Equal(saved, input) {
					t.Fatal("backup differs")
				}
				backup, e := sql.Open("sqlite3", filepath.Join(filepath.Dir(backups[0]), "reading.sqlite"))
				check(e)
				defer backup.Close()
				var note string
				check(backup.QueryRow("SELECT Text FROM Bookmark").Scan(&note))
				if note != "note" {
					t.Fatal(note)
				}
				check(backup.Close())
				items, e := listBackups(root)
				check(e)
				rel, e := filepath.Rel(root, src)
				check(e)
				check(transaction(db, func(tx *sql.Tx) error { return vacant(tx, old) }))
				var count int
				check(db.QueryRow(`SELECT count(*) FROM ShelfContent JOIN content USING(ContentID) WHERE ContentID=? AND ShelfName IN ('A','B') AND ___PercentRead=37`, newID).Scan(&count))
				if count != 2 || len(items) != 1 || items[0].Name != rel {
					t.Fatal(items)
				}
				key := items[0].Key
				job := filepath.Dir(backups[0])
				if scenario == "delete" {
					check(manageBackup(root, key, true, scan))
					if _, e := os.Stat(job); !os.IsNotExist(e) || calls != 2 {
						t.Fatal("delete did not remove only the backup")
					}
					_, e = os.Stat(dst)
					check(e)
					return
				}
				if strings.HasPrefix(scenario, "restore ") {
					exec(`UPDATE content SET ___PercentRead=72 WHERE ContentID=?`, newID)
					exec(`INSERT INTO Bookmark VALUES(?,?,'new note')`, newID, newID)
					if scenario == "restore collision" {
						check(os.WriteFile(dst, []byte("other file"), 0600))
					}
					before, e := os.ReadFile(dst)
					check(e)
					err := manageBackup(root, key, false, func() error {
						check(scan())
						if calls == 4 {
							if scenario == "restore interruption" {
								return errors.New("interrupted after removal")
							}
							exec(`DELETE FROM ShelfContent WHERE ContentID=?`, old)
						}
						return nil
					})
					if err == nil || err == recovery || (scenario == "restore collision" && calls != 2) || (scenario != "restore collision" && calls != 5) {
						t.Fatalf("expected safe refusal or rollback: %v, scans %d", err, calls)
					}
					check(transaction(db, func(tx *sql.Tx) error { return vacant(tx, old) }))
					check(db.QueryRow(`SELECT Text FROM Bookmark JOIN content ON VolumeID=ContentID WHERE VolumeID=? AND Text='new note' AND ___PercentRead=72`, newID).Scan(&note))
					remaining, e := listBackups(root)
					check(e)
					after, e := os.ReadFile(dst)
					check(e)
					if len(remaining) != 1 || remaining[0].Key != key || !bytes.Equal(before, after) {
						t.Fatal("lost backup or replaced a different book")
					}
					return
				}
				marker := filepath.Join(job, "complete")
				manifest, e := os.ReadFile(marker)
				check(e)
				refuse := func(k string) {
					t.Helper()
					if manageBackup(root, k, false, scan) == nil || manageBackup(root, k, true, scan) == nil || calls != 2 {
						t.Fatal("unsafe backup action")
					}
				}
				refuse("../" + key)
				check(os.WriteFile(marker, bytes.Replace(manifest, []byte("A &"), []byte("../"), 1), 0600))
				refuse(key)
				check(os.WriteFile(marker, manifest, 0600))
				check(os.Rename(marker, job+"/pending"))
				refuse(key)
				check(os.Rename(job+"/pending", marker))
				check(os.WriteFile(backups[0], []byte("changed"), 0600))
				refuse(key)
				check(os.WriteFile(backups[0], input, 0600))
				check(os.Symlink(dst, src))
				if manageBackup(root, key, false, scan) == nil || calls != 2 {
					t.Fatal("overwrote destination")
				}
				check(os.Remove(src))
				exec(`ATTACH DATABASE ? AS testbackup`, filepath.Join(job, "reading.sqlite"))
				exec(`INSERT INTO testbackup.Bookmark VALUES('control','extra','unrelated')`)
				if manageBackup(root, key, false, scan) == nil || calls != 2 {
					t.Fatal("accepted unrelated reading data")
				}
				exec(`DELETE FROM testbackup.Bookmark WHERE BookmarkID='extra'`)
				exec(`DETACH DATABASE testbackup`)
				if manageBackup(root, key, false, func() error { return errors.New("scan unavailable") }) != recovery {
					t.Fatal("failed rollback not reported")
				}
				exec(`UPDATE Shelf SET _IsDeleted=1 WHERE Name='A'`)
				if manageBackup(root, key, false, scan) == nil {
					t.Fatal("lost collection")
				}
				if _, e := os.Stat(src); !os.IsNotExist(e) {
					t.Fatal("failed restore left a copy")
				}
				exec(`UPDATE Shelf SET _IsDeleted=0 WHERE Name='A'`)
				if scenario == "cloud legacy" {
					check(os.WriteFile(src, input, 0600))
					check(scan())
					exec(`INSERT INTO ShelfContent VALUES('A',?,'stamp','false',0),('B',?,'stamp','false',0)`, old, old)
					exec(`UPDATE content SET ReadStatus=1,___PercentRead=37,TimeSpentReading=654,Series='Test',ChapterIDBookmarked='point(locator)' WHERE ContentID=?`, old)
					exec(`INSERT INTO content_settings VALUES(?,6,29)`, old)
					exec(`INSERT INTO Bookmark VALUES(?,?,'note')`, old, old)
				}
				exec(`UPDATE content SET ___PercentRead=72 WHERE ContentID=?`, newID)
				check(manageBackup(root, key, false, scan))
				if manageBackup(root, key, false, scan) == nil {
					t.Fatal("accepted duplicate restore")
				}
				check(transaction(db, func(tx *sql.Tx) error { return vacant(tx, newID) }))
				if _, e := os.Lstat(dst); !os.IsNotExist(e) {
					t.Fatal("optimized file still present")
				}
				if _, e := os.Stat(job); !os.IsNotExist(e) {
					t.Fatal("backup not deleted")
				}
				actual, e := os.ReadFile(src)
				check(e)
				if !bytes.Equal(actual, input) {
					t.Fatal("restored file differs")
				}
				check(db.QueryRow(`SELECT Text FROM Bookmark WHERE VolumeID=? AND Text='note'`, old).Scan(&note))
				id = old
			} else {
				b, e := os.ReadFile(src)
				check(e)
				if scenario == "changed source" {
					input = []byte("new input")
				}
				if !bytes.Equal(b, input) {
					t.Fatal("original changed")
				}
				b, e = os.ReadFile(dst)
				if scenario == "conflict" || scenario == "cloud conflict" {
					if string(b) != "occupied" {
						t.Fatal("collision")
					}
				} else if !os.IsNotExist(e) {
					t.Fatal("left new file")
				}
				if (scenario == "lost link" || scenario == "interrupted") && calls != 3 {
					t.Fatal("rollback scan not exercised", calls, err)
				}
			}
			for _, book := range []string{id, "control"} {
				var n int
				check(db.QueryRow(`SELECT COUNT(*) FROM content c JOIN ShelfContent s USING(ContentID) JOIN content_settings p USING(ContentID) WHERE c.ContentID=? AND s.ShelfName IN ('A','B') AND s._IsDeleted IN ('false',0) AND p.ReadingFontSize=29 AND ___PercentRead=37 AND TimeSpentReading=654 AND Series='Test' AND (ChapterIDBookmarked IS NULL)=?`, book, book == newID).Scan(&n))
				if n != 2 {
					t.Fatal("library state missing", book, n, err)
				}
			}
		})
	}
}
