# Pin the model used by the antigravity-cli provider

originator: kouko
kind: product
needs-design: yes — 在使用者輸入的 config 加入新設定鍵；docs/loom/specs/ytss-design.md 的 Config File 章節未涵蓋 antigravity-cli 區塊，且 docs/loom/specs/2026-05-31-antigravity-cli-backend.md 明文決定不加 Model 欄位（基於 agy 1.0.3 無 per-call flag 的舊事實），本變更推翻該決定
evidence: [docs/loom/specs/2026-05-31-antigravity-cli-backend.md, docs/loom/specs/ytss-design.md, summarizer/antigravity.go, summarizer/antigravity_test.go, config/config.go, docs/loom/KICKOFF-DEFAULTS.md]
status: confirmed 2026-11-25
intent_confirmed_sha: 37652e2

## Problem

ytss 的 LLM 摘要目前以 claude-code 為主力（付費），antigravity-cli 掛在鏈上第三位。Antigravity CLI 的免費配額已恢復（週配額剩 96%），且 2026-11-25 實測其輕量模型用低推理檔位對真實 37K 字逐字稿可在約 25 秒產出結構完整、高品質的繁中摘要——速度與品質都足以勝任主力。但 ytss 目前無法指定 agy 用哪個模型：它用哪個模型取決於上一次在 agy 互動介面裡手動選了什麼，這個選擇跨工作階段殘留、無法重現。無人值守的批次執行因此可能默默換模型跑（違反「無人值守不能等互動輸入」的原則，且輸出品質不可控）。受影響的是在本機長時間無人值守跑 ytss 的使用者。

## Proposed outcome

設定檔可以釘住 Antigravity CLI 每次摘要呼叫使用的模型（含推理檔位），每次呼叫都明確帶上，模型選擇可重現、不依賴上次互動選擇。未設定時行為與現狀完全一致。之後使用者可自行把 agy 升為 provider 鏈主力。

## Acceptance

1. 設定新鍵後，每次 agy 呼叫都實際帶上指定的模型（含檔位）；以單元測試驗證參數組裝，並以一次真實呼叫驗證實際生效（回應的模型/用量可辨識）。
2. 未設定新鍵時不送任何模型參數，行為與現狀一致；既有使用者 config 不需改動即可繼續執行。
3. agy 拒絕無效的模型指定時，錯誤以可讀訊息進入現有 fallback 流程，不靜默失敗（原則 1）。
4. config.example.yaml 與 README 說明新鍵與可用值範例。
5. `go test ./...` 全過；「不得送模型旗標」的既有測試改寫為「未設定時不送、設定時送指定值」。

## Constraints

- 未設定新鍵時必須與現狀完全一致（向後相容）。
- 此新設定參數為使用者明確同意（2026-11-25 選定方案 A：讓 ytss 可指定 agy 模型＋檔位）；除此之外不新增其他設定參數。
- 不改變其他 provider 的行為、輸出格式、輸出資料夾命名；不刪除或修改 ytss-output/ 任何現有資料。
- 不在 ytss 端硬編碼模型清單做驗證：模型清單由 agy 動態提供，有效性交給 agy 判定，錯誤必須可見。
- 現有測試全部通過。

## Value case

- 受益者：kouko——在本機無人值守批次跑 ytss、讀產出摘要而非看片。
- 為何是現在：agy 免費配額剛恢復；claude-code 付費且為了當主力被重度使用；agy 輕量模型實測快且品質足夠當主力。
- 現有替代：在 agy 互動介面手動 /model 後指望設定殘留（不可重現、無人值守會漂移）；或續用付費 claude-code。
- 取代掉的工作：手動維持 agy 互動式模型選擇。
- GO：能力缺口直接擋住想把免費、實測合格的 agy 升為主力的計畫；本變更消除唯一障礙（不可重現的模型選擇）。

## Out of scope

- 不改動使用者 vault config 的 provider 順序（能力交付後由使用者自行調整；本變更不交付配置）。
- 不在 TUI 內做模型選擇 UI。
- 不為其他 CLI provider（gemini-cli、claude-code、qwen-code）新增或調整模型參數語意。
- 不做模型清單快取或 ytss 端的模型白名單驗證。

## Open questions

- none
