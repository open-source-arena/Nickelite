# Nickelite 1.6.0

Nickelite adds a configurable menu and a native Settings view to Kobo's Nickel reader software. It runs on the **Qt 6 based Kobo firmware 5+**. Firmware 4.x is outside this project's support scope.

The 1.4.0 QEMU screenshots below were captured from genuine Nickel 6.0.279225 in an isolated ARM userspace guest, with the 1.4.0 plugin, KOReader v2026.07.1 files, and the KFMon fork's 1.4.6 binary payload present. They show installed-app detection, Shortcuts, Permissions, and KFMon actions in Nickelite; they do not show KOReader runtime or KFMon daemon execution. QEMU has no Kobo framebuffer, so KFMon's FBInk daemon path is not runnable there. The links explicitly labeled **Older** are 1.1.1 captures. The two physical Kobo screen photos below are cropped from user-provided Clara BW (N365) images captured on firmware 6.0.279225 with Nickelite 1.4.0. The crops remove the device body and background while preserving the screen content.

[QEMU launchers](docs/screenshots/qemu-fw6-nickelite-launchers-1.4.0.jpg) · [QEMU Shortcuts](docs/screenshots/qemu-fw6-shortcuts-1.4.0.jpg) · [QEMU Permissions](docs/screenshots/qemu-fw6-permissions-1.4.0.jpg) · [QEMU KFMon Actions](docs/screenshots/qemu-fw6-kfmon-actions-1.4.0.jpg) · [Physical Shortcuts](docs/screenshots/settings-shortcuts-physical-1.4.0.jpg) · [Physical KFMon picker](docs/screenshots/kfmon-launcher-picker-physical-1.4.0.jpg) · [Older Menu](docs/screenshots/main-menu.png) · [Older Menu items](docs/screenshots/settings-menu-items.png) · [Older Permissions](docs/screenshots/settings-permissions.png)

<p align="center"><a href="docs/screenshots/qemu-fw6-nickelite-launchers-1.4.0.jpg"><img src="docs/screenshots/qemu-fw6-nickelite-launchers-1.4.0.jpg" alt="Nickelite 1.4.0 main menu in a QEMU firmware 6 guest, showing the KOReader and KFMon launchers items" width="45%"></a> <a href="docs/screenshots/qemu-fw6-shortcuts-1.4.0.jpg"><img src="docs/screenshots/qemu-fw6-shortcuts-1.4.0.jpg" alt="Nickelite 1.4.0 Shortcuts in a QEMU firmware 6 guest, with KOReader and KFMon launchers enabled" width="45%"></a></p>
<p align="center"><em>QEMU firmware 6.0.279225 UI captures; app detection and Nickelite UI only, not app or daemon runtime.</em></p>

<p align="center"><a href="docs/screenshots/qemu-fw6-permissions-1.4.0.jpg"><img src="docs/screenshots/qemu-fw6-permissions-1.4.0.jpg" alt="Nickelite 1.4.0 QEMU Permissions showing KOReader and KFMon actions" width="45%"></a> <a href="docs/screenshots/qemu-fw6-kfmon-actions-1.4.0.jpg"><img src="docs/screenshots/qemu-fw6-kfmon-actions-1.4.0.jpg" alt="Nickelite 1.4.0 Action picker in QEMU showing KFMon file, entry, and launcher list choices" width="45%"></a></p>
<p align="center"><em>QEMU firmware 6 Permissions and Action choices; app detection/editor UI only. The native launcher picker on a physical Clara BW (N365), firmware 6.0.279225, is shown separately below.</em></p>

<p align="center"><a href="docs/screenshots/settings-shortcuts-physical-1.4.0.jpg"><img src="docs/screenshots/settings-shortcuts-physical-1.4.0.jpg" alt="Shortcuts on a physical Clara BW, with KFMon installed and KOReader absent" width="45%"></a> <a href="docs/screenshots/kfmon-launcher-picker-physical-1.4.0.jpg"><img src="docs/screenshots/kfmon-launcher-picker-physical-1.4.0.jpg" alt="KFMon launcher picker on a physical Clara BW, with Save device status selected" width="45%"></a></p>
<p align="center"><em>Screen-only physical photo crops from a Clara BW (N365), firmware 6.0.279225, Nickelite 1.4.0.</em></p>

