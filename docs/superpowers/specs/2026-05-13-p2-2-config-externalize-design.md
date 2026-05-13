# P2-2: 配置外置

## 问题

以下运行时配置项硬编码在代码中，修改需要改源码重新编译：

| # | 位置 | 当前值 | 用途 |
|---|---|---|---|
| 1 | `cmd/server/main.go:24` | `:8080` | HTTP 监听地址 |
| 2 | `internal/ws/conn.go:117` | `60s` | WS 读超时 |
| 3 | `internal/ws/conn.go:150` | `20s` | WS 心跳间隔 |
| 4 | `internal/ws/conn.go:156` | `10s` | WS 写超时 |
| 5 | `internal/room/room.go:327` | `300ms` | Bot 出牌延迟 |
| 6 | `frontend/ConnectionPanel.vue:7` | `ws://localhost:8080/ws` | 默认 WS 地址 |

## 方案

### 后端：JSON 配置文件

**新建** `config.json`（项目根目录）：

```json
{
  "server": {
    "addr": ":8080"
  },
  "websocket": {
    "readDeadline": "60s",
    "writeDeadline": "10s",
    "pingInterval": "20s"
  },
  "bot": {
    "actionDelay": "300ms"
  }
}
```

**新建** `internal/config/config.go`：
- `Config` / `ServerConfig` / `WebSocketConfig` / `BotConfig` struct
- `Load(path string) (*Config, error)` — 优先用 `CONFIG_PATH` 环境变量覆盖 path
- 序列化字段使用 `time.Duration`，JSON 中为字符串（如 `"60s"`）

**修改点：**

| 文件 | 改动 |
|---|---|
| `cmd/server/main.go` | 加载 `config.json`，取 `Server.Addr` 传入 `http.ListenAndServe` |
| `internal/ws/conn.go` | 连接创建时接受 `WebSocketConfig`，替代硬编码的超时/心跳 |
| `internal/ws/hub.go` | `ServeWS` 透传 `WebSocketConfig` |
| `internal/room/room.go` | Room 接受 `BotConfig`，用 `ActionDelay` 替代 `300ms` |

### 前端：Vite 环境变量

**新建** `frontend/.env`：
```
VITE_WS_URL=ws://localhost:8080/ws
```

**修改** `ConnectionPanel.vue:7`：默认值改用 `import.meta.env.VITE_WS_URL`

### 不改的

- 游戏规则常量（`DoubleDeckSize=108`、卡牌等级枚举等）— 逻辑常量
- `cmd/train` — 已有 CLI flag
- `cmd/selfplay`、`cmd/eval` — 开发/训练工具，保持硬编码

## 文件变更

- **新增**: `config.json`
- **新增**: `internal/config/config.go`
- **新增**: `frontend/.env`
- **修改**: `cmd/server/main.go`
- **修改**: `internal/ws/conn.go`
- **修改**: `internal/ws/hub.go`
- **修改**: `internal/room/room.go`
- **修改**: `frontend/src/components/ConnectionPanel.vue`
