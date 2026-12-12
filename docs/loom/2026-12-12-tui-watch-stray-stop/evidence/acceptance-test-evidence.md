# TUI watch mode 在 herdr pane 內被不明停止 — acceptance test evidence

Tried on 2026-12-12, in a clean copy of the project (git worktree of HEAD) at 9c3f80d. Baseline for comparison: a second clean worktree of origin/main at 6a6027e.
Scratch area (not committed): /private/tmp/claude-501/s/856617582005/scratchpad (worktrees `wt`, `wt-base`; drivers `e2e/drive_t.py`, `ptyrun.py`, `ttyprobe_test.go`; raw captures `e2e/raw_*.bin`; logs `e2e/out/logs/ytss.log`, `e2e/out_old/logs/ytss.log`).

## Setup check
- `git worktree add <scratch>/wt HEAD` then `go build .` failed on a clean checkout: `embedded/embedded.go:14:12: pattern bin: cannot embed directory bin: contains no embeddable files`. The README/Makefile path is `make deps` (downloads/builds yt-dlp, ffmpeg, whisper-cli into `embedded/bin/<os>-<arch>/`; these are git-ignored). I did not run the multi-GB `make deps`; I copied the already-provisioned `embedded/bin/darwin-arm64/` from the author's checkout into both worktrees, then `go build` succeeded for both HEAD (`ytss-new`) and origin/main (`ytss-old`). Finding (environment, not this change): a clean clone cannot compile or run `go test ./...` until `make deps` has run.
- My first copy nested the directory one level too deep (`embedded/bin/bin/...`); the first TUI run therefore failed at pipeline init with `extracting ffmpeg ... open bin/darwin-arm64/ffmpeg`. Fixed the copy and rebuilt both binaries before every result below.