## What it does

- Adds menu items to the Nickelite tab, the reading menu, and other supported Nickel menus. Items can run built-in actions, commands, or chained actions.
- Lets you add, edit, duplicate, remove, reorder, and enable shortcuts in a native Settings view. Changes to `.adds/nm` config files appear in Settings; changes made in Settings are saved back to those files and refresh the menu immediately.
- Provides shortcuts for KOReader, screenshots, dark mode, orientation, Wi-Fi, power actions, Dropbox, and Google Drive. If KFMon is installed, Shortcuts can add its configured launcher list. Permissions can disable individual action groups; blocked menu items remain visible but cannot run.
- Uses separate active and inactive tab icons.
- Displays its version at the bottom of Settings. A firmware update may remove the plugin; reinstalling the package preserves the user config directory.

Kobo Clara BW (N365) does not normally show Dropbox or Google Drive in its More screen. On the tested 6.0.279225 firmware, Nickelite enables Kobo's built-in cloud views and their **My Dropbox** and **My Google Drive** entries in the native More screen:

<p align="center"><img src="docs/screenshots/native-more-cloud.png" alt="Kobo More screen with My Dropbox and My Google Drive" width="50%"></p>

| Firmware | Package | Evidence |
| --- | --- | --- |
| 5.18.270971 | `Nickelite-1.6.0-firmware-5.18.270971.zip` | Earlier builds: Qt 6 cross-build, ARM compatibility, and OTA stage1 install/uninstall extraction checks passed in QEMU; the unsupported-firmware guard passed. The Settings UI and KFMon daemon framebuffer path could not be checked in QEMU. |
| 6.0.279225 | `Nickelite-1.6.0-firmware-6.0.279225.zip` | Earlier builds: Qt 6 cross-build and ARM compatibility checks passed in QEMU. On a physical Clara BW (N365), Nickelite 1.4.0 passed Home/Settings, KFMon picker Back and My Books navigation, Save device status IPC, Permissions, Action choices, and Shortcuts add/remove checks. The 1.4.1 picker fix passed physical sleep/wake verification. KFMon firmware 6 uninstall and rollback have not been physically tested. The 1.5.0 tab override's short tap/hold was tested physically with a harmless toast action; a direct KOReader action also launched v2026.07.1 and `Exit > Reboot device` returned to responsive Nickel. `Exit > Exit` froze on the boot animation during an earlier test and required a non-erasing power cycle; use the reboot option on this device. The tab can remain visually selected after using the override. These results do not establish behavior on other firmware versions or Kobo models. |
| 6.1.286258 | `Nickelite-1.6.0-firmware-6.1.286258.zip` | ARM compatibility checks and opt-in conversion in genuine Nickel under QEMU. A tester reported success with 1.6.0 on a physical Clara BW (N365). |

These are the **pinned firmware builds** for 1.6.0. Other firmware 5.x/6.x builds and Kobo models need separate compatibility checks. The only physical model tested so far is **Kobo Clara BW**. The simulator runs genuine Nickel in QEMU userspace; it does not emulate Kobo hardware. See the [compatibility matrix](docs/feature-matrix.md), [6.0 results](docs/firmware-6.0.279225.md), and [simulator guide](docs/emulator/real-cloud.md).

## Optimize an EPUB for Kobo (experimental)

Included in all three 1.6.0 packages: **5.18.270971**, **6.0.279225** and **6.1.286258**. Tests in QEMU verified conversion, collection preservation and restoration on each version.

Off by default. In **Nickelite Settings → Permissions**, enable **Optimize EPUB for Kobo** and leave **Book rescan** on. Save, then long-press an eligible local EPUB in **My Books** and choose **Optimize for Kobo**. Tap **Optimize** to continue or **Cancel** to leave the book alone. Keep the reader awake and unplugged until the operation finishes.

Nickelite replaces the local EPUB with one **Kobo EPUB** in My Books and the same collections. It keeps the original and its reading data for restoration. For Google Drive and Dropbox downloads, this moves the downloaded file on the reader, not the remote file. Signed-in sync is untested and may bring another copy back.

