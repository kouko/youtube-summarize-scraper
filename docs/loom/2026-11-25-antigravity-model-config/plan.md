# Pin the model used by the antigravity-cli provider — plan
intent: 2026-11-25-antigravity-model-config@37652e2
spec: docs/loom/2026-11-25-antigravity-model-config/spec.md@baaa11b
charter: 1.1

## Task DAG

Wave 1 (independent tasks may run concurrently):

**W1-01 Add Model field and wire the factory**  after: —  acceptance: 2
- Files: config/config.go, config/config_test.go, summarizer/summarizer.go, summarizer/summarizer_test.go
- Test: A2 positive: model_key_parsed_and_wired; boundary: absent_key_leaves_model_empty.
- Risk: Additive field; agent-decided — mirrors claude-code wiring, no ytss-side validation (spec REQ-1/REQ-2).

**W1-03 Document the model key**  after: —  acceptance: 4
- Files: README.md, docs/loom/specs/ytss-design.md
- Test: A4 positive: docs contain model key documentation; negative: docs missing model key documentation.
- Risk: Docs only; agent-decided — example uses the tested value gemini-4-hydrogen-low.

Wave 2:

**W1-02 Pass the model flag to agy**  after: W1-01  acceptance: 1, 2, 3, 5
- Files: summarizer/antigravity.go, summarizer/antigravity_test.go
- Test: A1 positive: model_flag_sent_when_set; negative: no_flag_when_unset. A2 positive: model_flag_sent_with_different_value; boundary: no_flag_when_unset. A3 positive: error_raised_for_invalid_model; negative: invalid_model_error_surfaces. A5 positive: args_constructed_correctly; boundary: args_test_rewritten.
- Risk: Flag contract from agy 1.5.15; agent-decided — opts.Model overrides config like claude-code (spec REQ-2/REQ-3).

## Simplicity check
- Combine the three tasks into one — declined: config, summarizer and docs are separate module boundaries with a real dependency (factory needs the struct field first).
- Skip the live test and verify by hand only — declined: Acceptance #1 requires a real call; an env-gated live test mirrors `summarizer/claude_code_live_test.go` and never runs in CI.
- Ship docs inside W1-02 — declined: docs-only files are disjoint from the code task and carry their own Acceptance line.

## Questions asked
① — what — 設定面採單一 model 鍵還是 model + effort 兩鍵？
② — behaviour — 你下 ___ 會看到 ___；___ 的情況會 ___。對嗎？（設定 model → log 顯示 provider=antigravity-cli model=<值>；未設定 → 與現狀一致；無效 model → 錯誤可見並走 fallback）
(capture-intent 前) — what — 要選哪個方案（A 走 loom 改 ytss、B 先多測幾組、C 只改互動式 /model）？
(capture-intent 前) — what — 先補測更多模型組合再定，還是直接開 loom 修 ytss？

## Risks
1. A later agy release may rename or drop the flag; it is passed verbatim and failures surface through the existing fallback — no ytss-side allowlist.
2. The live acceptance call consumes Antigravity quota and needs an authenticated agy; the test is env-gated and skipped in CI.
3. The existing model-flag test is rewritten, not deleted; its "no -p/--print when piping" assertions must survive the rewrite.