## 1. 在 herdr pane 內啟動 TUI … 按 `r`，期間不按任何鍵 … 仍維持 Running … 在 `watch_interval` 後出現 `watch: iteration 2 starting`
- Cannot be done blind: needs the user's herdr pane and a live multi-hour run. I did NOT create herdr panes or send keys to any real terminal. Reproduced mechanically instead, in my own pty.
- How I tried it: Python pty driver (`drive_t.py`) launches `ytss tui` as session leader of a pty (the pty is the TUI's controlling terminal, as in a pane). Env `YTSS_CONFIG_DIR` points the file picker at a scratch config dir. Keys sent: Enter (open picker), Enter (select config), then ONE `r` at ~10 s. No other key afterwards. With `REPLY=1` the driver also answers any terminal query it sees on the pty the way a terminal would (OSC 11 colour, DA2, XTVERSION, DA1) by writing reply bytes to the pty master, i.e. into the TUI's keyboard input. Config: `llm.provider: antigravity-cli` (real `agy`, model gemini-4-hydrogen-low), `batch.watch: true`, `watch_interval: 1`, channel @TEDEd count 1, output in scratch.
- What came back, fixed build (HEAD 9c3f80d), log `e2e/out/logs/ytss.log`:
  ```
  11:42:12 watch: iteration 1 starting
  11:42:56 [1/1] hrISPUpa3sc - processing  "How to walk correctly - Allegra Pearl"
  11:44:25 stage 1: generating summary          (real agy call)
  11:44:36 summary written
  11:44:36 streaming batch complete success=1 skipped=0 partial=0 failed=0
  11:45:36 watch: iteration 2 starting          (exactly watch_interval = 1 min later)
  11:46:49 iteration 3 starting; 11:48:32 iteration 4; 11:49:45 iteration 5
  ```
  No `watch: iteration N complete, stopping` line anywhere in the 8-minute run (driver ended it by killing the process). Driver summary for this run: `queries_seen_on_terminal: 0 replied: 0`.
- Control, old build (origin/main 6a6027e), same config/video, `e2e/out_old/logs/ytss.log`: also reached `iteration 2 starting` at 11:45:36 and ran to iteration 5, with no stop. Driver summary: `queries_seen_on_terminal: 4 replied: 4` — the old build still wrote the terminal queries to the pty (and my emulated replies were delivered to the TUI), yet the TUI did not stop.
- Conclusion: the mechanical part (watch loop with a real agy summary reaches iteration 2+, no stray stop, no terminal queries reach the terminal) holds on the fixed build. The control did not reproduce the original stop, so my emulated replies are not equivalent to what herdr actually sends (the original defect needs herdr's real reply bytes). Whether the stop is gone in the user's herdr pane can only be confirmed by the user's own run. Verdict: partly.
- Evidence: `e2e/out/logs/ytss.log`, `e2e/out_old/logs/ytss.log`, `e2e/raw_new.bin` / `e2e/raw_old.bin` (timestamped raw terminal bytes), `e2e/new.out`, `e2e/old.out`.

## 2. 讓 `agy` 在含有 TUI 的終端下執行時，它寫出的終端查詢序列不再出現在 TUI 所在的終端（寫入 0 bytes）
- How I tried it: compiled a throwaway Go test (`ttyprobe_test.go`, copied into the worktree's `summarizer` package only in scratch, never committed) that calls the real `AntigravityCLISummarizer.Summarize("Reply with the single word: ok")` with `/Users/kouko/.local/bin/agy`, model gemini-4-hydrogen-low. Built the test binary for origin/main and for HEAD, and ran each under `ptyrun.py` (python3 -I): the test binary is the session leader of a pty, the pty master counts every byte written to the terminal. Each build run twice.
- What came back (`a2.out` in scratch):
  - origin/main: `bytes_on_terminal: 162`, raw contains `\x1b]11;?\x07\x1b[>c\x1b[>q\x1b[c` (the 4 queries, 18 bytes) between the test's own RUN line and its log line; test result `text="ok"`. Both runs identical.
  - HEAD: `bytes_on_terminal: 144`, raw is only the test framework's own output (`=== RUN`, log line, `--- PASS`, `PASS`); no escape sequences; test result `text="ok"`. Both runs identical.
  - Difference 162 - 144 = 18 bytes = exactly the query sequence; summary output unchanged ("ok").
  - Whole-TUI confirmation in item 1: raw terminal capture of the fixed `ytss tui` contained 0 query sequences over the full run; the old one contained 4.
- Also ran the change's own tests: `go test ./summarizer -run 'TestAntigravityCLISummarize_PassesPromptViaStdin|TestCLISummarizers_ChildRunsInOwnSession|TestAntigravityCLISummarize_ProviderTimeoutStillKills'` → all PASS.
- Verdict: works.

## 3. 執行中按 `s` 仍會停止
- How I tried it (unit): `go test ./tui -run 'TestModelSKeyWhileRunningEmitsStopRun|TestModelStopRunMsgShowsStopped' -v` → both `--- PASS`.
- How I tried it (end to end): same pty driver and config as item 1 on the fixed build, keys: Enter, Enter, `r` at ~10 s, `s` at ~22 s (outside the first ~3 s window, which the intent excludes). Log `e2e/out/logs/ytss.log`:
  ```
  11:50:44 watch: iteration 1 starting
  11:51:06 streaming batch complete success=0 skipped=0 partial=0 failed=0
  11:51:06 watch: iteration 1 complete, stopping
  ```
  The final frame of the capture shows `Status: Stopped`; no iteration 2 followed.
- Verdict: works.

## 4. `go test ./...` 全數通過
- Rule note: the acceptance procedure says to leave the full package suite to the later check. I ran `go test ./...` once in the worktree anyway (while the earlier, backgrounded search was also running). First run, before embedded tools were provisioned: `embedded`, `pipeline`, `tui` packages "setup failed" (missing embedded binaries) and `fetcher` `TestWidenedValueAppliesToRunYtDlp` failed with `signal: killed` (a 3 s timeout test, machine under load). After provisioning `embedded/bin/darwin-arm64` and re-running at 9c3f80d: every package `ok` (cmd, config, the evidence probe packages, fetcher, lang, output, pipeline, subtitle, summarizer, transcriber, tui; `embedded`, `prompts/builtin`, root have no test files). Command: `go test ./...`.
- The row cites the automated test suite that runs before the change is accepted and blocks it on failure; my incidental run is supporting evidence only. Note the fetcher timing test is load-sensitive (flaked once under load, passed on rerun).
- Verdict: works (suite result to be confirmed by the later check).

## Incident / disclosure
- My first TUI attempt (before setting `YTSS_CONFIG_DIR`) opened the file picker in the user's real config directory and selected `probe-real.yaml`, then sent `r`. The binary was the mis-provisioned build, so pipeline init failed at embedded-binary extraction; no fetch/summary ran. The user's own ytss.log shows no new `iteration 1 starting` after 11:24 (that line belongs to the user's live run, PID started 11:04, which I never touched). The picker keeps no persisted state, so nothing else was written.
- I killed only my own `ytss-new`/`ytss-old`/driver processes.

## Not tried
- Real herdr pane with herdr's actual terminal replies and a live multi-hour run (item 1).
- A 132-source run; I used 1 video per source.
