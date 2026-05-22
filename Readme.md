# 🤖 FSM 聊天機器人

一個由**有限狀態機（FSM）**驅動的 Go 聊天機器人。機器人對平台事件（登入、訊息、廣播、貼文）做出反應，並依據事件在各狀態之間轉換。

---

## 🏗️ 架構

```
.in 檔案 → Runner → EventHandler → Platform → Bot (FSM) → 輸出結果
```

| 層級 | 套件 | 職責 |
|---|---|---|
| 測試驅動 | `paser`, `test` | 解析 `.in`/`.out` 檔案並驅動整個執行管線 |
| 平台模擬 | `platform` | 管理聊天室、廣播與論壇狀態 |
| 機器人邏輯 | `bot`, `bot_state*`, `bot_guard` | FSM 接線、各狀態行為、轉換守衛 |
| FSM 引擎 | `fsm` | 階層式狀態機核心 |

---

## 🎨 設計模式

### 狀態模式（State Pattern）
`BotState` 將事件處理器（`OnMessage`、`OnLogin`…）定義為介面，每個葉節點狀態只實作自身需要的行為。`BaseState` 提供預設實作（**模板方法**）。

```
BotState（介面）
  └── BaseState（預設實作）
        ├── defaultConversationState
        ├── interactingState
        ├── waitingState
        ├── recordingState
        ├── questioningState
        └── thanksForJoiningState
```

### 外觀模式（Facade）
- `fsm.Facade` — 封裝 `StateMachine`，對外提供簡潔 API：`TransitionTo`、`DispatchType`、`IsIn`、`Current`
- `bot_state_setup.Setup` — 封裝 `fsm.Facade`，加入群組感知的狀態查詢與機器人層級進入點

### 組合模式（Composite，階層式狀態）
`StateNode` 持有 `parent` 指標，形成一棵狀態樹。每次轉換時，**LCA 演算法**決定哪些節點要退出、哪些要進入，從而實現行為繼承。

```
Normal root ── default-conversation
            └─ interacting
Record root ── waiting
            └─ recording
KnowledgeKing root ── questioning
                   └─ thanks-for-joining
```

### 命令模式（Command，EventHandler Registry）
`event_handler.Registry` 將 `reflect.Type` 對應到處理器，無需 switch 陳述式即可將每個事件結構分派到對應的處理器。

### 策略模式（Strategy，Guards）
轉換守衛為 `func() bool` 值，由 `bot_guard` 套件以具名結構體（`OnlineAtLeastTen`、`BroadcastActive`…）提供。每個守衛可獨立測試，且可自由組合。

---

## 🛠️ 建置與測試

所有指令透過 `make` 在 Docker 容器內執行：

| 指令 | 用途 |
|---|---|
| `make all` | staticcheck + 格式化 + 測試 + 建置 |
| `make build` | 編譯執行檔 |
| `make test` | 執行 `./test/...` 中的測試 |
| `make staticcheck` | 靜態分析 |
| `make format` | `gofmt` |
| `make tidy` | `go mod tidy` |
| `make shell` | 互動式容器 shell |

---

## 🧪 測試

測試使用 `test/testcases/` 下的 `.in` / `.out` 檔案對：

- **`integration-tests/`** — 端對端情境（例如：完整的知識王遊戲、廣播錄製）
- **`unit-tests/`** — 單一行為的聚焦測試（例如：多位發言者、廣播中斷）

`fsm_test.go` 掃描所有 `.in` 檔案，將每個檔案傳入機器人執行，並將輸出與預期的 `.out` 檔案進行比對。
