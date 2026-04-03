# 🤖 FSM Chatbot

A Go chatbot driven by a **Finite State Machine (FSM)**. The bot reacts to platform events — logins, messages, broadcasts, posts — and transitions between states accordingly.

---

## 🏗️ Architecture

```
.in file → Runner → EventHandler → Platform → Bot (FSM) → output lines
```

| Layer | Package | Responsibility |
|---|---|---|
| Test driver | `paser`, `test` | Parse `.in`/`.out` files and drive the full pipeline |
| Platform simulation | `platform` | Manage chatroom, broadcast, and forum state |
| Bot logic | `bot`, `bot_state*`, `bot_guard` | FSM wiring, per-state behaviour, transition guards |
| FSM engine | `fsm` | Hierarchical state machine core |

---

## 🎨 Design Patterns

### State Pattern
`BotState` defines event handlers (`OnMessage`, `OnLogin`, …) as an interface. Each leaf state implements only the behaviour it needs. `BaseState` provides default implementations (**Template Method**).

```
BotState (interface)
  └── BaseState (default impl)
        ├── defaultConversationState
        ├── interactingState
        ├── waitingState
        ├── recordingState
        ├── questioningState
        └── thanksForJoiningState
```

### Facade
- `fsm.Facade` — wraps `StateMachine` and exposes a clean API: `TransitionTo`, `DispatchType`, `IsIn`, `Current`
- `bot_state_setup.Setup` — wraps `fsm.Facade` and adds group-aware state lookup and bot-level entry points

### Composite (Hierarchical States)
`StateNode` holds a `parent` pointer, forming a state tree. On every transition, an **LCA algorithm** determines which nodes to exit and which to enter, enabling inherited behaviour.

```
Normal root ── default-conversation
            └─ interacting
Record root ── waiting
            └─ recording
KnowledgeKing root ── questioning
                   └─ thanks-for-joining
```

### Command (EventHandler Registry)
`event_handler.Registry` maps `reflect.Type` to a handler, dispatching each event struct to the right handler without a switch statement.

### Strategy (Guards)
Transition guards are `func() bool` values supplied by the `bot_guard` package as named structs (`OnlineAtLeastTen`, `BroadcastActive`, …). Each guard is independently testable and freely composable.

---

## 🛠️ Build & Test

All commands run inside Docker via `make`:

| Command | Purpose |
|---|---|
| `make all` | staticcheck + format + test + build |
| `make build` | Compile binary |
| `make test` | Run tests in `./test/...` |
| `make staticcheck` | Static analysis |
| `make format` | `gofmt` |
| `make tidy` | `go mod tidy` |
| `make shell` | Interactive container shell |

---

## 🧪 Testing

Tests use `.in` / `.out` file pairs under `test/testcases/`:

- **`integration-tests/`** — end-to-end scenarios (e.g. a full knowledge-king game, broadcast recording)
- **`unit-tests/`** — focused single-behaviour cases (e.g. multiple speakers, broadcast interruption)

`fsm_test.go` scans all `.in` files, runs each through the bot, and diffs the output against the expected `.out` file.
