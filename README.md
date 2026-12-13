# Sidecar

*Keep what sparks joy. Thank the rest, and let it go.*

A catalog that lives on each of your external disks. Open Disk Sidecar to see what is on
the disk, where the space goes, what is duplicated and what you can let go of. The same index is
a plain SQLite file, so scripts and LLMs can search it too.

![Sidecar showing a disk as a map of folders](docs/screenshot-light.png)

Plug in several disks and Sidecar shows them side by side, compares folders across disks and
finds the files that exist twice. It runs on your own computer; nothing is sent anywhere.

- **One desktop window.** On macOS, Windows and Linux the app uses the system WebView. No browser tab,
  Terminal or listening port. A self-contained command-line build is also available.
- **One catalog per disk.** `<disk>/.sidecar/index.db` describes that disk and only that disk. It
  travels with the disk, and so do the programs: plug the disk into another computer and open it.
- **The disk is the truth.** The index is a snapshot. When Sidecar starts it re-checks every
  plugged-in disk and tells you what changed by hand since last time.
- **Safe clean-up.** Files you mark for deletion are *moved* to a quarantine folder on the same
  disk, not deleted. You can restore them. Space is freed only when you empty the quarantine and
  type a confirmation word. Sidecar refuses to remove the last copy of a duplicated file.
- **Search inside files.** Names, plus the text of text files, code and PDFs.
- **Made to be read by LLMs.** An MCP server and a documented schema.

## Install

