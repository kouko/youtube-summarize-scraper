# TUI watch mode 在 herdr pane 內被不明停止 — what I tried and what happened

Tried on 2026-12-12, in a clean copy of the project at 6167e3d. How I tried each line and what came back: `docs/loom/2026-12-12-tui-watch-stray-stop/evidence/acceptance-test-evidence.md`.

這是修正後的重跑（上一輪測在 9c3f80d；之後的修正讓外部 CLI 在自己的工作階段執行時，仍會收到終端的中斷／結束訊號並一併結束）。這個修正碰到每一條要求所經過的摘要流程，所以四條都在新版本上完整重測，沒有沿用上一輪的結果。

## What you asked for, one line at a time

| # | What you asked for | Verdict | What happened | Re-run |
|---|---|---|---|---|
| 1 | 在 herdr pane 內啟動 TUI，選擇 `batch.watch: true` 且 LLM 使用 antigravity-cli 的 config，按 `r`，期間不按任何鍵：至少一部影片完成摘要後，執行仍維持 Running，這一輪抓完所有來源，並在 `watch_interval` 後出現 `watch: iteration 2 starting` | partly | 我在自己的假終端機裡用真的 `agy` 跑完整的 watch：摘要完成後沒有被停止，1 分鐘後準時進入第 2 輪，之後進入第 3 輪，整個 7 分鐘都沒有出現「停止」；終端上也沒有任何查詢序列。但我沒有碰你的 herdr pane，而且我模擬的終端回覆在舊版也重現不出停止，所以「herdr 裡真的不再被停」仍要你自己跑一次確認 | 已完整重測 |
| 2 | 讓 `agy` 在含有 TUI 的終端下執行時，它寫出的終端查詢序列不再出現在 TUI 所在的終端（寫入 0 bytes） | works | 用真的 `agy` 在假終端機下量：舊版往終端寫出 18 bytes 的查詢序列，新版是 0 bytes，摘要結果一樣是 "ok"（修正後重量兩次，結果相同） | 已完整重測 |
| 3 | 執行中按 `s` 仍會停止（既有行為不退化） | works | 在執行中按 `s`，這一輪結束後狀態變 Stopped、沒有進入下一輪；對應的自動測試也通過 | 已完整重測 |
| 4 | `go test ./...` 全數通過 | works | 我順手跑了一次全部測試，全數通過（含這次新增的「結束訊號會傳到外部 CLI」測試）；正式的結果由「合併前會自動執行、失敗就擋下的完整測試」把關 | 已完整重測 |

## 對你既有的資料做了什麼 (what this did to data you already had)

Nothing — 這個改動只改「外部 CLI 如何被啟動與如何收到結束訊號」，不讀寫你既有的檔案或設定。這一輪的測試全部在暫存目錄，並且每次啟動 TUI 都指定了自己的暫存設定資料夾，沒有開你的真實設定資料夾，也沒有對你正在跑的 TUI 或 herdr 做任何事。（上一輪有一次小意外：第一次試跑時 TUI 的檔案選擇器指到你的設定資料夾並啟動了一輪，當時因工具沒補齊在啟動階段就失敗，沒有抓取或摘要任何東西；這一輪沒有再發生。）

## I decided for you

- **用自己的假終端機取代你的 herdr pane** — 你要求不要碰 herdr，所以第 1 條只能機械式重現；改變這個做法的代價是需要你本人再跑一次。
- **用 TED-Ed 的 1 部影片、`watch_interval` 1 分鐘當最小設定** — 比你實際的 132 個來源小很多，只能證明「迴圈與摘要流程不被打斷」，不能證明長時間大量來源的情況。
- **沒有跑 `make deps`，而是把你本機已備好的內建工具複製進乾淨副本** — 全新 clone 若沒先執行 `make deps` 會無法編譯，這是環境問題，與本次改動無關，但新手會卡住。
- **我跑了完整測試一次** — 流程原本要我留給之後的測試關卡；結果只當輔助證據，正式結果以之後的關卡為準。
- **「按 `Ctrl+C` 時外部 CLI 是否一起結束」只靠自動測試確認** — 我沒有在真終端上手動送中斷訊號給 `ytss`，因為你的規則是不對不是我啟動的程序送訊號；這個行為由新增的自動測試驗證。

## Steps you told me to skip

Nothing — no step was skipped.

## Things I am not sure you want

- 第 1 條的最後一哩要你在 herdr 裡用你的 config 跑一輪 watch（不按鍵），看 log 是否沒有 `iteration 1 complete, stopping` 且出現 `iteration 2 starting`；你願意接受「機械重現通過 + 查詢序列實測 0 bytes」作為驗收，還是要等你自己跑完？
- 舊版在我的假終端機（回覆是我模擬的）下沒有被停止，所以我無法用「修好前會停、修好後不停」的對照來證明根因；證據是「查詢序列確實從 18 bytes 變 0 bytes」。這樣的證明力你可以接受嗎？
