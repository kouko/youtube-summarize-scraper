# whisper.cpp VAD + thread tuning — plan

intent: 2026-12-03-whisper-vad-thread@dd72c43
charter: 1.1

## Task DAG

Wave 1 (independent tasks may run concurrently):

**W1-01 Add VAD config field and wire transcriber factory**  after: —  acceptance: 1, 3
- Files: config/config.go, config/config_test.go, transcriber/transcriber.go
- Test: A1 positive: vad_flag_when_enabled; boundary: no_vad_flag_when_disabled. A3 positive: vad_model_resolved_from_model_sources; negative: vad_model_missing_returns_error.
- Risk: Additive fields; agent-decided — mirrors existing model source pattern (REQ-1/REQ-3).

**W1-02 Add threads config field and flag assembly**  after: —  acceptance: 2
- Files: config/config.go, config/config_test.go, transcriber/transcriber.go
- Test: A2 positive: thread_flag_when_set; boundary: no_thread_flag_when_unset_or_zero.
- Risk: Additive field; agent-decided — default OFF preserves backward compat.

**W1-03 Add VAD model source entry**  after: —  acceptance: 3
- Files: config/config.go (WhisperConfig.ModelSources), config.example.yaml
- Test: A3 positive: vad_model_downloaded_via_existing_mechanism; negative: vad_model_missing_returns_error.
- Risk: ~1 MB extra model; agent-decided — default OFF avoids extra download for unchanged configs.

Wave 2 (depends on Wave 1):

**W1-04 Unit tests for VAD/threads flag assembly and backward compat**  after: W1-01,W1-02,W1-03  acceptance: 1, 2
- Files: transcriber/transcriber_test.go, config/config_test.go
- Test: A1 positive: runWhisper_invokes_vad_when_enabled; negative: runWhisper_no_vad_when_disabled. A2 positive: runWhisper_passes_t8_when_set; boundary: no_t_flag_when_unset. A3 positive: model_path_resolution_includes_vad.
- Risk: New test file; agent-decided — follows existing pattern in antigravity_test.go.

**W1-05 Live probe on 3 test audio files with VAD enabled**  after: W1-01,W1-02  acceptance: 4
- Files: (ad-hoc script / manual probe)
- Test: A4 positive: transcribe_completes_and_produces_nonempty_srt; negative: transcribe_fails_on_vad_enabled.
- Risk: Requires local audio; agent-decided — uses macOS `say` to generate 3 zh/en test WAVs, no network.

**W1-06 Ensure full test suite passes**  after: W1-04  acceptance: 5
- Files: (package suite)
- Test: A5 positive: go_test_passes; negative: go_test_fails.
- Risk: Pre-existing fetcher flake may appear; agent-decided — rerun in isolation if needed.

## Simplicity check

- Combine W1-01..W1-03 into one config task — declined: config struct, model sources, and flag assembly are separate module boundaries with real dependencies (factory needs struct fields first).
- Skip live probe and verify by hand only — declined: Acceptance #4 requires concrete evidence on 3 test audio files; an env-gated live probe mirrors acceptance patterns.
- Ship docs inside W1-01 — declined: docs (config.example.yaml) carry Acceptance #3 and are disjoint from code logic.

## Questions asked

- `1 — what` 確認是否要正式啟動此流程（將產生 docs/loom/intent/2026-12-03-whisper-vad-thread.md 並開始 write-plan），或是直接讓我開始修改 code 與 config？

## Risks

- `agent-decided — thread count default 8 may change decode time on pure‑speech videos; will test on 3 videos after code change.`
- `agent-decided — Silero VAD model download adds ~1 MB and init latency; default OFF preserves backward compat.`
- `agent-decided — Config key naming: whisper.vad and whisper.threads chosen; must not clash with existing keys.`
