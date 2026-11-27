# 釘住 antigravity-cli 使用的模型 — 我試了什麼、結果如何

Tried on 2026-11-27, in a clean copy of the project at cb131a3. How I tried
each line and what came back:
`docs/loom/2026-11-25-antigravity-model-config/evidence/acceptance-test-evidence.md`.

我在乾淨的複本上照 README 跑完 `make build`(會下載 yt-dlp、從原始碼編譯 ffmpeg 與 whisper,這一步成功,`ytss` 可以執行),然後真的呼叫了一次 agy 1.5.18 來驗證:設定模型鍵後呼叫成功且回應帶回該模型;把模型鍵設成不存在的名字則 agy 真的拒絕、錯誤訊息可讀、不靜默。底下每行都是實際跑出來的結果,不是看程式碼猜的。

## What you asked for, one line at a time

| # | What you asked for | Verdict | What happened | Re-run |
|---|---|---|---|---|
| 1 | 設定新鍵後,每次 agy 呼叫都實際帶上指定的模型(含檔位);以單元測試驗證參數組裝,並以一次真實呼叫驗證實際生效(回應的模型/用量可辨識)。 | works | 單元測試證實設定後參數是 `--model gemini-4-hydrogen-low`;設定檔解析到出廠串接也驗證通過;一次真實 agy 呼叫約 5 秒成功,回應帶回同一個模型名稱,且這名稱會寫進新摘要的前言欄位。 | — |
| 2 | 未設定新鍵時不送任何模型參數,行為與現狀一致;既有使用者 config 不需改動即可繼續執行。 | works | 未設定時參數只有 `--print-timeout`、完全沒有模型旗標;解析無此鍵的設定檔得到空值,既有設定檔(從不包含此鍵)原樣載入、行為不變。 | — |
| 3 | agy 拒絕無效的模型指定時,錯誤以可讀訊息進入現有 fallback 流程,不靜默失敗(原則 1)。 | works | 用一個不存在的模型名實測:agy 真的拒絕,錯誤訊息清楚寫出無效的模型選擇,ytss 把它當普通錯誤(不會誤判成配額錯誤)交出去,現有 fallback 鏈的既有測試涵蓋這個交接。 | — |
| 4 | config.example.yaml 與 README 說明新鍵與可用值範例。 | partly | 範例設定檔和設計文件都寫了新鍵與 `gemini-4-hydrogen-low` 範例;README 沒有更新,整份 README 完全沒提到這個新鍵(規格把它列在必改文件裡)。 | — |
| 5 | `go test ./...` 全過;「不得送模型旗標」的既有測試改寫為「未設定時不送、設定時送指定值」。 | works | 舊的「不送模型旗標」測試已改寫成同時檢查兩個方向(未設定不送、設定送指定值、選項覆寫),全部通過;乾淨複本上整套測試跑完全數通過(此套件測試在變更被接受前會再執行一次,失敗會擋下接受)。 | — |

## 對你既有的資料做了什麼

什麼都沒動。這個改動只讀取設定檔裡一個新的可選欄位;你現有的設定檔沒有這個鍵也能原樣執行,輸出資料夾與既有摘要檔不會被讀寫或改名。唯一新增的行為:如果你設定了模型鍵,之後新產生的摘要檔案會在前言多記一行 `llm_model`,記錄實際使用的模型——舊檔案不會被回頭改寫。

## I decided for you

- **模型鍵走單一鍵(含檔位),不是 model + 檔位兩鍵** — 這是你先前選定的方案;設計文件把它記為 agent 決定,規格也註明 agy 的模型名本身就內含檔位。日後想要拆成兩鍵會動到設定面與測試。
- **摘要器參數可覆寫設定檔的模型** — 處理管線傳入的模型值優先於設定檔,和 claude-code、gemini-cli 的做法一致。日後若要「設定檔永遠最高優先」要改這條規則。
- **無效模型的錯誤沿用現有錯誤與 fallback 機制,不加新錯誤型別、不建 ytss 端的模型白名單** — 模型清單由 agy 動態提供,ytss 只確保錯誤看得見。這符合意圖的約束,但代表「打錯模型名要等 agy 回錯誤」,不會在 ytss 端先被擋下。
- **主代理沒有駁回任何重要以上的審查發現** — 沒有轉交任何被否決的重要或更嚴重的發現。

## Steps you told me to skip

Nothing — no step was skipped.

## Things I am not sure you want

- README 沒寫到這個新鍵(見第 4 行);如果你希望 README 自己說明設定方式,需要補一小段。
- 無效模型時 agy 的錯誤訊息會把整份可用模型清單印進 stderr,訊息很長但可讀;如果你嫌長,日後可截短。
