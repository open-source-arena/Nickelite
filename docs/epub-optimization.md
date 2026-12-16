# Optimize for Kobo — Nickelite 1.6.0

This experimental action is off by default. It runs locally on **5.18.270971**, **6.0.279225** and **6.1.286258** with the converter from the matching Nickelite 1.6.0 ZIP. It is not a batch operation, a cloud service or an automatic import filter.

## Before converting

Keep a separate backup of your books and reader data. Try a disposable book first. In Nickelite Settings → Permissions, turn on **Optimize EPUB for Kobo**, keep **Book rescan** on and save. In My Books, long-press a sideloaded EPUB or one downloaded from Google Drive or Dropbox, select **Optimize for Kobo** and review the warning. Tap **Optimize** to continue or **Cancel** to leave the book alone. Do not start a sync, edit books, connect USB or power down during conversion or restore.

Only local, ordinary `.epub` files under `/mnt/onboard` are eligible. The helper also checks the actual archive and database record. It rejects protected files, encryption metadata (including some books with obfuscated fonts), existing destinations, unsupported database layouts and oversized inputs. It does not remove DRM. Allow room for the original, converted book and reading snapshot.

| Information | What happens |
| --- | --- |
| Collections | All active memberships must match by name, in both directions, and resolve to active shelves. A mismatch prevents success. |
| Book details and preferences | Copies title, attribution, series fields, dates, status, percentage, selected counters and book-specific settings. Nickel supplies the new format, chapters and cover identity. |
| Current page and annotations | The old location is not a reliable Kobo EPUB address. The book may open at the beginning. Dog-ears, bookmarks, notes and highlights are **not** migrated. |
| History and statistics | Saved percentage is not proof of resume. History events are not retargeted. Progress and statistics may change or reset. If the book is incorrectly marked **Unread**, restart your Kobo before opening it, including after a rollback. |

## Manage original EPUBs

Open **Nickelite Settings → Original EPUBs**. This tab appears only when there are completed backups, even if conversion is now off. Select a filename and check the date in the confirmation. The action takes effect immediately, without **Apply changes**.

- **Restore** returns the EPUB to its original location, with its saved reading data and collections. It removes the optimized book and consumes the backup. **Newer progress, annotations and bookmarks on the optimized book are lost.** Leave **Book rescan** enabled. Keep the backup if a file conflicts, a collection has changed, or the original folder is missing.
- **Delete** permanently removes only the selected saved EPUB and its reading snapshot, including saved annotations. It does not remove a book from My Books.

Only completed backups with the expected files appear. For an interrupted operation or a backup that won’t restore, use the manual checks below.

## What changes and how to recover

