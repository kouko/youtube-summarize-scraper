# TUI watch mode: 按 r 直接進入無限循環
originator: kouko
kind: product
needs-design: yes — TUI 介面行為變更，現有 DESIGN.md 未覆蓋新的 watch mode 循環語意
evidence: [tui/model.go, config.example.yaml]
status: confirmed 2026-12-11
intent_confirmed_sha: 52d6cc56d712250fe61eb0b7f095745166ec15f5

## Problem
目前 TUI 的 watch mode：按 `r` 只會跑**一個 batch**，結束後狀態回到 Stopped，必須再按一次 `r` 才會開始下一輪。這導致使用者想要持續自動處理頻道/播放清單時，必須反覆手動按鍵，無法真正做到「放著不管它自己跑」。

## Proposed outcome
當 config 設定 `batch.watch: true` 時，按 `r` 會啟動無限循環：上一個 batch 結束後，等待 `watch_interval` 分鐘（預設 3 分鐘）再自動開始下一個 batch，直到使用者明確按 `s` 停止，或發生不可回復錯誤。`batch.watch: false` 維持單次 batch 行為。

## Acceptance
1. 啟動 TUI → 選好 config（含 `watch: true`）→ 按 `r` → 狀態面板顯示 "Status: Running"，底部提示顯示 `[s] Stop`。
2. 完成一個 batch → 等待 `watch_interval` 分鐘（不需按鍵） → 自動開始下一個 batch（狀態持續 Running，迭代號遞增）。
3. 按 `s` → 直接停止：立即取消 context，pipeline 中止當前處理（不再接收新影片、不等待當前影片完成）→ 狀態回到 "Status: Stopped"，底部提示顯示 `[r] Run`。
4. config 設定 `watch: false` 時，按 `r` → 跑完一個 batch 即停止，顯示 Stopped（維持原行為）。
5. 重啟 TUI → 不按 `r` 時預設顯示 Stopped。

## Constraints
- 既有 `batch.watch` / `watch_interval` 設定鍵不變
- 既有 CLI `./ytss watch` 行為不受影響（只改 TUI）
- `StopRunMsg` / `RunFinishedMsg` 現有 context 生命週期機制保持（只改觸發時機）

## Value case
受益者：每天啟動 ytss 並希望它持續處理新影片的使用者（即你自己）。現況每次只跑一輪需反覆按鍵，改完可真正「啟動即放著」。緊迫度：中（已有 VAD+threads 優化但無法充分利用，因為手動重啟間隙太長）。

## Out of scope
- CLI `watch` 子命令行為
- 平行處理多個 batch（架構限制：單一 consumer）
- 變更 `watch_interval` 的即時生效（需重新按 `r` 重載 config）

## Open questions
- none