1. From [releases](https://github.com/seamoce/disk-sidecar/releases), extract the
   `disk-sidecar-desktop-<system>-<architecture>` archive for your computer:
   - **Mac:** open `Disk Sidecar.app` (`darwin-arm64` for Apple silicon, `darwin-amd64` for Intel).
   - **Windows:** open `Disk Sidecar.exe`. Requires Microsoft's WebView2 Runtime.
   - **Linux:** run `disk-sidecar`. Requires GTK 3 and WebKitGTK 4.1 (on Ubuntu: `libwebkit2gtk-4.1-0`).

   The `sidecar-…` downloads and `all-systems.zip` are the portable CLI edition. They use a browser
   instead of a system WebView. You can install a different build for each system on the same disk.
2. **Double click the app.** Choose a connected disk and press Install. It copies itself there and
   scans the disk. If you already have a catalog, the app opens it directly. Choose **Install on a
   disk… → Update** to switch that disk's old launcher to the desktop build.

   If you prefer the terminal, the same thing from the command line (this also offers to scan):

   ```sh
   ./sidecar-darwin-arm64 install /Volumes/MyDisk        # Mac, Apple silicon
   ./sidecar-linux-amd64 install /media/me/MyDisk        # Linux
   sidecar-windows-amd64.exe install E:\                 # Windows
   ```

   The installer copies every build it finds next to it into `<disk>/.sidecar/bin/`, so the disk
   opens on every system you downloaded. Run it again later, from a newer download, to update: it
   leaves your index, marks, quarantine and snapshots alone. `--dry-run` shows what it would do,
   `--label "Name"` names the disk, `--scan` scans without asking, `--from DIR` adds builds from
   another folder.
3. To open the catalog later, double click **Open Sidecar** in the root of the disk
   (`Open Sidecar.command` on Mac and Linux, `Open Sidecar.bat` on Windows; if macOS blocks it, right
   click and choose Open). The hidden `.sidecar` folder has the same launchers. They use the default
   mode of the installed build. You can also just reopen the app on your computer.

**Closing the app.** Close the window or choose Quit. Sidecar finishes active disk operations and
removes its temporary catalog. Opening the desktop app again while it's running brings back the
existing window. No separate server starts or needs stopping.

**Updates.** The app asks GitHub, at most once a day, whether a newer release exists, and shows a line with
a link if so. It sends nothing about you or your disks, and never installs by itself. Turn it off with
`sidecar serve --no-update-check` or `SIDECAR_NO_UPDATE_CHECK=1`. A disk plugged in while the app runs is
offered a sidecar too (`--no-watch` turns that off).

**Optional browser mode only.** `sidecar serve` opens `http://127.0.0.1:8765`. Press Ctrl+C or close
its Terminal window to stop. This mode also stops by itself after 30 minutes
with no page open and nothing running (`--idle-exit 2h` changes that, `--idle-exit 0` turns it off);
the page says so and reconnects when you start it again. Opening Sidecar while it already runs just
opens the page; if the running one is an older build (a disk updated meanwhile), it is asked to stop
and the new one takes its place. Each way out removes the temporary copy of the catalog, and copies
left by a server that was killed are removed at the next start.

The builds are not code-signed, so macOS (Gatekeeper) and Windows (SmartScreen) may warn the first
time. On a Mac, if a downloaded file is refused, run `xattr -d com.apple.quarantine <file>`.

**Build from source.** With Go installed, run `./build.sh desktop` on the target system (Git Bash on
Windows). The output is in `dist/`. macOS needs Xcode command line tools. Linux needs a C compiler,
`pkg-config`, `libgtk-3-dev` and `libwebkit2gtk-4.1-dev`. No Node or Wails CLI is needed. For the
portable CLI, `./build.sh` cross-builds every system with Go alone; `./build.sh native` builds just
`dist/sidecar`.

## Using it

- **Map**: folders as a map sized by space, coloured by file type. Click a folder to open it,
  click a type in the legend to filter. The disks in the left column filter everything.
- **Search**: names, and the contents of text, code and PDF files (PDFs need `pdftotext` from
  poppler). Use the app or `sidecar serve` to search inside files.
- **Duplicates**: groups of identical files. Run `sidecar hash` once to turn "probably the same"
  (same name and size) into "identical" (same SHA-256).
- **Compare**: pick two folders, even on different disks: what is only in A, only in B, in both,
  and whether one is entirely redundant.
- **Tidying piles**: in the spirit of Marie Kondo, hold each file or folder and ask *does it spark joy?*
  Next to it, sort it into *keep*, *spark joy?* (still deciding) or *let go*. A choice on a folder covers what is
  inside. Piles are saved in the index of the disk the file lives on.
- **Farewell box**: where the "let go" pile waits to be released; see below.

On the disk, `.sidecar/sidecar` (`sidecar.cmd` on Windows) runs the right build for the computer
you are on: `./sidecar serve | scan | hash | merge | mcp | version | install`.

### Phones

A phone cannot carry a sidecar, so its catalog is kept on the computer (`~/.sidecar/phones`) and the phone
is only read. Connect it, press **Add a phone…** in the app (or run `sidecar phone`, then
`sidecar phone scan <serial>`), and it joins the disks in the left column. Use Compare against a disk to see
which photos are already backed up.

- **Android**: needs [`adb`](https://developer.android.com/tools/adb) and USB debugging (Settings, Developer
  options). Unlock the phone and allow the computer. Sidecar lists the shared storage (`/sdcard`).
- **iPhone**: only the camera roll. Needs `libimobiledevice` and `ifuse` (macFUSE on a Mac); unlock the
  phone and tap Trust. App data is sandboxed by Apple and cannot be read.

**Freeing space on an Android phone.** Use **copy to…** to put photos on a disk, then **let go from phone…** on
the same files or folder. Sidecar reads each file on the phone and its copy on a disk again, and removes from the
phone only those whose SHA-256 is identical. The rest stay. The phone has no farewell box, so this is permanent and
asks you to type `let it go`. An iPhone is read only.

### Copying

Next to every file and folder, **copy to…** copies it to a folder on any connected disk, the same one too.
In *Tidying piles*, "Copy the “keep” pile to…" does it for everything you kept. The originals are never touched.
Each file is written under a temporary name, read back from the destination and compared (SHA-256) before it
gets its final name; its modification time is kept; nothing is ever overwritten; if one file of a folder
fails, none of that folder is kept. The copies appear in the catalog at once. To *move*, copy first and then
put the original in the *let go* pile: because the copy is now a proven duplicate, Sidecar lets the original go
(but never both copies). Empty folders are not copied.

### This computer

The system disk is not an external disk, so Sidecar does not offer it when it finds one. To catalog it, choose
**This computer** in the install dialog ("Install on a disk…"), or run `sidecar install ~` (Windows:
`sidecar install %USERPROFILE%`). That installs into `~/.sidecar` and scans your home folder, leaving out
`Library`, `AppData`, hidden folders and, at any depth, `node_modules`, `venv`, `__pycache__`, `site-packages`,
`Pods` and `vcpkg_installed`. Because this is the disk your system runs on, Sidecar is careful with it:

- Files are catalogued by name only: their text is not read for search. `sidecar scan ~ --text` adds it.
- Files that are only in the cloud (OneDrive Files On-Demand, iCloud Drive with Optimise Mac Storage) are listed but
  never opened, so nothing is downloaded, not even for a photo preview.
- The app does not re-check this computer when it starts. **Check now** in the app still does.
- Home scans run at background priority. On macOS with cgo, checks of other disks run at utility
  priority, below the UI but able to release the write lock promptly for your clicks.

On the system disk Sidecar only ever changes files inside a user
folder: moving to the farewell box, restoring and copying are refused on the operating system, programs, other
users' folders, the home folder itself and the folders where programs keep their data. Marks are notes
and still work everywhere. Disks mounted under `/Volumes`, `/media`, `/mnt` or another drive letter are not
affected.

### Freeing space

1. Put files or folders in the *let go* pile.
2. In **Tidying piles**, choose "Thank them and move the “let go” pile to the farewell box". A progress bar shows the move. The files go to
   `<disk>/.sidecar/_quarantine/<date>/…` (a rename on the same disk, so it is instant) and leave
   the index. Nothing is deleted yet.
3. In the **Farewell box** you can bring any item back. When you are sure, "Release for good…"
   releases everything in the box after you type `let it go`. This is the only step that cannot be
   undone, and the only one that frees space.

The Go core refuses, whatever the page asks: paths outside a disk, files or folders that changed
since the last scan, symlinks, anything on a read-only snapshot, a folder that holds items marked
Keep or Not sure, and moving every remaining copy of a duplicated file across the plugged-in disks
(copies already waiting in the farewell box count as at risk, not as survivors). Every action is
appended to the disk's `log.csv`.

### Several disks, and computers you cannot plug in

Start Sidecar from any disk, or from anywhere. It looks for `.sidecar/index.db` on every mounted
disk (`/Volumes` on Mac, drive letters on Windows, `/media`, `/mnt`, `/run/media` on Linux; add more
with `--mounts DIR`) and shows them together.

To recognise copies across disks, give each disk the hashes of the files whose size also occurs on
the other (only those files are read):

```sh
/Volumes/A/.sidecar/sidecar hash --db /Volumes/A/.sidecar/index.db --also-match /Volumes/B/.sidecar/index.db
/Volumes/B/.sidecar/sidecar hash --db /Volumes/B/.sidecar/index.db --also-match /Volumes/A/.sidecar/index.db
```

A computer you cannot plug in (a laptop at home, say): scan it there into a small file,

```sh
sidecar scan C:\Users\me --db laptop.db --source "Laptop"
sidecar hash --db laptop.db --also-match <copy of a disk's index.db>
```

and drop `laptop.db` into `<disk>/.sidecar/peers/`. It appears as a read-only snapshot with its
date. Its copies do not count as safe copies when Sidecar protects the last copy of a file.

## For LLMs and scripts

```sh
claude mcp add disk-sidecar -- /Volumes/MyDisk/.sidecar/sidecar mcp
```

Tools: `disk_summary`, `search_files`, `search_content`, `get_file_info`, `list_folder`,
`find_duplicates`. Or open `index.db` read-only with any SQLite client; the schema and example
queries are in `internal/assets/disk/README.md`, which the installer puts next to the index.

## Versions and updates

Sidecar follows [semantic versioning](https://semver.org/). The version is in
`internal/assets/VERSION`, the history in [CHANGELOG.md](CHANGELOG.md), and each release is a git
tag (`v0.2.0`) that the release workflow turns into downloadable builds.

- Update: install again from a newer download (`sidecar install /Volumes/MyDisk`).
- The index has its own `schema_version`. A newer Sidecar opens older indexes; an older Sidecar
  refuses to touch an index written by a newer one, and tells you to update.
- To release: change `internal/assets/VERSION`, add an entry to the changelog, tag `vX.Y.Z` and push.

## Good to know

- **exFAT** is the filesystem to use for a disk shared by Mac and Windows. It has no journal:
  unplugging during a scan or a move can corrupt the index. A backup, `index.db.bak`, is kept next
  to it; keep another copy somewhere else now and then.
- NTFS disks are read-only on a Mac without a third-party driver.
- Copying with Finder or `cp` onto exFAT/NTFS creates `._name` files; Sidecar ignores them.
- The index holds file names and extracted text. Treat it like the data it describes.
- Text is extracted from text files, code and PDFs, at most 256 KB per file, and not from build
  and dependency folders (`node_modules`, `.git`, `build`, `vcpkg_installed`, …): those are still
  found by name.
- Skipped on purpose: `$RECYCLE.BIN`, `System Volume Information`, `.Spotlight-V100`, `.Trashes`,
  `.fseventsd`, `.TemporaryItems`, `.sidecar`, `.DS_Store`, `Thumbs.db`, `desktop.ini`.

## Development

```sh
go vet ./... && go test ./...
```

The tests build the program and run it against fake disks: scanning and incremental updates,
duplicates across disks, merging, installing and updating, and the server (disks found together,
changes made by hand, marks routed to the right disk, search inside files, the quarantine and every
rule that protects your files). The page's dependencies (sql.js, MIT; Atkinson Hyperlegible, SIL
OFL) are vendored in `internal/assets/web/vendor`, so it works offline. SQLite is
[modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite), pure Go. The desktop build adds
[Wails](https://wails.io/) and passes requests to the same handlers in memory. Only the optional
browser mode opens a socket.

**Performance.** A separate harness builds a fake disk of 100,000 files (sparse, so it takes little
space), serves it and times opening and revisiting folders and tabs, filtering, marking files, and
saving a mark during a check. `tests/perf/page.mjs` drives headless Chrome (Node 22 or later, no
packages; skipped without Node or Chrome). The test fails over budget. It also checks that answering,
filtering the folder map by type and revisiting the tested views run no SQL in the page, that a
folder never scans the whole disk, and that Duplicates runs at most two queries, with or without hashes.

```sh
SIDECAR_PERF=1 go test ./tests -run TestPerf -v                          # 100,000 files
SIDECAR_PERF=1 SIDECAR_PERF_FILES=300000 go test ./tests -run TestPerf -v  # a bigger disk
```

`SIDECAR_PERF_SLACK=2` doubles the time budgets on a slow machine, `SIDECAR_PERF_OUT=run.json` saves
the measures to compare two runs, `SIDECAR_CHROME=path` picks the browser.

**Desktop launch.** On a graphical desktop with the build prerequisites and a default browser,
close existing Sidecar windows, then run:

```sh
SIDECAR_LAUNCH=1 go test ./tests -run '^TestLaunch$' -count=1 -v
SIDECAR_LAUNCH=1 SIDECAR_LAUNCH_VERIFY=1 go test ./tests -run '^TestLaunch$' -count=1 -v
```

This opens real windows and browser tabs. The second run includes startup verification. See
[desktop performance](docs/desktop-performance.md) for what the test measures and its limits.

What has and has not been checked:

- The tests pass on macOS (Apple silicon), also with the race detector, and the workflow in
  `.github/workflows` has run them on GitHub: they pass on macOS and Linux. The first run on Windows
  failed on a real bug (`--mounts` was ignored there), fixed in 0.2.1; that fix has not been through
  GitHub yet. The Intel Mac build starts under Rosetta but has not run the tests.
- Nobody has opened the catalog on Windows or Linux by hand: `open-sidecar.bat`, drive-letter
  discovery and Windows paths have only the automated tests behind them.
- The page was checked with a headless browser, not by a person clicking through every dialog.

## Licence

[MIT](LICENSE).
