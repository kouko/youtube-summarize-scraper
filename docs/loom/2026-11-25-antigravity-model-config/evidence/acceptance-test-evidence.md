# Pin the model used by the antigravity-cli provider — acceptance test evidence

Tried on 2026-11-27, in a clean `git worktree` of the project at `cb131a3`
(full sha `cb131a3a9d2fe889e4c652296b41e4cbdb1707d5`), via README setup
(`make build`, which downloads yt-dlp and compiles ffmpeg + whisper from
source into `embedded/bin/darwin-arm64/`).

Environment: agy 1.5.18 authenticated (`agy models` lists
`gemini-4-hydrogen-low` plus the full interactive `/model` list).

## 1. 設定新鍵後，每次 agy 呼叫都實際帶上指定的模型（含檔位）；以單元測試驗證參數組裝，並以一次真實呼叫驗證實際生效（回應的模型/用量可辨識）。

- How I tried it (unit, arg assembly):
  `go test ./summarizer/ -run "TestAntigravityCLISummarize" -v -count=1`
  in the clean worktree. `TestAntigravityCLISummarize_ArgsModelFlag` was run
  with a fake `agy` that echoes its argv (`printf '%s' "$*"`):
  - struct model unset + opts.Model empty → args contain `--print-timeout`
    and NO `-m`/`--model`/`-p`/`--print`;
  - struct `model: "gemini-4-hydrogen-low"` → args contain
    `--model gemini-4-hydrogen-low`, and the result carries
    `result.Model == "gemini-4-hydrogen-low"`;
  - `SummarizeOptions.Model: "gemini-4-neon-medium"` over the struct field →
    args contain `--model gemini-4-neon-medium`.
- How I tried it (parse → factory wiring, probe
  `TestAcceptanceParse_ModelKey` in `config/` and
  `TestAcceptanceFactory_AntigravityModelWired` in `summarizer/`, temp probe
  files added by the tester and removed afterwards):
  - YAML with `llm.antigravity-cli.model: "gemini-4-hydrogen-low"` loaded via
    `config.Load`, then `NewSummarizer(cfg.LLM)` → the resulting
    `*AntigravityCLISummarizer` has `model == "gemini-4-hydrogen-low"`.
  - PASS both.
- How I tried it (real call, probe `TestAntigravityLive_SetModel` run with
  `YTSS_LIVE_AGY=1`, exercising the real `AntigravityCLISummarizer.Summarize`
  code path against real agy 1.5.18):
  - model = `gemini-4-hydrogen-low`, prompt `Reply with exactly the single
    word: hello`.
  - Returned in 5.21s: no error, `result.Model =
    "gemini-4-hydrogen-low"`, text == `hello`.
  - That agy actually received and enforced `--model` is proven by the
    inverse probe (section 3): a bogus value made real agy fail with
    `error: invalid model selection (--model "bogus-model…")`, i.e. agy
    reads the flag the summarizer sends.
  - The result.Model flows to the output frontmatter: `pipeline` sets
    `fmData.LLMModel = summaryResult.Model` and the frontmatter writer emits
    it as `llm_model` (file refs: pipeline/pipeline.go:982,1479;
    output/frontmatter.go:89).
- What came back: all probes PASS.
- Evidence: probe `test_antigravity_live_set_model` output
  `LIVE MODEL OK: model=gemini-4-hydrogen-low text="hello"`;
  `TestAntigravityCLISummarize_ArgsModelFlag`;
  summarizer/antigravity.go:47-54 (arg assembly);
  summarizer/summarizer.go:173-181 (factory wiring).

## 2. 未設定新鍵時不送任何模型參數，行為與現狀一致；既有使用者 config 不需改動即可繼續執行。

- How I tried it:
  - Unit: same `TestAntigravityCLISummarize_ArgsModelFlag` first block —
    with no model on the struct and empty `SummarizeOptions`, the fake agy
    echoed argv contains `--print-timeout` only; the loop asserts no
    `--model`/`-m` flag. PASS.
  - Parse probe `TestAcceptanceParse_ModelKey` second block: a YAML config
    with `antigravity-cli: { timeout: 900 }` and NO `model` key parses to
    `Model == ""`. PASS. `DefaultConfig()` likewise leaves `Model` empty
    (config/config.go:372-374) and the struct field is additive
    (`yaml:"model"`), so an existing config file (which never names the key)
    loads unchanged.
  - The rewritten test also keeps the original test's assertions that
    matter: `--print-timeout` present, and no `-p`/`--print` flag when
    piping (plan Risk 3 requirement). PASS in the same run.
  - The user's own `config.yaml` (current provider: gemini-cli) has no
    `antigravity-cli` block at all; loading such configs is covered by the
    additive-field rule above.
