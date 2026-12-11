intent: 2026-12-11-tui-watch-infinite-loop@52d6cc5
pre-build-review: not-required — 該變更僅影響 TUI 介面的使用者觸發時機，不觸及安全、隱私、公共合約或跨系統架構；皆 agent-decided

## Requirements
REQ-1 — watch 按鍵行為：按 `r` 時，讀取 config `batch.watch` 設定。
  → Acceptance #1：配合 `watch: true` 時，按 `r` 進入持續 watch mode（上一個 batch 結束後，等待 `watch_interval` 分鐘再自動開始下一個 batch，狀態持續 Running，直到按 `s` 停止）。

REQ-2 — 單次 batch 維持不變：配合 `watch: false`（或未設定）時，按 `r` 只跑一個 batch 結束後顯示 Stopped（原本行為，保留相容性）。

REQ-3 — `s` 鍵停止行為：按 `s` 會**直接停止**：立即取消 run context（`m.cancel()`），pipeline 中止當前處理（不再接收新影片、放棄排隊中項目），狀態回到 Stopped，底部提示改為 `[r] Run`。

REQ-4 — interval 間隔：`watch_interval` (預設 3 分鐘) 為兩個 batch 之間的等待時間；計時於 batch 結束後啟動，不影響 batch 內部的處理時間。

REQ-5 — config 重新載入：watch mode 進行中，channel / playlist 等資料來源設定於每輪 batch 開始時重新載入（下一輪生效）；`watch` 與 `watch_interval` 於按 `r` 時讀取一次，變更需按 `s` 後重新按 `r`（與 intent Out of scope 一致，不做即時生效）。

## Design decision
TUI `StartRunMsg` handler 重寫：
- 讀取 config `batch.watch`，決定是否進入無限迴圈
- `watch: true` → `runPipelineWithConfig` 直接返回一個進入循環的 goroutine，由 pipeline 內部自行根據 `watch_interval` 控制循環，不會因為 context 歸零而提早結束；唯一的停止途徑是使用者按 `s`（觸發 StopRunMsg）或發生致命錯誤。
- `watch: false` → 單次 batch 行為完全不變（原本的 context/cancel 邏輯繼續生效），跑完一個 batch 後回到 Stopped 狀態。
- 保留原本的 `defer m.state.SetRunning(false)`，確保 run 結束時 UI 能正確歸檔。
- `finishRunGeneration` 改為直接 `m.state.SetRunning(false)`，因為 watch mode 的結束是由 `StopRunMsg` 處理，而非 pipeline 結束時自動取消。

未變更：
- pipeline/pipeline.go 中的 `watch: true` 邏輯保持不變（已支援無限迴圈，只是 TUI 以前未利用該功能）。
- config.example.yaml 中的 `watch: true / watch_interval: 3` 設定保持不變。
- `StopRunMsg` / `RunFinishedMsg` 的 context 生命週期機制維持不變（只是觸發點改變）。

## Alternatives considered
- 不改 TUI，僅在 config.example.yaml 中加註「按 r 會跑一次」；理由：使用者明確要求改善 UX，讓其能持續運行而不需手動重啟，且改動範圍有限、風險低（只改觸發點，不改 pipeline）。
- 在 `runPipelineWithConfig` 增加額外參數傳遞到 pipeline；理由：已有 pipeline 支援 watch mode 循環，只需要 TUI 層正確啟用即可，避免額外設計與同步。

## Current state evidence
Forward: `tui/model.go` 中 `StartRunMsg` handler 目前僅支援單次 batch；改動後新增 watch mode 迴圈啟用邏輯。
Reverse: `runPipelineWithConfig` 已在 pipeline 內部支援 `watch: true` 迴圈（由 `BatchConfig.Watch` 判斷），此處僅調整 TUI 的觸發時機。
Error: 如 config 讀取失敗，會 `m.isRunning = false; m.state.SetRunning(false)` 並回報 ERROR event。
Data: `watch_interval` = 3（分鐘），`BatchConfig.Watch` = true 為可選設定。
Boundary: 變更僅在 `tui/model.go` 的 `StartRunMsg` handler 中；pipeline 內部行為不變。

## UI flows
1. TUI 啟動，配置面板已選好包含 `batch.watch: true` 的 ytss-config.yaml。
2. 按 `r`：
   - 狀態面板顯示 "Status: Running"。
   - 底部提示顯示 "[s] Stop"。
   - 上一個 batch 結束後，等待 watch_interval（3 分鐘）再自動開始下一個 batch，迭代號遞增。
   - 直到使用者按 `s` 停止，或發生不可回復錯誤。
3. 按 `s`：
   - 立即取消 context，直接停止：pipeline 中止當前處理，不再接收新影片。
   - 狀態回到 "Status: Stopped"。
   - 底部提示顯示 "[r] Run"。
4. config 設定 `watch: false`，或重新啟動 TUI：
   - 按 `r` → 單次 batch 結束後顯示 Stopped（保持原本行為）。

## UI flows (watch: false)
1. TUI 啟動，配置面板選好 `watch: false`（或預設值）。
2. 按 `r`：
   - 單次 batch 開始並結束。
   - batch 結束後，狀態回到 "Status: Stopped"。
   - 底部提示顯示 "[r] Run"。
   - 如需繼續，必須再次按 `r`。

## Carried details
- `watch: true` 需要在 config card 中顯示開關開關，以及 `watch_interval` 的分鐘數說明。
- `s` 鍵停止後，底部提示會從 `[s] Stop` 變成 `[r] Run`。
- watch mode 進行中，使用者可隨時按 `s` 停止；無論在 batch 處理中或批次間隔期間，按 `s` 皆立即取消 context、直接停止，不需等待當前影片完成。

## Questions asked
capture-intent — what — 你想讓按 r 直接進入無限循環而不是只跑一個 batch嗎？ — user (this is the original ask)
write-spec — behaviour — 按 r 時的畫面與流程是什麼？ — agent (self-decided from code analysis)
write-spec — consequence — watch mode 中止的唯一途徑是使用者按 s，context 並不會自動歸零 — agent (self-decided)