The helper uses [kepubify](https://github.com/pgaskin/kepubify) in a private work directory. It validates the ZIP, snapshots book-specific rows and records the source path and both SHA-256 digests. Nickel imports the new book while the original is still present. The helper copies and verifies library data in a SQLite transaction. This is a staged operation, **not** one atomic transaction across the filesystem and Nickel.

- **Sideloaded:** Nickelite creates `Name.kepub.epub` beside `Name.epub`.
- **Google Drive and Dropbox:** the optimized book goes under `Nickelite/google_drive/` or `Nickelite/dropbox/`, retaining subfolders. Nickelite moves the local download into the backup, not the remote file. Restore returns the original to its exact download path. Nickelite does not send a remote delete request. A later sync or download may bring back another copy; signed-in sync is untested.

For both, the original moves into the backup only after the new book passes verification. A second scan must remove the old library entry and leave the replacement in the same collections. Restore works in reverse: it verifies the original, sets aside the matching Kobo EPUB, and checks the library again before consuming the backup. A changed file or different set of collections blocks replacement. For an earlier build that kept both books, Nickelite can reuse the existing original only if its bytes and saved library data match.

Nickel can delay updating the list even after the second scan. **Optimizing book…** blocks taps until the original disappears from the open list. If the list still hasn’t refreshed after 30 seconds, Nickelite shows a restart warning instead of **Book optimized**. The changes are already saved; restart your Kobo rather than running the conversion again.

Ordinary failures attempt rollback. If the result cannot be verified, keep all copies. For an interruption or a manual return to the original:

1. Stop reading or syncing. Copy both book files, if present, and the entire `.adds/nickelite/backups/` directory to a computer before changing anything. Treat these unencrypted backups as private: they may contain notes.
2. In the matching `book-*` directory, `complete` means the final checks passed; `pending` means they may not have. The first line is the quoted original relative path, then the original and converted SHA-256 hashes. `original.epub.bak` contains the unmodified EPUB after the move. Before that move, or after rollback, the original may still be at its normal path. `converted.tmp` is not the original. If a restore was interrupted, preserve any `restore-*` directory too: `optimized.tmp` and `optimized.sqlite` may contain the optimized book and its newer reading data.
3. Verify the hashes. If a file differs, a destination is occupied by an unknown file, or the original is missing, **do not overwrite or delete anything**. Resolve the discrepancy against the independent backup first.
4. **Never copy a backup into `.kobo` or remove a provider download.** For a cloud book, prefer **Restore**. If that fails, keep the verified original on a computer and check the provider before downloading again. For a sideloaded book, keep the verified converted copy off-device, move it out of the scanned library, and copy the verified original back to its old path if absent. Safely eject, let Nickel rescan and check the book and its collections. A manual file restore can lose reading state and memberships; re-add missing collections using the names in `reading.sqlite` → `links`.
5. `reading.sqlite` is a per-book snapshot, **not** a replacement for `KoboReader.sqlite`. It holds `book`, `settings`, `links`, `Bookmark` and `Event` for reference. Never copy it over the live database. There is no automatic replay after a power loss. Keep the backup until you have verified the result.

## Evidence and limits

Offline round trips used a Dropbox download path on 5.18.270971 and Google Drive paths on 6.0.279225 and 6.1.286258. After optimization, only the Kobo EPUB and the control remained in My Books and both collections. The saved EPUB matched the original bytes. After **Restore**, only the original at its previous path and the control remained. The original bytes, bookmark, reading counters and font size matched, the backup directory was empty and SQLite integrity checks returned `ok`.

On 6.0.279225, restoring an earlier backup with both editions already present also left only the original and the control. On 5.18.270971, **Delete** removed the saved original without removing the optimized book. On 6.1.286258, cancelling **Restore** returned to the selected filename. After a successful restore, **Original EPUBs** disappeared and stayed hidden after restart. Switching off the first permission saved `optimize_epub=false` without disabling `book_scan`.

The ARM tests used genuine Nickel in isolated QEMU userspace with a disposable library, a second control EPUB and a QEMU launcher for the packaged ARM helper. The permission was supplied via `.adds/nm/.features.ini` (`optimize_epub=true`); the book menu and confirmation were driven through the guest display. No signed-in account or physical library was used.

**Completion timing regression:** Start with the test EPUB and a control in two collections. Optimize from My Books, then repeat from inside a collection on a fresh copy. Capture the transition, not just the final screen. Tap the old row during the second scan and while the list refreshes. The progress dialog must stay up and no reader should open. On the first frame with **Book optimized**, only the Kobo EPUB and the control should be visible. Dismiss immediately and check the format. Verify both collections and the saved original separately: a successful import alone does not prove that the screen refreshed.

On 5.18.270971 (database version 220) and 6.0.279225 (222), Nickel created each library and imported the two test EPUBs. After conversion, restart and rescan, the replacement and control remained in both collections. The backup matched the original byte for byte, and the snapshot included the dog-ear. The test also checked the reading counters, font size and database integrity. On both versions, deliberately losing a membership triggered rollback: the original bytes, both memberships and the dog-ear were restored and the replacement was absent. On 6.0.279225 the action was also confirmed absent without opt-in.

The 6.1.286258 checks included:

- Without opt-in, the action was absent. Cancelling left the original unchanged. Confirming ran two imports. Only one replacement and the control remained, including after a cold start and an explicit rescan. A backup ending in `.epub` had been indexed even inside `.adds`; the shipped `.epub.bak` was not.
- Both **Field Guides** and **Keepers** retained the two books. Seeded values of 37% read, 654 seconds, three starts and font size 29 survived in SQLite. My Books initially showed Unread; after restart the collection showed 37% and KOBO EPUB. The original dog-ear was in the snapshot, not the converted book. In a separate passage test, reusing an EPUB locator did not restore the expected passage.
- In a disposable copy a test trigger removed one membership as Nickel deleted the old record. The helper reported failure, rescanned, and restored the byte-identical EPUB, both links, the dog-ear row, counters and settings. The converted file was absent and SQLite integrity checks returned `ok`.
- Run `(cd optimizer && go test ./...)` for conversion and fault cases, `bash test/optimizer-package.sh dist/1.6.0` for archive contents, and `for zip in dist/1.6.0/Nickelite-*-firmware-*.zip; do bash test/install-firmware.sh "$zip" || exit 1; done` for local shell and PowerShell staging tests.

Separately, a tester reported that Nickelite 1.6.0 worked on a physical Kobo Clara BW (N365) running 6.1.286258. This does not establish behavior on other models, during power loss or signed-in cloud sync, or at an exact reading position.
