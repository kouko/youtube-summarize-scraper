# TUI watch mode stray stop in herdr pane — plan
intent: 2026-12-12-tui-watch-stray-stop@1691de6
charter: 1.1

## Current State Evidence
- Forward: `summarizer/antigravity.go` Summarize builds `exec.CommandContext(ctx, binary, args...)` with piped stdin/stdout/stderr but default SysProcAttr, so the child inherits ytss's session.
- Reverse: callers reach CLI providers through `summarizer.newSingleProvider` (`summarizer/summarizer.go`); the TUI run goroutine in `tui/model.go` runPipelineWithConfig drives the pipeline.
- Error: stray terminal replies become key events; `tui/model.go` handleKey case "s" emits StopRunMsg, which cancels the run (`tui/model.go` StopRunMsg case).
- Data: probe `sigprobe.py` showed agy writing `\x1b]11;?\x07\x1b[>c\x1b[>q\x1b[c` to its controlling tty despite redirected stdio; herdr log shows agent detection at each stop.
- Boundary: same pattern in `summarizer/claude_code.go`, `summarizer/gemini.go`, `summarizer/qwen_code.go` Summarize; each has an injectable `binaryPath` field usable by tests.

## Task DAG

**W1-01 Run CLI summarizer subprocesses outside the TUI's terminal session**  after: none  acceptance: 1, 2, 3, 4
- Files: summarizer/summarizer.go, summarizer/antigravity.go, summarizer/claude_code.go, summarizer/gemini.go, summarizer/qwen_code.go, summarizer/antigravity_test.go
- Test: A1 positive: cli-child-runs-in-own-session; negative: cli-provider-timeout-still-kills. A2 positive: cli-child-runs-in-own-session; boundary: TestAntigravityCLISummarize_PassesPromptViaStdin. A3 positive: TestModelSKeyWhileRunningEmitsStopRun; boundary: TestModelStopRunMsgShowsStopped. A4 positive: go-test-all; negative: cli-provider-timeout-still-kills.
- Risk: agent-decided — Setsid via non-exported helper in summarizer.go shared by four providers (Rule of Three); no build tags, releases are darwin/linux only; Setsid escapes terminal SIGINT, ctx cancel still kills.

## Simplicity check
- Patch only antigravity.go (the observed offender) — declined: claude, gemini and qwen CLIs are terminal-aware agent CLIs sharing the identical exposure; one shared helper costs two tiny files.
- Fix in the TUI by filtering terminal replies from key input — declined: cannot reliably tell a reply byte from a typed key; removing terminal access at the source is smaller and total.
- Helper in summarizer.go without build tags — taken: releases and CI build darwin/linux only (.github/workflows/release.yml), so a Windows stub protects nothing.
- One session test in existing antigravity_test.go instead of a new test file — taken: session-leader, no-ctty and not-in-parent-session all follow from sid==pid; stdio piping already covered.

## Questions asked
① — what — 你按 r 是用鍵盤，還是用滑鼠點底部的 [r] Run？
① — what — 開始跑之後到停下來之間，有沒有在 TUI 視窗按過任何鍵？TUI 是不是跑在 tmux/herdr 這類 pane 裡？
① — what — 確認重述的需求與驗收條件是否是你要的（含自動開 PR 授權）

## Risks
1. Acceptance line 1 needs a real herdr pane and live LLM run; acceptance testing may only reproduce it with a pty probe plus the user's own run, disclosed in the report.
2. The early-stop swallowed by ResetContext stays unfixed (intent Out of scope); acceptance must not attribute stops in the first seconds to this change.
