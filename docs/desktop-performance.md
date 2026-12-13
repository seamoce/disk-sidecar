# Desktop performance: what changed

## Launch to a usable catalog

Apple M4, Go 1.26.0, local SSD, 100,000 fake files, macOS WebKit vs Chrome. The app uses
Wails to send requests straight to the Go handlers. It doesn't bind a port or start another
process to run `serve`. The scanner, index format and catalog page are shared.

| Startup check | Browser median | Desktop median | Less time waiting |
|---|---:|---:|---:|
| Enabled (normal launch) | 1,525 ms | 1,105 ms | 28% |
| Disabled (isolate launch) | 1,547 ms | 776 ms | 50% |

`tests/launch_test.go` builds separate CLI and desktop executables. It starts the clock before
starting each process. After the map has rendered and authenticated state has loaded, the page
waits for two animation frames and sends a probe via the same POST path as a mark. Timing ends
when Go receives it, not when a blank window opens. Both processes must then close cleanly. The
probe is injected with `go build -overlay` for this test only. One warm-up pair, then five pairs
in alternating order, each with a fresh combined index. Chrome used a dedicated, warm profile.
The test fails if the desktop median is not lower. Run on a graphical desktop with Sidecar closed:

```sh
SIDECAR_LAUNCH=1 SIDECAR_LAUNCH_VERIFY=1 go test ./tests -run '^TestLaunch$' -count=1 -v
SIDECAR_LAUNCH=1 go test ./tests -run '^TestLaunch$' -count=1 -v
```

This compares actual launch paths, **not** the raw speed of WebKit vs Chrome. The browser
launcher waits 800 ms before opening a tab. Both modes disable update checks and disk watching
and use only the fixture. The second test also turns off automatic verification. In a separate
pair of runs with verification off, starting the index copy alongside WebView initialization
reduced the desktop median from 959 to 778 ms (19%).

## Verification and interaction

The original and first desktop builds both missed two existing budgets. On macOS with cgo,
checks of non-home disks sharing the mark writer now run on a utility-priority thread instead
of in the heavily throttled background band. Home scans, standalone scans and portable
non-cgo builds retain the old policy. This trades more scheduling time during a check for
less waiting on its write lock. It does not change the transaction limits or raise a budget.

| `TestPerf`, ms | Original | Before priority change | After, run 1 | After, run 2 | Budget |
|---|---:|---:|---:|---:|---:|
| Unchanged verification | 6,631 | 6,747 | 614 | 1,325 | 5,000 |
| Slowest mark during verification | 947 | 1,163 | 185 | 114 | 500 |

## Navigation in the Mac app

The page already cached SQL results, but threw them all away after about 400 queries. One visit to
Duplicates followed by the tidying piles could displace every folder. Even when the SQL count was
zero, marking one file rebuilt up to 300 rows. The page now keeps the 400 most recently used reads
per open catalog, groups duplicates in two queries, batches size lookups, and filters a folder's
summary in memory. It updates marks in place and reuses the last file list and existing tab contents.
Opening a fresh catalog invalidates both caches. There is no background preloading or extra indexing.

| Mac app, milliseconds | First, before | First, after | Repeat, before | Repeat, after |
|---|---:|---:|---:|---:|
| Open Photos folder (50,000 files) | 100 | 42 | 11 | 8 |
| Filter the root by Photos | 109 | 1 | 1 | 1 |
| Open Files at the root | 54 | 51 | 40 | 26 |
| Mark a file | 38 | 5 | 38 | 5 |
| Open Duplicates with hashes | 211 | 70 | 39 | 13 |
| Mark a duplicate | 43 | 1 | 42 | 1 |
| Return to the map after marking a duplicate | 12 | 10 | 12 | 13 |
| Open Duplicates without hashes | 1901 | 47 | 35 | 11 |

A separate local WebKit probe compared the desktop build just before the page changes with the
updated build. For each version and catalog, three fresh launches, four trips per launch. First is
the median of three first trips; repeat is the median of the nine subsequent trips. The probe
clicked through Photos → 2004 → root → Photos filter → All → Files → Keep → Folders → Duplicates →
Not sure → map, waiting two animation frames between actions. Timings cover the click handler and
forced layout, **not** screen presentation or completion of an asynchronous disk write. Both builds
used the same 100,000-file fixture with hashes on Photos and Backups, except the last row, which
used a copy without hashes. Verification, disk watching and updates were off for these measurements.
Returning to Files still takes more than one 60 Hz frame. Not every transition improved.