**Exact position, bookmarks, highlights and notes do not transfer.** Progress, history and statistics may change or reset. If your Kobo incorrectly marks the book as **Unread** after optimization or restoration, restart it before opening the book. Back up the reader first; see [limitations, recovery and test results](docs/epub-optimization.md).

**Nickelite Settings → Original EPUBs** appears only while saved originals are available. Select a filename and check the date in the confirmation. **Restore** puts the original back in its old location and collections, then removes the optimized book and the saved backup. You lose any newer progress and annotations on the optimized book. **Delete** removes only the saved original and its reading data; the optimized book stays in My Books.

These screenshots show Nickelite 1.6.0 in Nickel 6.1.286258 under QEMU. Select an image to enlarge it.

| 1. Long-press the EPUB | 2. Review the warning |
| --- | --- |
| [![My Books menu with Optimize for Kobo at the bottom](docs/screenshots/qemu-fw6-optimization-menu-1.6.0.png)](docs/screenshots/qemu-fw6-optimization-menu-1.6.0.png) | [![Kobo confirmation with Cancel and Optimize buttons](docs/screenshots/qemu-fw6-optimization-warning-1.6.0.png)](docs/screenshots/qemu-fw6-optimization-warning-1.6.0.png) |
| **3. Find the saved original** | **4. Check the collection after restart** |
| [![Book optimized dialog explains where to restore the original EPUB and when to restart](docs/screenshots/qemu-fw6-optimization-complete-1.6.0.png)](docs/screenshots/qemu-fw6-optimization-complete-1.6.0.png) | [![Field Guides still contains both books, with the converted Kobo EPUB showing 37% read](docs/screenshots/qemu-fw6-optimization-collection-1.6.0.png)](docs/screenshots/qemu-fw6-optimization-collection-1.6.0.png) |
| **5. Select the original EPUB** | **6. Confirm a restore** |
| [![Original EPUBs tab showing Restore and Delete](docs/screenshots/qemu-fw6-optimization-backups-1.6.0.png)](docs/screenshots/qemu-fw6-optimization-backups-1.6.0.png) | [![Restore warns about losing newer progress and annotations](docs/screenshots/qemu-fw6-optimization-restore-1.6.0.png)](docs/screenshots/qemu-fw6-optimization-restore-1.6.0.png) |

## Download and install

