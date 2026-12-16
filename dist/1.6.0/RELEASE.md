## Nickelite 1.6.0

Nickelite now supports Kobo firmware **6.1.286258** alongside **6.0.279225** and **5.18.270971**. You can also convert a DRM-free EPUB to Kobo EPUB directly on your reader, one book at a time.

### Optimize a book

1. Back up your reader first. In **Nickelite Settings → Permissions**, turn on **Optimize EPUB for Kobo** (off by default), leave **Book rescan** on and save.
2. In **My Books**, long-press an eligible EPUB and choose **Optimize for Kobo**. Nickelite saves the original and replaces it with one Kobo EPUB in the same collections. Wait for the completion dialog before opening the book.
3. To undo the conversion, open **Nickelite Settings → Original EPUBs** and select **Restore**. This returns the original to its previous location and collections, removes the optimized copy and uses up the backup. **Delete** removes only the backup. The tab disappears when there are no saved originals.

**Reading data:** Exact position, bookmarks, highlights and notes do not transfer to the optimized edition. Progress, history and statistics may change or reset. Restoring discards newer progress and annotations on the optimized edition. If the book incorrectly shows **Unread**, restart your Kobo before opening it.

Google Drive and Dropbox downloads are handled locally. Nickelite does not request deletion of the remote file. Signed-in sync is untested and may bring back another copy.

### Install and verify

Use `install.sh` or `install.ps1`, or download the ZIP matching your **exact firmware** and check it against `SHA256SUMS`. KFMon is optional and is not installed by default. Its separate installer still supports only 5.18.270971 and 6.0.279225.

Conversion, collection preservation, rollback and restoration were tested in genuine Nickel under QEMU on all three firmware versions. A tester also reported success on a physical Kobo Clara BW (N365) running 6.1.286258.

[Installation instructions](https://github.com/open-source-arena/Nickelite/blob/v1.6.0/README.md#download-and-install) · [Reading data and recovery](https://github.com/open-source-arena/Nickelite/blob/v1.6.0/docs/epub-optimization.md) · [Compatibility matrix](https://github.com/open-source-arena/Nickelite/blob/v1.6.0/docs/feature-matrix.md)
