package main

import (
	"archive/zip"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

const backupDir = ".adds/nickelite/backups"

var jobID = regexp.MustCompile(`^book-[0-9]+$`)
var hashLine = regexp.MustCompile(`^[0-9a-f]{64}$`)

type backupItem struct {
	Name, Key       string
	Time            int64
	hash, converted string
}

// Read only the small manifest when listing. Recheck it and the EPUB bytes
// after confirmation. Never accept a path supplied by the UI as a target.
func readBackup(root, job string) (backupItem, error) {
	var item backupItem
	if !jobID.MatchString(job) {
		return item, unsafeBook
	}
	dir := filepath.Join(root, backupDir, job)
	if p, err := filepath.EvalSymlinks(dir); err != nil || p != dir {
		return item, unsafeBook
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 3 {
		return item, unsafeBook
	}
	for i, name := range []string{"complete", "original.epub.bak", "reading.sqlite"} {
		info, err := files[i].Info()
		if err != nil || info.Name() != name || !info.Mode().IsRegular() || info.Size() > 256<<20 {
			return item, unsafeBook
		}
		if i == 0 {
			if info.Size() > 16384 {
				return item, unsafeBook
			}
			item.Time = info.ModTime().Unix()
		}
	}
	data, err := os.ReadFile(filepath.Join(dir, "complete"))
	lines := strings.Split(string(data), "\n")
	if err != nil || len(lines) != 4 || lines[3] != "" || !hashLine.MatchString(lines[1]) || !hashLine.MatchString(lines[2]) {
		return item, unsafeBook
	}
	name, err := strconv.Unquote(lines[0])
	if err != nil || !utf8.ValidString(name) || !epubPath(name) || strings.ContainsAny(name, "\x00\r\n") {
		return item, unsafeBook
	}
	item.Name, item.hash, item.converted = name, lines[1], lines[2]
	item.Key = fmt.Sprintf("%s:%x", job, sha256.Sum256(data))
	return item, nil
}

func listBackups(root string) ([]backupItem, error) {
	items := []backupItem{}
	dir := filepath.Join(root, backupDir)
	p, err := filepath.EvalSymlinks(dir)
	if os.IsNotExist(err) {
		return items, nil
	}
	if err != nil || p != dir {
		return nil, unsafeBook
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if item, err := readBackup(root, entry.Name()); err == nil {
			items = append(items, item)
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Time > items[j].Time })
	return items, nil
}

// Takes ownership of the newly created file.
func copyVerified(src string, out *os.File, expected string) error {
	in, err := os.Open(src)
	if err != nil {
		out.Close()
		return err
	}
	_, err = io.Copy(out, in)
	if err = errors.Join(err, in.Close(), out.Sync(), out.Close()); err != nil {
		return err
	}
	if hash, err := digest(out.Name()); err != nil || hash != expected {
		return unsafeBook
	}
	return nil
}

func manageBackup(root, key string, remove bool, scan func() error) error {
	job, _, _ := strings.Cut(key, ":")
	item, err := readBackup(root, job)
	if err != nil || item.Key != key {
		return unsafeBook
	}
	dir := filepath.Join(root, backupDir, job)
	src := filepath.Join(dir, "original.epub.bak")
	if hash, err := digest(src); err != nil || hash != item.hash {
		return unsafeBook
	}
	folder, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer folder.Close()
	if !remove {
		if err := restoreBackup(root, dir, item, scan); err != nil {
			return err
		}
		if err := unix.Syncfs(int(folder.Fd())); err != nil {
			return recovery
		}
		if current, err := readBackup(root, job); err != nil || current != item || !matches(src, item.hash) {
			return recovery
		}
	}
	// Never recursively remove a backup or touch the library for Delete.
	for _, path := range []string{src, filepath.Join(dir, "reading.sqlite"), filepath.Join(dir, "complete"), dir} {
		if err := os.Remove(path); err != nil {
			return recovery
		}
	}
	if unix.Syncfs(int(folder.Fd())) != nil {
		return recovery
	}
	return nil
}

func matches(path, want string) bool {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	hash, err := digest(path)
	return err == nil && hash == want
}

func absent(path string) bool {
	_, err := os.Lstat(path)
	return os.IsNotExist(err)
}

func restoreBackup(root, dir string, item backupItem, scan func() error) (err error) {
	local, err := localPath(root, item.Name)
	if err != nil {
		return err
	}
	dst := filepath.Join(root, item.Name)
	if p, e := filepath.EvalSymlinks(filepath.Dir(dst)); e != nil || p != filepath.Dir(dst) {
		return unsafeBook
	}
	optimized := kepubPath(local)
	present, existing := !absent(optimized), !absent(dst)
	// Earlier builds left the source in place. Only adopt that file if its
	// bytes AND library state match; never overwrite it or its newer notes.
	if existing && !matches(dst, item.hash) || present && !matches(optimized, item.converted) {
		return os.ErrExist
	}
	db, err := openLibrary(root)
	if err != nil {
		return err
	}
	defer db.Close()
	id, current := "file://"+dst, "file://"+optimized
	if err = loadReading(db, filepath.Join(dir, "reading.sqlite"), id); err != nil {
		return err
	}
	checkOriginal := func(tx *sql.Tx) error {
		if err := validBook(tx, id, epub); err != nil {
			return err
		}
		return verify(tx, id)
	}
	if err = transaction(db, func(tx *sql.Tx) error {
		if !present {
			if err := vacant(tx, current); err != nil {
				return err
			}
		} else if err := verifyShelves(tx, current); err != nil {
			return err
		}
		if existing {
			return checkOriginal(tx)
		}
		return vacant(tx, id)
	}); err != nil {
		return err
	}
	// Keep rollback data beside, not inside, the completed backup. A failed
	// operation must not make the original disappear from the list.
	work, err := os.MkdirTemp(filepath.Dir(dir), "restore-")
	if err != nil {
		return err
	}
	defer func() {
		if !errors.Is(err, recovery) {
			os.RemoveAll(work)
		}
	}()
	stage, parked := filepath.Join(work, "original.tmp"), filepath.Join(work, "optimized.tmp")
	var undo *sql.DB
	if present {
		undo, err = openLibrary(root)
		if err != nil {
			return err
		}
		defer undo.Close()
		if err = snapshot(undo, current, kepubMime, "", filepath.Join(work, "optimized.sqlite")); err != nil {
			return err
		}
	}
	if !existing {
		out, e := os.OpenFile(stage, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return e
		}
		if err = copyVerified(filepath.Join(dir, "original.epub.bak"), out, item.hash); err != nil {
			return err
		}
		z, e := zip.OpenReader(stage)
		if e != nil {
			return e
		}
		if err = errors.Join(validate(z), z.Close()); err != nil {
			return err
		}
		if err = move(stage, dst); err != nil {
			return err
		}
	}
	moved := false
	finish := func() error {
		if !existing {
			if err := scan(); err != nil {
				return err
			}
			if err := transaction(db, func(tx *sql.Tx) error {
				if err := validBook(tx, id, epub); err != nil {
					return err
				}
				return restore(tx, id, true)
			}); err != nil {
				return err
			}
		}
		if present {
			if !matches(dst, item.hash) || !matches(optimized, item.converted) {
				return unsafeBook
			}
			if err := transaction(undo, func(tx *sql.Tx) error { return verify(tx, current) }); err != nil {
				return err
			}
			if err := move(optimized, parked); err != nil {
				return err
			}
			moved = true
			if err := scan(); err != nil {
				return err
			}
		}
		if !matches(dst, item.hash) || !absent(optimized) || moved && !matches(parked, item.converted) {
			return unsafeBook
		}
		return transaction(db, func(tx *sql.Tx) error {
			if err := vacant(tx, current); err != nil {
				return err
			}
			return checkOriginal(tx)
		})
	}
	if err = finish(); err == nil {
		return nil
	}
	if moved && (!matches(parked, item.converted) || move(parked, optimized) != nil) {
		return recovery
	}
	if !existing && (!matches(dst, item.hash) || move(dst, stage) != nil) {
		return recovery
	}
	if scan() != nil || transaction(db, func(tx *sql.Tx) error {
		if existing {
			return checkOriginal(tx)
		}
		return vacant(tx, id)
	}) != nil {
		return recovery
	}
	if moved && transaction(undo, func(tx *sql.Tx) error {
		if err := validBook(tx, current, kepubMime); err != nil {
			return err
		}
		return restore(tx, current, true)
	}) != nil {
		return recovery
	}
	return err
}