Download the ZIP for your exact firmware and `SHA256SUMS` from the [Nickelite 1.6.0 release](https://github.com/open-source-arena/Nickelite/releases/tag/v1.6.0). Each firmware ZIP contains `Kobo.tgz`, an internal checksum manifest, the converter's license notices and, for 6.0.279225 and 6.1.286258, an optional cloud shortcut config.

**Automated install:** connect the Kobo by USB, tap **Connect**, and find its mounted storage path. Install [GitHub CLI](https://cli.github.com/) to download the release automatically; sign-in is not required for this public repository. Run one of these commands from a clone of this repository:

The release offers `install.sh`, `install.ps1`, `install-kfmon.sh`, and `install-kfmon.ps1` as separate downloads, so a clone is optional. The default mode needs only its entrypoint; the optional KFMon mode needs `install.sh` beside `install-kfmon.sh`, or `install.ps1` beside `install-kfmon.ps1`.

```sh
# Linux or macOS
./scripts/install.sh /path/to/KOBOeReader

# Windows PowerShell (replace E: with the Kobo drive)
.\scripts\install.ps1 -KoboDrive E:\
```

The default scripts read `.kobo/version`, select the matching package, verify SHA-256 checksums, and stage `Kobo.tgz`. On 6.0.279225 and 6.1.286258, they add cloud shortcuts only when there is no existing cloud shortcut, to avoid duplicates. To use a ZIP already downloaded from the release, pass its path as the second shell argument or `-Package` in PowerShell. Default install does not install KFMon.

**Manual install:**

1. Download the ZIP matching the exact firmware version shown under **Settings → Device information**. Extract it on your computer.
2. Verify `Kobo.tgz` against the ZIP's `SHA256SUMS` (`sha256sum -c SHA256SUMS` on Linux, `shasum -a 256 -c SHA256SUMS` on macOS, or `Get-FileHash Kobo.tgz -Algorithm SHA256` on Windows).
3. Connect the Kobo by USB and choose its ordinary **Connect** prompt. Back up its `.adds/nm` directory if it exists. If `.adds/nm/uninstall` exists, remove that marker.
4. Copy `Kobo.tgz` to the mounted Kobo's `.kobo/Kobo.tgz`. For 6.0.279225 and 6.1.286258, the ZIP also includes `cloud-shortcuts.conf`; copy it to `.adds/nm/cloud-shortcuts.conf` only if no Dropbox or Google Drive shortcuts already exist. You can also add those shortcuts in Nickelite Settings later.
5. Safely eject the Kobo storage and unplug it. Wait for the update to finish, then open the **Nickelite** tab. **Nickelite Settings** is the last menu item.

The installer preserves existing `.adds/nm` files. Cloud services also require a working Wi-Fi connection and account linking in Kobo's own screens. They are enabled only when Nickelite recognizes the tested N365 firmware library. Do not copy a package to an unlisted firmware version. To uninstall Nickelite, create `.adds/nm/uninstall` and reboot; see [configuration help](res/doc).

**Optional KFMon install:** KFMon is a background watch service; Nickelite can list its configured launchers. Use the explicit installer mode only after Nickelite's update is fully complete and its `.kobo/Kobo.tgz` has been consumed. Connect by USB again, and run `./scripts/install.sh --kfmon /path/to/KOBOeReader` on Linux/macOS or `./scripts/install.ps1 -KoboDrive E:\ -KFMon` on Windows. This separate OTA flow stages only `.kobo/update.tar`. Both installer modes stop if `.kobo/Kobo.tgz`, `.kobo/KoboRoot.tgz`, `.kobo/update.tar`, or the temporary `.kobo/update.tar.tmp` is present. Never stage Nickel's `Kobo.tgz` and KFMon's `update.tar` together.

The release includes optional [KFMon install](dist/kfmon/KFMon-Nickelite-Install.zip), [uninstall](dist/kfmon/KFMon-Nickelite-Uninstall.zip), and [defaults](dist/kfmon/KFMon-Nickelite-Defaults.zip) assets. Verify their hashes in the release `SHA256SUMS`. The install/uninstall archives write system files only and do not alter `.adds` or animator scripts; the defaults asset is separate and will not overwrite an existing config. See [KFMon asset provenance and install details](dist/kfmon/PROVENANCE.md). Installation was exercised physically on firmware 6.0.279225, and OTA stage1 was simulated on the pinned firmware 5 and 6 updater scripts. Firmware 5 has not received a physical installation test.

For manual KFMon installation, finish the Nickelite update first, reconnect the Kobo, and confirm no updater file remains in `.kobo`. Verify `KFMon-Nickelite-Install.zip` against the release `SHA256SUMS`, extract `.kobo/update.tar` from it, and copy that file to the Kobo's `.kobo/update.tar`. Safely eject and unplug; the OTA updater installs KFMon and reboots. To remove it, use the same process with `KFMon-Nickelite-Uninstall.zip`. The defaults archive can be extracted to onboard storage and its `nickelite-defaults.sh` run on-device; it creates a default config only when one is absent.

On the pinned firmware builds, after a successful KFMon stage1 receipt the updater may still show its generic **Update failed** message. The fork deliberately exits nonzero after installing so those OTA scripts take their normal reboot path instead of selecting the recovery stage. This message alone does not verify whether installation completed; check for the receipt and then confirm KFMon in Nickelite after reboot.

## Settings and configuration

The **Shortcuts** tab controls ready-made menu entries. **Menu items** edits entries across target menus and groups them by target. **Permissions** controls whether actions are available. **Original EPUBs** appears when there are saved originals to restore or delete. The editor writes new items to `.adds/nm/zz-nm-settings.conf`, while existing entries remain in their source files. It validates hand edits and asks before discarding unsaved changes. The interface uses page turns for long lists to suit e-ink latency.

To add KOReader, [install KOReader for Kobo](https://github.com/koreader/koreader/wiki/Installation-on-Kobo-devices) under `.adds/koreader`. When its executable launcher is present, Nickelite shows **KOReader** in Shortcuts and Permissions; enabling the shortcut adds the standard `/mnt/onboard/.adds/koreader/koreader.sh` launcher. The Menu items editor also offers a **Launch KOReader** preset. Both the KOReader and Commands permissions must be enabled for that launcher to run. Nickelite does not bundle KOReader. On the tested Clara BW (N365) running firmware 6.0.279225 with KOReader v2026.07.1, launch remained responsive, but **Exit → Exit** froze on the boot animation; choose **Exit → Reboot device** to return to Nickel on this device. Other firmware versions and Kobo models have not been checked. If your KOReader installer already added the same menu entry, the switch reflects that entry; avoid adding a second one.

When KFMon is installed, the **Shortcuts** tab offers a **KFMon launchers** toggle that adds one persistent menu item. Selecting it opens a picker for the configured, GUI-visible watches; if there are none, the list contains a disabled **No configured launchers** row and points to `.adds/kfmon/config`. The Menu items editor's Action list also offers **List KFMon launchers**, **Launch a KFMon file**, and **Launch a KFMon entry**. The **KFMon actions** permission controls all three; when disabled, these items are marked and cannot run. KFMon runs in the background and does not need an app-launch shortcut. Nickelite does not create KFMon watches; add a watch configuration under `.adds/kfmon/config` using [KFMon's instructions](https://github.com/NiLuJe/kfmon#how-can-i-add-my-own-actions), then reconnect USB or restart so KFMon reloads it. KFMon requires a `[watch]` section and absolute `filename` and `action` values; each value is limited to 128 characters. The filename basename must be unique. A visible icon file is needed for book-tap launch; KFMon 1.4.1+ also permits IPC-only watches whose trigger file is absent.

For example, save this as `.adds/kfmon/config/my-app.ini` (replace the paths and label):

```ini
[watch]
filename = /mnt/onboard/my-app-launcher.png
action = /mnt/onboard/.adds/my-app/launch.sh
label = My app
hidden = 0
```

The icon path should be visible to Nickel and its basename unique across KFMon watches. For an IPC-only watch on KFMon 1.4.1 or later, keep a unique absolute `filename` value but do not create the icon file. Ensure the action path exists and is executable. Nickelite Settings only manages the menu item; it does not create, write, or validate these watch files. The directory must already exist.

For a useful IPC-only check, [the device-status watch](docs/examples/kfmon-device-status.ini) runs [a small local script](docs/examples/kfmon-device-status.sh) that records the time, uptime, battery percentage when available, and free onboard space in `.adds/kfmon/device-status.txt`. It does not read books, account data, or network secrets. Copy the script to `.adds/kfmon/device-status.sh` and save the INI as `.adds/kfmon/config/nickelite-device-status.ini`, then reload KFMon by restarting Nickel or reconnecting USB. Select **Save device status** in the KFMon launcher list; read the result over USB. This watch was physically exercised on a Clara BW (N365) with firmware 6.0.279225. The Kobo executed the onboard script successfully; the host's view of VFAT permissions does not necessarily reflect device-side execution. The referenced trigger PNG is intentionally absent, which requires KFMon 1.4.1 or later.

For a fixed Menu items entry, use `kfmon` with the watch filename basename; this remains stable when KFMon reloads its config:

```ini
menu_item:main:Launch My app:kfmon:my-app-launcher.png
```

If the watch is removed or its filename changes, `kfmon` reports an invalid filename and launches nothing. `kfmon_id` can start a watch by its current numeric ID, but IDs may change after KFMon reloads or its configuration is shuffled; a stale ID can fail or start a different watch. Avoid saving that form as a long-lived shortcut. The **List KFMon launchers** action takes no argument and lets you choose a watch at runtime.

**List KFMon launchers** is terminal in an action chain: after it opens, later actions in that chain are skipped, whether the picker is closed or a watch is selected.

### Run an action from the bottom tab

To make a short tap on the Nickelite bottom tab run one action (for example, KOReader), create `.adds/nickelite/tab.ini`:

```ini
action=cmd_spawn
argument=quiet:exec /mnt/onboard/.adds/koreader/koreader.sh
label=KOReader
```

`action` must be one supported Nickelite action name, `argument` is required and uses that action's normal argument syntax, and `label` is optional (maximum 32 characters). This file accepts one action only; it does not take `menu_item:` syntax or a chain. Short tap runs the action, and a press-and-hold opens the regular Nickelite menu. The configured tab label stays visible while the menu or a Nickelite view is open. The tab action runs independently of the Settings permission switches. If KOReader's launcher is missing, Nickelite opens its menu instead. If the file is missing or invalid, tapping the tab keeps the standard menu behavior. To restore that behavior at any time, remove or rename `tab.ini`; USB access is enough for recovery.

<p align="center"><a href="docs/screenshots/qemu-fw6-tab-override-idle-1.5.0.jpg"><img src="docs/screenshots/qemu-fw6-tab-override-idle-1.5.0.jpg" alt="Firmware 6 QEMU Home with the configured KOReader bottom tab label" width="45%"></a> <a href="docs/screenshots/qemu-fw6-tab-override-long-press-1.5.0.jpg"><img src="docs/screenshots/qemu-fw6-tab-override-long-press-1.5.0.jpg" alt="Firmware 6 QEMU NickelMenu opened by holding the KOReader bottom tab, whose label remains configured" width="45%"></a></p>
<p align="center"><em>Genuine Nickel 6.0.279225 QEMU guest with an official KOReader package present. These captures show Nickelite label/menu behavior only; KOReader was not launched in the guest.</em></p>

See the [bottom tab action guide](docs/tab-override.md) for supported actions, recovery, and screenshots.

For hand editing, add a separate text file under `.adds/nm`; do not edit `.adds/nm/doc`. See [the config reference](res/doc). The Settings view is available on all three supported firmware versions. The USB connection action is available for custom items but is deliberately absent from ready-made shortcuts because it changes the device's storage connection state.

## Build and simulator

Source builds require the pinned NickelHook submodule. Clone with `git clone --recurse-submodules https://github.com/open-source-arena/Nickelite.git` or run `git submodule update --init --recursive` after cloning. The submodule pin records the tested code revision.

On Linux, build the Qt 6 SDK with Docker. The packaging step runs on the host and also requires Go (tested with 1.26.10), Zig (tested with 0.17.1), `llvm-strip`, GNU tar and zip. If Zig uses a nonstandard layout, point `ZIG_LIB_DIR` at its library directory for the musl notice.

```sh
docker build -t nickelmenung-qt6-sdk -f toolchain/qt6/Dockerfile toolchain/qt6
docker run --rm --network none --user "$(id -u):$(id -g)" \
  -v "$PWD:/src" -w /src nickelmenung-qt6-sdk \
  sh -c 'make clean && make -j8 all kobo test/qt_compat test/compat'
./scripts/package-release.sh
bash test/optimizer-package.sh dist/1.6.0
```

The SDK build downloads Qt source and takes substantial time and disk space. The top-level `Kobo.tgz` is plugin-only. `scripts/package-release.sh` assembles versioned ZIPs in `dist/1.6.0`, adding the static ARM converter and license notices to each firmware package. It also includes the optional KFMon release assets. The [simulator setup](docs/emulator/real-cloud.md) records firmware download, checksum verification, QEMU, VNC, network access, and optional cloud linking. Firmware, cloud tokens, and account data stay outside Git.

## Origins and license

Nickelite began as a fork of [Patrick Gaskin's NickelMenu](https://github.com/pgaskin/NickelMenu), with Qt 6 port work from [Nico Verbruggen](https://github.com/nicoverbruggen/NickelMenu) and a pinned [NickelHook submodule](https://github.com/open-source-arena/NickelHook). The submodule is a direct fork of [Patrick Gaskin's original NickelHook](https://github.com/pgaskin/NickelHook); it carries the Qt 6 and firmware 5.18/6.0 build support used by Nickelite, with the ItaloBorrelli reference changes and provenance retained. Hook-library infrastructure does not certify a mod's private symbols, object layouts, or runtime behavior on every firmware. The menu editor, native Settings view, permissions, tested cloud routes, packaging, and simulator workflow are additions in this project. That wider scope calls for a name distinct from the original, so readers can tell its packages and support claims apart. **Nickelite** refers to the Nickel firmware through a material-inspired name, fitting an extension built on Nickel rather than another edition of NickelMenu. Nickelite is released under the [MIT License](LICENSE), retaining the original authorship notice. Third-party code keeps its own notices, including the MIT notice in the NickelHook submodule and the BSD-2-Clause notice in `src/kfmon_helpers.h`.