## Full harness results

`SIDECAR_PERF=1 go test ./tests -run TestPerf -v` on the same Mac runs the Go backend over HTTP and
the page in headless Chrome (Node 22), not WebKit. Values are milliseconds except `sql_*` and
`fullscans_*`, which are counts. Baseline is `9587448`; Desktop is after the priority change, before
the navigation work. A dash means not previously measured or not budgeted. The current harness
adds revisits, a root filter, additional mark clicks and an unhashed copy. It leaves the root before
timing its redraw. No existing budget changed. Initial indexing and cold copy times vary; neither
is a claimed speedup.

| Measure (100,000 files) | Baseline | Desktop | After navigation changes (main) | Budget |
|---|---:|---:|---:|---:|
| info.scan_initial | 29792.8 | 32878.1 | 11300.9 | — |
| page.back_dups | — | — | 4.4 | 100 |
| page.back_files | — | — | 13.7 | 100 |
| page.back_folder | — | — | 6.0 | 100 |
| page.back_map | — | — | 9.5 | 100 |
| page.back_search | — | — | 0.2 | 100 |
| page.bulk_mark_300 | 25.9 | 25.4 | 8.1 | 150 |
| page.click_mark_dup | — | — | 0.7 | 100 |
| page.click_mark_files | 21.9 | 22.0 | 1.6 | 100 |
| page.click_mark_folder | 1.9 | 2.0 | 0.7 | 100 |
| page.click_mark_pile | — | — | 3.0 | 100 |
| page.click_mark_root | 1.9 | 1.7 | 0.8 | 100 |
| page.ctx_mark_photo | 5.8 | 5.5 | 1.3 | 100 |
| page.filter_kind | — | — | 0.9 | 100 |
| page.fullscans_click_max | 0 | 0 | 0 | 0 |
| page.fullscans_folder_max | 0 | 0 | 0 | 0 |
| page.load | 419.3 | 367.9 | 226.9 | 3000 |
| page.reload_after_mark | 168.0 | 168.7 | 109.4 | 1000 |
| page.render_map_folder | 3.5 | 4.1 | 2.5 | 300 |
| page.render_map_root | 1.1 | 1.4 | 1.5 | 300 |
| page.search_name | 43.5 | 44.3 | 42.0 | 300 |
| page.sql_back_max | — | — | 0 | 0 |
| page.sql_dups_max | — | — | 2 | 2 |
| page.sql_filter | — | — | 0 | 0 |
| page.sql_per_click_max | 0 | 0 | 0 | 0 |
| page.tab_dups | 199.0 | 202.9 | 67.4 | 1000 |
| page.tab_dups_no_hash | — | — | 40.1 | 500 |
| page.tab_marks | 70.4 | 71.8 | 47.1 | 400 |
| page.view_files | 117.6 | 121.6 | 68.6 | 600 |
| page.view_photos | 20.2 | 20.4 | 20.4 | 300 |
| server.index_after_mark | 5.7 | 8.1 | 8.7 | 100 |
| server.index_cold | 387.9 | 432.4 | 456.8 | 2000 |
| server.index_warm | 6.2 | 8.2 | 5.7 | 100 |
| server.mark_during_verify | 947.4 | 113.7 | 106.3 | 500 |
| server.mark_max | 1.9 | 1.8 | 2.2 | 200 |
| server.mark_p50 | 1.6 | 1.5 | 1.3 | 30 |
| server.marks_bulk_300 | 6.6 | 6.8 | 6.6 | 150 |
| server.search_text | 1.6 | 1.4 | 1.0 | 200 |
| server.state | 0.7 | 0.7 | 0.7 | 50 |
| server.verify_unchanged | 6631.0 | 1325.1 | 1416.9 | 5000 |

These measurements do not establish Windows, Linux or USB disk performance, idle power or memory
use.
