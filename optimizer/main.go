// Mutating actions require UI confirmation. A line on stdout asks
// Nickel to scan; stdin acknowledges completion, never just scan submission.
package main

import (
	"archive/zip"
	"bufio"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	"github.com/pgaskin/kepubify/v5/kepub"
	"golang.org/x/sys/unix"
)

var recovery = errors.New("manual recovery required")
var unsafeBook = errors.New("not an eligible EPUB")

func main() {
	debug.SetMemoryLimit(72 << 20)
	const root = "/mnt/onboard"
	in := bufio.NewScanner(os.Stdin)
	scan := func() error {
		fmt.Println("scan")
		if !in.Scan() || in.Text() != "done" {
			return errors.New("scan unavailable")
		}
		return nil
	}
	var err error
	switch {
	case len(os.Args) == 2 && os.Args[1] == "--list":
		var items []backupItem
		items, err = listBackups(root)
		if err == nil {
			err = json.NewEncoder(os.Stdout).Encode(items)
		}
	case len(os.Args) == 3 && (os.Args[1] == "--restore" || os.Args[1] == "--delete"):
		err = manageBackup(root, os.Args[2], os.Args[1] == "--delete", scan)
	case len(os.Args) == 2:
		err = optimize(root, os.Args[1], scan)
	default:
		os.Exit(1)
	}
	switch {
	case err == nil:
		return
	case errors.Is(err, recovery):
		os.Exit(2)
	case errors.Is(err, os.ErrExist):
		os.Exit(4)
	case errors.Is(err, kepub.ErrAlreadyKepub), errors.Is(err, unsafeBook):
		os.Exit(3)
	default:
		os.Exit(1)
	}
}

func digest(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	_, err = io.Copy(h, f)
	return fmt.Sprintf("%x", h.Sum(nil)), err
}

// Check ZIP CRCs, cap decompression, and refuse protected or ambiguous inputs.
func validate(z *zip.ReadCloser) error {
	if len(z.File) > 12000 {
		return unsafeBook
	}
	remaining := int64(512 << 20)
	for _, f := range z.File {
		name := strings.ToLower(f.Name)
		if f.Flags&1 != 0 || name == "meta-inf/encryption.xml" || name == "meta-inf/rights.xml" || name == "meta-inf/license.lcpl" || f.UncompressedSize64 > uint64(remaining) {
			return unsafeBook
		}
		if f.FileInfo().IsDir() {
			continue
		}
		r, err := f.Open()
		if err != nil {
			return err
		}
		size, err := io.Copy(io.Discard, io.LimitReader(r, remaining+1))
		r.Close()
		if err != nil || size > remaining {
			return unsafeBook
		}
		remaining -= size
	}
	mime, err := z.Open("mimetype")
	if err != nil {
		return err
	}
	defer mime.Close()
	data, err := io.ReadAll(io.LimitReader(mime, 64))
	if err != nil || strings.TrimSpace(string(data)) != epub {
		return unsafeBook
	}
	return nil
}

