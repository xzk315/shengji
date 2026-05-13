# P2-1: 重复代码提取（cmd/ 公共函数去重）

## 问题

`cmd/selfplay/main.go` 和 `cmd/eval/main.go` 中有 6 个完全相同的函数，总计约 200 行重复代码：

- `newState()` — 初始化仿真用 GameState
- `mustReduce()` — reducer 包装，失败时 panic
- `currentActor()` — 根据 phase 确定当前操作座位
- `parseForSelfplay()` — 将 Bot 决策类型/JSON 解析为事件+payload
- `winningTeam()` — 根据得分判断获胜方
- `encodeObs()` — 将状态编码为神经网络特征向量

## 方案

**新建** `internal/bot/simenv.go`，集中存放仿真环境公共函数。`cmd/selfplay` 和 `cmd/eval` 改为调用该包。

### 导出函数

| 函数 | 签名 |
|---|---|
| `NewSimState` | `func NewSimState(roomID string) game.GameState` |
| `MustReduce` | `func MustReduce(st game.GameState, uid string, typ game.ClientEventType, payload any) game.GameState` |
| `CurrentActor` | `func CurrentActor(st game.GameState) int` |
| `ParseAction` | `func ParseAction(typ string, raw json.RawMessage) (game.ClientEventType, any, error)` |
| `WinningTeam` | `func WinningTeam(st game.GameState) int` |
| `EncodeObs` | `func EncodeObs(st game.GameState, seat int) []float32` |

### 原则

- 搬迁过程不改函数逻辑，一字不动
- 不趁机优化签名或重构内部实现（YAGNI）
- `cmd/train/main.go` 不涉及，无改动

## 文件变更

- **新增**: `internal/bot/simenv.go`
- **修改**: `cmd/selfplay/main.go` — 删除 6 个私有函数，改为 `bot.XXX` 调用
- **修改**: `cmd/eval/main.go` — 删除 6 个私有函数，改为 `bot.XXX` 调用
