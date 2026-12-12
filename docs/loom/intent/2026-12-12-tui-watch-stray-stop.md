# TUI watch mode 在 herdr pane 內被不明停止
originator: kouko
kind: engineering
needs-design: no — 不新增或改變使用者可見行為；watch 循環與 `s` 停止的行為已由 docs/loom/2026-12-11-tui-watch-infinite-loop/spec.md 定義，本次只讓實作符合該 spec
evidence: [ytss-output/logs/ytss.log, ~/.config/herdr/herdr-server.log, tui/model.go, summarizer/antigravity.go]
status: confirmed 2026-12-12
intent_confirmed_sha: 1691de6db823293744b01d369170701ac65a3de4
publication: automatic — authorized 2026-12-12 by kouko

## Problem
kouko 在 herdr 左側 pane 開 TUI、用 config（`batch.watch: true`）按 `r` 啟動 watch mode 後，沒有按任何停止鍵，執行卻在第一輪中途就被當成「使用者要求停止」：狀態變 Stopped、剩下的來源不再抓取、這一輪結束後不會進入等待與下一輪。2026-12-12 當天三次執行（09:2x、10:57、11:04）全部如此，最後一次 132 個來源只抓了約 25 個。結果是 watch mode 無法「放著自己跑」，每次都要人回來重按 `r`。

觀察到的證據（診斷，非設計）：
- 三次停止都落在 pipeline 呼叫 `agy`（antigravity-cli）產生摘要的期間；herdr log 在同一秒記錄該 pane 出現 Antigravity agent。
- 在假終端機中重現：`agy` 即使 stdin/stdout/stderr 全被導向，仍直接對控制終端寫出 4 個終端查詢序列（OSC 11、DA2、XTVERSION、DA1）。終端（herdr）的回覆會進到 TUI 的鍵盤輸入，TUI 唯一會在無人操作時進入的停止路徑即是收到 `s` 鍵。
- 獨立測試 TUI 的 watch 迴圈（不呼叫外部 CLI）：正常進入第 2 輪，迴圈本身無誤。

## Proposed outcome
在 herdr pane（或任何終端）內以 watch mode 執行時，pipeline 呼叫的外部 CLI 不再能影響 TUI 的輸入；只有使用者自己按 `s`（或確認離開）才會停止執行。

## Acceptance
1. 在 herdr pane 內啟動 TUI，選擇 `batch.watch: true` 且 LLM 使用 antigravity-cli 的 config，按 `r`，期間不按任何鍵：至少一部影片完成摘要後，執行仍維持 Running，這一輪抓完所有來源（log 有 `streaming batch complete` 或該輪錯誤訊息，但沒有 `watch: iteration 1 complete, stopping`），並在 `watch_interval` 後出現 `watch: iteration 2 starting`。
2. 讓 `agy` 在含有 TUI 的終端下執行時，它寫出的終端查詢序列不再出現在 TUI 所在的終端（可由假終端機重現測試驗證寫入 0 bytes）。
3. 執行中按 `s` 仍會停止（既有行為不退化）。
4. `go test ./...` 全數通過。

## Constraints
- 既有 `batch.watch` / `watch_interval` 設定鍵與 CLI `ytss run`/`watch` 行為不變。
- 摘要結果（stdout）與錯誤訊息（stderr）的取得方式不變；claude-code、gemini-cli、qwen-code 等其他 CLI provider 的呼叫結果不變。

## Out of scope
- 開始執行後最初約 3 秒內按 `s` 會被吞掉（畫面顯示 Stopped，但背景仍跑完一整輪）的另一個 bug。
- 新增停止原因的記錄或 UI 顯示。
- herdr 本身的設定或行為。

## Open questions
- none
