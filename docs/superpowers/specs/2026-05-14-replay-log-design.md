# Replay Log 设计 Spec

## 概述

为每局游戏记录完整的事件序列日志，支持离线回放复盘。格式与训练数据兼容，联通 debug → replay → 改进训练的闭环。

## 记录格式

JSON Lines，每行一个事件：

```json
{
  "roomId": "room1",
  "ts": 1715678900123,
  "version": 42,
  "uid": "alice",
  "type": "game.play_cards",
  "payload": {"cardIds": [1,2,3]},
  "notice": "玩家0出牌：♥3",
  "phase": "play_trick"
}
```

| 字段 | 类型 | 说明 |
|------|------|------|
| roomId | string | 房间 ID |
| ts | int64 | Unix 毫秒时间戳 |
| version | int64 | GameState 版本号 |
| uid | string | 操作者 UID |
| type | string | 事件类型字符串 |
| payload | object | 事件 payload（可选） |
| notice | string | ReduceResult.Notice（有才写） |
| phase | string | 事件执行后的当前阶段 |

## 存储

- 路径：`data/replay/{roomId}-{YYYYMMDD}.jsonl`
- 每个房间每天一个文件
- 文件以追加模式写入

## 记录机制

- 在 `Room.handleEvent` 中，`res.Changed` 分支后调用 `writeReplayLog`
- `Room` 新增 `replayWriter *bufio.Writer` 字段
- `NewRoom` 中初始化，Room 销毁时 Flush + Close

## 回放工具

`cmd/replay/main.go`：

```
用法: go run ./cmd/replay <replay_file.jsonl> [--step]
  --step   逐步模式，按回车推进每一步
  默认      一次性重放到结束，输出最终状态
```

- 复用 `game.Reduce` 重放事件序列
- 逐步模式出错时自动进入，方便排查
- 输出当前阶段、手牌数、得分等关键信息