- What came back: PASS.
- Evidence: `TestAntigravityCLISummarize_ArgsModelFlag`,
  `TestAcceptanceParse_ModelKey`.

## 3. agy 拒絕無效的模型指定時，錯誤以可讀訊息進入現有 fallback 流程，不靜默失敗（原則 1）。

- How I tried it (real call, probe `TestAntigravityLive_InvalidModel` with
  `YTSS_LIVE_AGY=1`, real agy 1.5.18):
  - model = `bogus-model-that-does-not-exist-xyz`, real call.
  - agy rejected it in 1.84s with exit status 1; the summarizer surfaced a
    non-nil PLAIN error (not a `QuotaError`), whose stderr reads:
    `error: invalid model selection (--model "bogus-model-that-does-not-exist-xyz" --effort ""): model bogus-model-that-does-not-exist-xyz is not recognized as a known model or custom model in settings`
    followed by agy's full "Available models" list.
- How the existing fallback flow is engaged (existing suite, unchanged by
  this change):
  - `quotaErrorFrom` (summarizer/antigravity.go:70) maps quota-ish failures
    to `QuotaError`; everything else stays a plain error, which the
    existing `FallbackSummarizer` passes on to the next provider — covered
    by `TestFallback_NonQuotaError_TriesFallbackWithoutOpeningCircuit` and
    `TestFallback_QuotaError_ImmediatelySwitchesSameTask` in
    summarizer/fallback_test.go (pre-existing, in `go test ./...`).
  - Unit: `TestAntigravityCLISummarize_NonQuotaErrorNotMisclassified`
    (non-quota stderr stays a plain error) PASS in the clean-worktree run.
- What came back: PASS; no silent failure.
- Evidence: probe `test_antigravity_live_invalid_model` output
  `LIVE INVALID MODEL OK: error surfaced readable: antigravity-cli:
  execution failed: exit status 1 / stderr: error: invalid model selection
  (--model "bogus-model-that-does-not-exist-xyz" …)`.

## 4. config.example.yaml 與 README 說明新鍵與可用值範例（可用值範例如 `gemini-4-hydrogen-low`）。

- How I tried it: searched the three documents named in the spec for the
  model key and the example value:
  - `config.example.yaml` (lines 103-108): `antigravity-cli:` block gained
    `model: ""  # Optional model name (e.g. "gemini-4-hydrogen-low"); when
    set, passed as --model to agy on every call.` — PRESENT.
  - `docs/loom/specs/ytss-design.md` (lines 111-116): Config File section
    gained the `antigravity-cli:` block with the same `model` key and
    example — PRESENT.
  - `README.md` — NOT UPDATED. `git diff origin/main...HEAD -- README.md`
    is empty; README contains no mention of `model` for antigravity-cli
    and no `gemini-4-hydrogen-low` anywhere. Its Configuration section only
    says "See config.example.yaml for all available options" and details
    the openai-compat backend only (README.md:89-134).
- What came back: 2 of the 3 documents updated; README missing → **partly
  filled**.
- Evidence: diff stat of origin/main...HEAD (`README.md` absent);
  grep for `gemini-4-hydrogen-low` across `*.md` (matches only
  config.example.yaml and ytss-design.md in-repo docs, not README).
- Note: the spec (REQ-4) also names the "README backend list"; the intent
  line does as well. This is the one place the delivered work falls short
  of the written requirement.

## 5. `go test ./...` 全過；「不得送模型旗標」的既有測試改寫為「未設定時不送、設定時送指定值」。

