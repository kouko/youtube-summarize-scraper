# Whisper VAD + thread tuning

originator: kouko
kind: engineering
needs-design: no — 工程內容僅限 whisper.cpp 內部參數調整（VAD 旗標與 thread 數），不觸及使用者可見 surface；無需 DESIGN.md
status: confirmed 2026-12-03
intent_confirmed_sha: dd72c43

## Problem

whisper.cpp 轉錄 YouTube 影片時，遇到片頭/片尾音樂、靜音片段或長時間無語音段落會白跑甚至幻覺；近 7 天 95 支需要 STT 的影片，音訊下載＋轉錄中位耗時 215 秒（p90 458 秒）。whisper.cpp 1.9.6 已支援 Silero VAD（`--vad`，需外掛 ggml-silero 模型），但目前呼叫未啟用；thread 數也停留在預設 4，未善用 M4 的 10 核。

## Proposed outcome

轉錄呼叫可透過設定啟用 Silero VAD（過濾非語音區段，減少白跑與幻覺）並調整 thread 數以發揮 M4 效能；未設定時行為與現況完全一致。預期對含音樂/靜音的影片縮短無意義轉錄時間並減少幻覺。

## Acceptance

1. 啟用 VAD 後，每次 whisper-cli 呼叫實際帶上 `--vad` 與 VAD 模型路徑；未啟用（預設）時命令組裝與現況逐字一致（向後相容）。
2. thread 數可透過設定調整（預設維持現況：不傳旗標），設定後實際帶入 `-t N`。
3. VAD 模型可透過既有 model download 機制取得（新增模型來源條目），路徑解析與現有模型一致。
4. 對至少 3 支不同的測試音檔（含中文語音），啟用 VAD 的完整轉錄皆完成、產出 SRT 且文字非空。
5. `go test ./...` 全過。

## Constraints

- 不得改變 yt-dlp 下載行為。
- 不得刪除既有 ytss-output 資料。
- 不得變更其他 provider（如 agy）行為。
- 未設定新設定鍵時，轉錄行為與現況完全一致（向後相容）。
- `go test ./...` 必須通過。

## Out of scope

- 更換 STT 引擎（Qwen3-ASR、SenseVoice 等為後續研究）。
- 修改 pipeline 核心下載/轉錄流程以外的部分。
- 解決 yt-dlp 音訊下載失敗問題（59/95 的失敗主因，非本變更範圍）。
- 變更轉錄輸出格式（SRT 與文字格式維持現況）。

## Open questions

- none