func convert(src, out string) error {
	z, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer z.Close()
	if err = validate(z); err != nil {
		return err
	}
	f, err := os.OpenFile(out, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	err = kepub.Convert(ctx, f, z, kepub.Options{Charset: "auto", Workers: 1})
	if err == nil {
		err = f.Sync()
	}
	err = errors.Join(err, f.Close())
	if err != nil {
		return err
	}
	converted, err := zip.OpenReader(out)
	if err != nil {
		return err
	}
	defer converted.Close()
	return validate(converted)
}

func move(from, to string) error {
	return unix.Renameat2(unix.AT_FDCWD, from, unix.AT_FDCWD, to, unix.RENAME_NOREPLACE)
}

func kepubPath(local string) string {
	return local[:len(local)-5] + ".kepub.epub"
}

// Keep converted books outside provider folders. Only the original goes back
// to the exact download path recorded in the manifest.
func localEPUB(rel string) string {
	if strings.HasPrefix(rel, ".kobo/google_drive/") || strings.HasPrefix(rel, ".kobo/dropbox/") {
		return "Nickelite/" + strings.TrimPrefix(rel, ".kobo/")
	}
	return rel
}

func epubPath(rel string) bool {
	rel = localEPUB(rel)
	name := strings.ToLower(rel)
	return filepath.IsLocal(rel) && filepath.Clean(rel) == rel && !strings.HasPrefix(rel, ".") &&
		!strings.Contains(rel, "/.") && strings.HasSuffix(name, ".epub") && !strings.HasSuffix(name, ".kepub.epub")
}

// Only called with a validated relative EPUB path. Check existing components
// before making subdirectories, so a symlink cannot redirect a cloud copy.
func localPath(root, rel string) (string, error) {
	local := localEPUB(rel)
	dst := filepath.Join(root, local)
	if local != rel {
		dir := root
		for _, part := range strings.Split(filepath.Dir(local), "/") {
			dir = filepath.Join(dir, part)
			if err := os.Mkdir(dir, 0700); err != nil && !os.IsExist(err) {
				return "", err
			}
			if info, err := os.Lstat(dir); err != nil || !info.IsDir() {
				return "", unsafeBook
			}
		}
	}
	if p, err := filepath.EvalSymlinks(filepath.Dir(dst)); err != nil || p != filepath.Dir(dst) {
		return "", unsafeBook
	}
	return dst, nil
}

func openLibrary(root string) (*sql.DB, error) {
	library := filepath.Join(root, ".kobo/KoboReader.sqlite")
	if path, err := filepath.EvalSymlinks(library); err != nil || path != library {
		return nil, unsafeBook
	}
	db, err := sql.Open("sqlite3", "file:"+library+"?mode=rw&_busy_timeout=2000&_txlock=immediate")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return db, nil
}

func optimize(root, src string, scan func() error) error {
	rel, err := filepath.Rel(root, src)
	if err != nil || !epubPath(rel) {
		return unsafeBook
	}
	path, err := filepath.EvalSymlinks(src)
	if err != nil || path != src {
		return unsafeBook
	}
	info, err := os.Stat(src)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 256<<20 {
		return unsafeBook
	}
	old := "file://" + src
	db, err := openLibrary(root)
	if err != nil {
		return err
	}
	defer db.Close()
	if err = transaction(db, func(tx *sql.Tx) error { return validBook(tx, old, epub) }); err != nil {
		return err
	}
	local, err := localPath(root, rel)
	if err != nil {
		return err
	}
	dst := kepubPath(local)
	if _, err = os.Lstat(dst); !os.IsNotExist(err) {
		return unsafeBook
	}
	next := "file://" + dst
	backups := filepath.Join(root, backupDir)
	if err = os.MkdirAll(backups, 0700); err != nil {
		return err
	}
	if path, err = filepath.EvalSymlinks(backups); err != nil || path != backups {
		return unsafeBook
	}
	job, err := os.MkdirTemp(backups, "book-")
	if err != nil {
		return err
	}
	work := filepath.Join(job, "converted.tmp")
	// Nickel can import EPUBs even under .adds. Never give the backup a
	// book extension, or the second scan creates an unread duplicate.
	backup := filepath.Join(job, "original.epub.bak")
	published := false
	defer func() {
		if !published {
			db.Close()
			os.RemoveAll(job)
		}
	}()
	before, err := digest(src)
	if err != nil {
		return err
	}
	if err = convert(src, work); err != nil {
		return err
	}
	after, err := digest(work)
	if err != nil {
		return err
	}
	if err = snapshot(db, old, epub, next, filepath.Join(job, "reading.sqlite")); err != nil {
		return err
	}
	pending := filepath.Join(job, "pending")
	if err = os.WriteFile(pending, []byte(fmt.Sprintf("%q\n%s\n%s\n", rel, before, after)), 0600); err != nil {
		return err
	}
	dir, err := os.Open(job)
	if err != nil {
		return err
	}
	defer dir.Close()
	if err = unix.Syncfs(int(dir.Fd())); err != nil {
		return err
	}
	if err = move(work, dst); err != nil {
		return err
	}
	published = true
	// Import while the original is still visible. No file removal on a failed
	// import, missing collection, stale source, or rejected SQL transaction.
	moved := false
	finish := func() error {
		if err := scan(); err != nil {
			return err
		}
		if hash, e := digest(src); e != nil || hash != before {
			return unsafeBook
		}
		if hash, e := digest(dst); e != nil || hash != after {
			return unsafeBook
		}
		if err := transaction(db, func(tx *sql.Tx) error {
			if e := validBook(tx, old, epub); e != nil {
				return e
			}
			if e := validBook(tx, next, kepubMime); e != nil {
				return e
			}
			if e := verify(tx, old); e != nil {
				return e
			}
			return restore(tx, next, false)
		}); err != nil {
			return err
		}
		if err := move(src, backup); err != nil {
			return err
		}
		moved = true
		if err := unix.Syncfs(int(dir.Fd())); err != nil {
			return err
		}
		if err := scan(); err != nil {
			return err
		}
		if hash, e := digest(dst); e != nil || hash != after {
			return unsafeBook
		}
		if hash, e := digest(backup); e != nil || hash != before {
			return recovery
		}
		return transaction(db, func(tx *sql.Tx) error {
			if e := vacant(tx, old); e != nil {
				return e
			}
			if e := validBook(tx, next, kepubMime); e != nil {
				return e
			}
			return verify(tx, next)
		})
	}
	if err = finish(); err != nil {
		// Do not overwrite a newly arrived file, even during rollback.
		if moved {
			if hash, e := digest(backup); e != nil || hash != before || move(backup, src) != nil {
				return recovery
			}
		} else if hash, e := digest(src); e != nil || hash != before {
			// The original was replaced externally. Don't discard the only
			// remaining copy of its text or the reading snapshot.
			if hash, e := digest(dst); e == nil && hash == after {
				_ = move(dst, work)
			}
			return recovery
		}
		if hash, e := digest(dst); e != nil || hash != after || move(dst, work) != nil {
			return recovery
		}
		if scan() != nil {
			return recovery
		}
		if e := transaction(db, func(tx *sql.Tx) error {
			if e := vacant(tx, next); e != nil {
				return e
			}
			if e := validBook(tx, old, epub); e != nil {
				return e
			}
			if moved {
				return restore(tx, old, true)
			}
			return verify(tx, old)
		}); e != nil || unix.Syncfs(int(dir.Fd())) != nil {
			return recovery
		}
		published = false
		return err
	}
	if move(pending, filepath.Join(job, "complete")) != nil || unix.Syncfs(int(dir.Fd())) != nil {
		return recovery
	}
	return nil
}