- How I tried it:
  - `git show origin/main:summarizer/antigravity_test.go` shows the old test
    `TestAntigravityCLISummarize_ArgsHaveNoModelFlag` (asserts only that no
    model flag is sent). At `cb131a3` it is rewritten as
    `TestAntigravityCLISummarize_ArgsModelFlag`, asserting both directions:
    unset → no flag; struct-set → `--model <value>`; opts override →
    `--model <overridden>`; plus `result.Model` populated. PRESENT in the
    clean-worktree file summarizer/antigravity_test.go:67-132.
  - Targeted runs in the clean worktree: `go test ./summarizer/` and
    `go test ./config/` — all PASS (see sections 1-2).
  - Full suite: `go test ./...` run in the clean worktree. First run:
    FAIL in `fetcher` (`TestWidenedValueAppliesToRunYtDlp`):
    `FetchVideoMeta with metadataTimeout=3s failed: … signal: killed`.
    That package is untouched by this change (`git diff origin/main...HEAD
    -- fetcher/` is empty), and the failure reproduced the package's known
    timing sensitivity while `make build` (ffmpeg/whisper compilation) was
    saturating the machine concurrently. Re-run of that test alone:
    `--- PASS: TestWidenedValueAppliesToRunYtDlp (3.58s)`.
  - Full-suite clean re-run (no concurrent build load): see the re-run
    section below.
  - Full-suite clean re-run, after `make build` finished and probe files
    removed (no concurrent build load): `go test ./...` → exit 0, every
    package `ok` (cmd, config, docs/loom/*/evidence/probes, fetcher, lang,
    output, pipeline, subtitle, summarizer, transcriber, tui). The earlier
    `fetcher` timing failure did not reproduce; that package has zero diff
    on origin/main...HEAD.
  - Setup check: `make build` exit 0; `./ytss --version` →
    `v0.5.4-45-gcb131a3`; `./ytss --help` lists the channel/video/run
    commands — the clean copy builds and runs.
- Evidence: test runs recorded above; full-suite log at
  `full-suite-rerun.log` in the tester's temp dir (exit 0); fetcher diff
  empty on origin/main...HEAD.
- Note on the "go test ./..." row: this file records what I ran; the
  package-test command's own gate run is performed before acceptance.

## Re-run on 2026-11-27, at aa43159 (full sha aa431594e8062981f86549474540cc078a506239)

The only gap in the cb131a3 run was Acceptance line 4's README surface; the
fix commit aa43159 ("docs: document antigravity-cli model key in README")
adds that documentation and touches nothing else
(`git show aa43159 --name-only` → only README.md). Re-verified in a fresh
`git worktree` at aa43159.

- 1: carried over — the fix diff changes only README.md; the summarizer
  args, factory wiring, parse probe and live-agy probes are byte-identical
  to the cb131a3 run (no code change between cb131a3 and aa43159), so the
  earlier probe evidence stands.
- 2: carried over — same reason: no code or config change in the fix.
- 3: carried over — same reason.
- 4: re-tested — README surface, in full, on the clean worktree:
  - README.md now contains "Antigravity-cli model configuration:" (line
    127) documenting the optional `model` key under `llm.antigravity-cli`,
    the example `model: "gemini-4-hydrogen-low"`, and the unset behaviour
    verbatim: "When unset, agy uses its persistent interactive-session
    model selection (no `--model` flag sent)".
  - The example yaml block (README.md:138-143) extracts and parses as
    valid YAML (`{'antigravity-cli': {'path': '', 'timeout': 300,
    'model': 'gemini-4-hydrogen-low'}}`); README.md fence count is 22 =
    even, so no fence is left open.
  - Defect found during re-test: the example line
    `timeout: 300  # Seconds per LLM request (default: 300 = 5 min)`
    (README.md:141) contradicts the actual default — 900 seconds
    (`config/config.go:372-374` `DefaultConfig` → `Antigravity.Timeout:
    900`, and config.example.yaml:105 `timeout: 900  # ... (default: 900 =
    15 min)`). A user who copies the README block verbatim silently gets a
    300 s timeout, not the 900 s default the comment claims. The
    `config.example.yaml` requirement of this line was already verified in
    the cb131a3 run (README.md:138-143 is the only new surface).
  - Verdict: the line's requirement (config.example.yaml + README explain
    the new key with an example value) is now met → **works**, with the
    timeout-default misstatement returned as a finding.
- 5: re-tested — `go test ./...` on the clean worktree at aa43159:
  - First run: exit 1 — `fetcher` failed `TestWidenedValueAppliesToRunYtDlp`
    again with `FetchVideoMeta with metadataTimeout=3s failed: … signal:
    killed`, the same known timing flake recorded in the cb131a3 run;
    `git diff origin/main...HEAD -- fetcher/` is 0 lines (package
    untouched).
  - `go test ./fetcher/` alone: PASS (2.5 s).
  - Clean full re-run (no concurrent load): `go test ./...` → exit 0, 16
    packages `ok`, no FAIL lines. Log at `go-test-aa43159-rerun.log` in
    the tester's temp dir.
  - Setup check on the fresh worktree: `make build` exit 0; `./ytss
    --version` → `v0.5.4-47-gaa43159`; `./ytss --help` lists the
    channel/video/run/tui commands.

## Re-run on 2026-11-27, at 5ded931 (full sha 5ded93151a695a6b177f203e5d0d559332d9c32f)

Fresh `git worktree` at 5ded931 (detached HEAD). `git diff aa43159..5ded931
--name-only` → only README.md plus the two loom docs commits; no code,
config or test change. The fix addresses the two findings of the aa43159
run: the antigravity content is now its own `#### Antigravity-cli (agy)`
heading, and the example states the real 900 s default.

- 1: carried over — the fix diff changes only README.md; the summarizer
  args, factory wiring, parse probe and live-agy probe results are
  byte-identical to the cb131a3 run (proven again at aa43159).
- 2: carried over — same reason.
- 3: carried over — same reason.
- 4: re-tested — README surface, in full, on the clean worktree at 5ded931:
  - Heading structure: `#### OpenAI-compatible servers (single or multiple)`
    (README.md:99) → its Naming rules list (README.md:127-131) and
    Breaking-change blockquote (README.md:133-134) → blank line (135) →
    `#### Antigravity-cli (agy)` (README.md:136), a sibling subsection
    under `### Configuration`. The Naming rules list and breaking-change
    note are back inside the openai-compat subsection, each preceded by a
    blank line (126, 132). Heading sequence elsewhere unchanged and sane
    (`### Configuration` 89 → the two `####` subsections 99/136 →
    `### Commands` 154); README fence count 22 = even.
  - The example yaml block (README.md:146-151) now says
    `timeout: 900            # Seconds per LLM request (default: 900 = 15
    min)` and parses as valid YAML:
    `{'antigravity-cli': {'path': '', 'timeout': 900, 'model':
    'gemini-4-hydrogen-low'}}`.
  - Cross-check of the 900 s default: `DefaultConfig` →
    `Antigravity: AntigravityCLIConfig{Timeout: 900}`
    (config/config.go:372-374); struct comment `// Seconds per LLM request
    (default: 900)` (config/config.go:211); config.example.yaml:105
    `timeout: 900  # ... (default: 900 = 15 min)`. All agree with the README
    example now.
  - The section still documents the optional `model` key, the
    `gemini-4-hydrogen-low` example value, and the unset behaviour verbatim
    ("When unset, agy uses its persistent interactive-session model selection
    (no `--model` flag sent)", README.md:140-141). config.example.yaml's
    model-key block (103-108) is unchanged. → works.
- 5: re-tested — `go test ./...` on the clean worktree at 5ded931:
  - Setup check: `make build` exit 0; `./ytss --version` →
    `v0.5.4-49-g5ded931`; `./ytss --help` lists the channel/video/run/tui
    commands.
  - Full suite: `go test ./...` → exit 0 on the first run; 16 packages `ok`
    (cmd, config, fetcher, lang, output, pipeline, subtitle, summarizer,
    transcriber, tui, plus the four evidence/probes packages); no FAIL
    lines. The known fetcher timing flake did not reproduce. Log at
    `go-test-5ded931.log` in the tester's temp dir.

## Re-run on 2026-11-27, at ad1acab (full sha ad1acabbed7eed3583be4b576946fbe1059a7dd9)

Fresh `git worktree` at ad1acab (detached HEAD). The functional fix commit
ad1acab is the only code change since 5ded931. `git diff 5ded931..ad1acab --
'*.go' ':!*_test.go'` shows exactly two hunks:
- config/config.go — gofmt alignment of the `AntigravityCLIConfig` struct
  field comments; `git diff -w 5ded931..ad1acab -- config/config.go` is
  empty, so purely whitespace, no semantic change.
- summarizer/antigravity.go — 2 added comment lines citing agy 1.5.18 as
  the grounding for the `--model` flag.

Test changes: config/config_test.go adds `TestLoad_AntigravityModelKey` and
`TestLoad_AntigravityModelAbsent`; summarizer/summarizer_test.go extends
`TestNewSingleProvider_Antigravity` with a model-set assertion and adds
`TestNewSingleProvider_AntigravityModelAbsent`. Docs change: a "Superseded"
blockquote appended to docs/loom/specs/2026-05-31-antigravity-cli-backend.md
(prose only). The Acceptance-line-4 surfaces (README.md, config.example.yaml,
docs/loom/specs/ytss-design.md) have 0 lines of diff since 5ded931.

### New/extended tests — RED→GREEN capability (checked by reading the assertions; source not mutated)

- `TestLoad_AntigravityModelKey`: writes YAML `llm.antigravity-cli.model:
  "gemini-4-hydrogen-low"`, `Load`s it, asserts
  `cfg.LLM.Antigravity.Model == "gemini-4-hydrogen-low"`. Regression it
  catches: a missing/misnamed `yaml:"model"` tag or field leaves `Model`
  empty (DefaultConfig sets only `Timeout: 900`, config/config.go:372-374)
  → t.Errorf fires.
- `TestLoad_AntigravityModelAbsent`: YAML with `timeout: 900` and no
  `model` key asserts `Model == ""` — catches a non-empty default being
  injected.
- `TestNewSingleProvider_Antigravity` (extended): builds
  `config.LLMConfig{Antigravity: {Timeout: 900, Model:
  "gemini-4-hydrogen-low"}}`, calls `newSingleProvider("antigravity-cli",
  cfg)` (the factory wires `model: cfg.Antigravity.Model`,
  summarizer/summarizer.go:187-192), asserts
  `(*AntigravityCLISummarizer).model == "gemini-4-hydrogen-low"` — catches
  the factory dropping the field.
- `TestNewSingleProvider_AntigravityModelAbsent`: asserts `ag.model == ""`
  when the key is absent — catches a hardcoded model being injected.
- Both files are internal packages (`package config`, `package
  summarizer`), so the assertions read the real unexported field and
  function directly; no stub can mask a wiring regression.

### Targeted runs at ad1acab (GREEN)

- `go test ./config/ -run 'TestLoad_Antigravity' -v -count=1` → PASS
  `TestLoad_AntigravityModelKey` and `TestLoad_AntigravityModelAbsent`;
  `ok github.com/kouko/youtube-summarize-scraper/config 0.636s`.
- `go test ./summarizer/ -run
  'TestNewSingleProvider_Antigravity|TestAntigravityCLISummarize_ArgsModelFlag|TestAntigravityCLISummarize_NonQuotaErrorNotMisclassified'
  -v -count=1` → PASS all four (both provider-wiring tests, the rewritten
  args test, the non-quota error classification);
  `ok github.com/kouko/youtube-summarize-scraper/summarizer 1.534s`.
  `TestAntigravityCLISummarize_ArgsModelFlag` (unchanged since cb131a3)
  still covers unset → no flag, set → `--model <value>`, opts override.

- 1: carried over — the fix changes no behavior (diff is alignment,
  comments, tests, prose); the live agy evidence from cb131a3 and the
  rewritten-args unit test stand. The new parse→factory tests, run at
  ad1acab, additionally prove the pinned model reaches the summariser.
- 2: carried over — same reason; the new absent-key tests, run at ad1acab,
  re-prove "no key → empty → no flag".
- 3: carried over — same reason; error and fallback code untouched.
- 4: re-tested — the three documents, re-checked at ad1acab:
  README.md:136-151 (`#### Antigravity-cli (agy)` subsection with the model
  key, `gemini-4-hydrogen-low` example, `timeout: 900`, and the
  unset-behaviour line); config.example.yaml:103-108 (model-key block);
  docs/loom/specs/ytss-design.md:111-116 (same block).
  `git diff 5ded931..HEAD -- README.md config.example.yaml
  docs/loom/specs/ytss-design.md` is 0 lines — content unchanged and
  complete since the previous round. → works.
- 5: re-tested — `go test ./...` at ad1acab:
  - First attempt before the setup step failed to build: `embedded` and the
    packages importing it (`pipeline`, `tui`, two older evidence/probes
    packages) failed with `pattern bin: cannot embed directory bin:
    contains no embeddable files` — a clean-copy setup artifact, not a test
    failure; the README build step (`make build`) provisions
    `embedded/bin/<os>-<arch>`.
  - Setup check: `make build` exit 0 (downloads yt-dlp, compiles ffmpeg +
    whisper from source into `embedded/bin/darwin-arm64/`);
    `./ytss --version` → `v0.5.4-51-gad1acab`; `./ytss --help` lists the
    channel/video/run/tui commands.
  - Full suite after setup: `go test ./...` → exit 0, every package `ok`
    (cmd, config, fetcher, lang, output, pipeline, subtitle, summarizer,
    transcriber, tui, plus the five evidence/probes packages), no FAIL
    lines; the known fetcher timing flake did not reproduce. Log at
    `go-test-ad1acab-rerun.log` in the tester's temp dir.
  - The suite includes the new config and summarizer wiring tests (run
    individually above and again inside this full run).

## Re-run on 2026-11-28, at 474c3ac (full sha 474c3ac2b118dce68a35bc89131737867355b0c7)

Fresh `git worktree` at 474c3ac (detached HEAD). Repair range
ad1acab..474c3ac contains exactly one code commit, 474c3ac, touching only
`tui/bridge_test.go` (plus loom docs commits 769a96f/69da15e). The fix is a
test-side TOCTOU: `TestBridgeNotifiesAfterApply` previously polled the
applied state (`state.Snapshot().Stats.Success == 1`) and then read the
notify counter; the consumer goroutine applies the event and calls notify in
the same iteration, so under CI `-race` the poller could observe Stats
applied before the consumer reached the notify call. The fixed test waits on
the callback itself (`n.Load() > 0`) and then asserts the event was applied
(`state.Snapshot().Stats.Success != 1` → error). No production code changed.

- 1: carried over — the repair diff is test-only (`git diff ad1acab..474c3ac
  -- ':!tui/bridge_test.go' ':!docs/**'` is empty); the summarizer arg
  assembly, factory wiring, parse probes and live agy probes from the
  cb131a3/ad1acab runs stand.
- 2: carried over — same reason; no config or code change.
- 3: carried over — same reason.
- 4: carried over — `git diff ad1acab..474c3ac -- README.md
  config.example.yaml docs/loom/specs/ytss-design.md` is 0 lines; sanity
  grep re-confirms `gemini-4-hydrogen-low` present in all three
  (README.md ×2, config.example.yaml ×1, ytss-design.md ×1).
- 5: re-tested — full suite on the clean worktree at 474c3ac:
  - Setup check: `make build` exit 0 (yt-dlp/ffmpeg/whisper already
    provisioned by the project's own scripts — copied from the repo's
    embedded/bin and scripts confirmed skip-existing; no rebuild);
    `./ytss --version` → `v0.5.4-54-g474c3ac`; `./ytss --help` lists the
    channel/video/run/tui commands.
  - Repair test under race: `go test -race ./tui/ -run
    TestBridgeNotifiesAfterApply -count=3 -v` → PASS ×3,
    `ok github.com/kouko/youtube-summarize-scraper/tui 2.270s`.
  - Full tui suite under race: `go test -race ./tui/ -count=1` →
    `ok … 5.710s`.
  - Full suite: `go test ./...` — first run FAIL in `fetcher`
    (`TestWidenedValueAppliesToRunYtDlp`, `FetchVideoMeta with
    metadataTimeout=3s failed: … signal: killed`), the same pre-existing
    timing flake recorded in every earlier round; `git diff
    origin/main...HEAD -- fetcher/` is 0 lines. Isolated re-run:
    `go test ./fetcher/ -run TestWidenedValueAppliesToRunYtDlp -count=1 -v`
    → PASS (1.63s). Clean full re-run (no concurrent load):
    `go test ./...` → exit 0, 16 packages `ok`, no FAIL lines. Logs at
    `go-test-474c3ac.log` and `go-test-474c3ac-rerun.log` in the tester's
    temp dir.
  - The rewritten `TestAntigravityCLISummarize_ArgsModelFlag` and the
    config/summarizer wiring tests pass inside this full run (their
    targeted runs at ad1acab are in the previous section).
