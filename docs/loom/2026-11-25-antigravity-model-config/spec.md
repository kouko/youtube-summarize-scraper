# Pin the model used by the antigravity-cli provider — spec
intent: 2026-11-25-antigravity-model-config@37652e2
confirmed-behavior: 2026-11-26 @7be1429
pre-build-review: not-required — 純加法設定參數，不影響安全、隱私、不可逆資料、公開契約或跨系統架構；現有 fallback 流程吸收錯誤

## Requirements
REQ-1 — Config model key for antigravity-cli
  WHEN the user sets `llm.antigravity-cli.model` in the YAML config, the antigravity-cli summarizer shall pass `--model <value>` to agy on every Summarize call → Acceptance #1

REQ-2 — Omitted model key preserves current behaviour
  WHEN the config has no `llm.antigravity-cli.model` key, the antigravity-cli summarizer shall not pass any model flag to agy, preserving the existing interactive session persistence → Acceptance #2

REQ-3 — Invalid model surfaces through existing fallback
  WHEN agy rejects the specified model, the summarizer shall return an error that enters the existing provider fallback chain with a readable message → Acceptance #3

REQ-4 — Documentation updated
  WHEN the change ships, `config.example.yaml`, README backend list, and `docs/loom/specs/ytss-design.md` Config File section shall document the new `model` key with example values (e.g., `gemini-4-hydrogen-low`) → Acceptance #4

REQ-5 — Tests pass including updated model-flag test
  WHEN `go test ./...` runs, all tests pass; the existing test `TestAntigravityCLISummarize_ArgsHaveNoModelFlag` shall be rewritten to assert "unset → no flag, set → flag with value" → Acceptance #5

## Design decision
- Add optional `Model string `yaml:"model"`` to `AntigravityCLIConfig` in `config/config.go` — agent-decided: single key covers model + effort (e.g., `gemini-4-hydrogen-low`) per user decision at intent ①
- In `summarizer/antigravity.go`, when `opts.Model != ""` (populated from config), append `--model` and the value to agy args; otherwise pass no model flag — agent-decided: mirrors how claude-code/gemini-cli pass their model flags
- Preserve stdin piping for prompt; do not add `-p/--print` flag (agy reads stdin automatically when piped) — agent-decided: consistent with existing implementation
- On agy error, rely on existing `quotaErrorFrom` + fallback summarizer; no new error type — agent-decided: keeps error surface identical
- Update `config.example.yaml` with commented example `model: "gemini-4-hydrogen-low"` — agent-decided
- Update `docs/loom/specs/ytss-design.md` Config File section with `antigravity-cli` block documenting `model` — agent-decided
- Rewrite `TestAntigravityCLISummarize_ArgsHaveNoModelFlag` to check both branches — agent-decided: required for Acceptance #5

## Alternatives considered
- model + effort two keys (e.g., `model: gemini-4-hydrogen`, `effort: low`) — rejected: user chose single model key at intent ①; adds config surface without benefit since agy model names embed effort
- Hard-coded model allowlist in ytss — rejected: violates Constraint "no ytss-side model list"; agy is the authority
- Make model mandatory — rejected: violates Acceptance #2 (backward compatibility)

## Current state evidence
- Forward: `summarizer/antigravity.go:46` `Summarize()` builds args slice, currently only `--print-timeout`
- Reverse: `summarizer/summarizer.go:111` `newSingleProvider` matches `"antigravity-cli"` and reads `cfg.Antigravity`
- Error: `summarizer/antigravity.go:70` exec error wraps stderr; `quotaErrorFrom` maps quota exhaustion to `QuotaError`
- Data: `AntigravityCLIConfig` at `config/config.go:196` has `Path`, `Timeout` only — no `Model` field
- Boundary: change stops at antigravity-cli provider; other providers (claude-code, gemini-cli, qwen-code, openai-compat) untouched

## UI flows
N/A — this change adds a config key only; no new CLI command, TUI screen, or output format. The user edits YAML, restarts ytss, and sees the same summary output (faster/consistent if model pinned, identical if not).