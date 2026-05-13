# P2-2 配置外置 实现计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 将 WS 超时/心跳、Bot 延迟、HTTP 监听地址等运行时配置项从硬编码提取到 JSON 配置文件

**Architecture:** 新建 `internal/config/config.go` 定义 Config struct + Load 函数；各包（ws、room）定义自己的 Config struct，不依赖 config 包；`cmd/server/main.go` 加载 JSON 并转换分发；前端用 Vite 环境变量

**Tech Stack:** Go 1.24 (`encoding/json`), Vue 3 + Vite (`import.meta.env`)

---

### Task 1: 创建 config 包 + config.json

**Files:**
- Create: `internal/config/config.go`
- Create: `config.json`

- [ ] **Step 1: 写入 config.go**

```go
package config

import (
	"encoding/json"
	"os"
	"time"
)

// Config 顶级配置
type Config struct {
	Server    ServerConfig    `json:"server"`
	WebSocket WebSocketConfig `json:"websocket"`
	Bot       BotConfig       `json:"bot"`
}

// ServerConfig HTTP 服务器配置
type ServerConfig struct {
	Addr string `json:"addr"`
}

// WebSocketConfig WS 连接超时/心跳配置
type WebSocketConfig struct {
	ReadDeadline  Duration `json:"readDeadline"`
	WriteDeadline Duration `json:"writeDeadline"`
	PingInterval  Duration `json:"pingInterval"`
}

// BotConfig Bot 行为配置
type BotConfig struct {
	ActionDelay Duration `json:"actionDelay"`
}

// Duration 实现 json.Unmarshaler，支持 "60s" "300ms" 等字符串
type Duration time.Duration

func (d *Duration) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	v, err := time.ParseDuration(s)
	if err != nil {
		return err
	}
	*d = Duration(v)
	return nil
}

func (d Duration) Duration() time.Duration {
	return time.Duration(d)
}

// Load 加载配置文件。优先使用 CONFIG_PATH 环境变量。
func Load(defaultPath string) (*Config, error) {
	p := os.Getenv("CONFIG_PATH")
	if p == "" {
		p = defaultPath
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
```

- [ ] **Step 2: 写入 config.json（项目根目录）**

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

- [ ] **Step 3: 验证 config 包编译通过**

Run: `cd /d/shengji/WebApp_PokerGame_Shengji && go build ./internal/config/...`
Expected: 无错误

- [ ] **Step 4: 提交**

```bash
git add internal/config/config.go config.json
git commit -m "feat: add config package and config.json with server/ws/bot settings"
```

---

### Task 2: ws 包接受 WebSocket 配置

**Files:**
- Modify: `internal/ws/conn.go`
- Modify: `internal/ws/hub.go`

- [ ] **Step 1: 在 conn.go 中定义 WebSocketConfig，修改 Conn 和 ServeWS**

在 `conn.go` 的 import 之后、`var upgrader` 之前添加：

```go
// WebSocketConfig WS 连接配置
type WebSocketConfig struct {
	ReadDeadline  time.Duration
	WriteDeadline time.Duration
	PingInterval  time.Duration
}
```

修改 `Conn` struct，添加 `wsCfg WebSocketConfig` 字段：

```go
type Conn struct {
	ws   *websocket.Conn
	send chan []byte
	done chan struct{}

	closeOnce sync.Once

	uid    string
	roomID string

	wsCfg WebSocketConfig
}
```

修改 `ServeWS` 签名，接受 `cfg WebSocketConfig`：

```go
func ServeWS(hub *Hub, router Router, cfg WebSocketConfig, w http.ResponseWriter, r *http.Request) {
	// ... existing upgrade code ...

	c := &Conn{
		ws:     wsConn,
		send:   make(chan []byte, 64),
		done:   make(chan struct{}),
		uid:    uid,
		roomID: roomID,
		wsCfg:  cfg,
	}

	// ... rest unchanged ...
}
```

- [ ] **Step 2: 替换 readLoop 中的硬编码超时**

```go
func (c *Conn) readLoop(router Router) {
	_ = c.ws.SetReadDeadline(time.Now().Add(c.wsCfg.ReadDeadline))
	c.ws.SetPongHandler(func(string) error {
		_ = c.ws.SetReadDeadline(time.Now().Add(c.wsCfg.ReadDeadline))
		return nil
	})
	// ... rest unchanged ...
}
```

- [ ] **Step 3: 替换 writeLoop 中的硬编码超时/心跳**

```go
func (c *Conn) writeLoop() {
	ticker := time.NewTicker(c.wsCfg.PingInterval)
	defer ticker.Stop()

	for {
		select {
		case msg := <-c.send:
			_ = c.ws.SetWriteDeadline(time.Now().Add(c.wsCfg.WriteDeadline))
			// ... write message ...
		case <-ticker.C:
			_ = c.ws.SetWriteDeadline(time.Now().Add(c.wsCfg.WriteDeadline))
			// ... write ping ...
		case <-c.done:
			return
		}
	}
}
```

- [ ] **Step 4: 验证 ws 包编译通过**

Run: `cd /d/shengji/WebApp_PokerGame_Shengji && go build ./internal/ws/...`
Expected: 无错误

- [ ] **Step 5: 提交**

```bash
git add internal/ws/conn.go internal/ws/hub.go
git commit -m "refactor: ws accepts WebSocketConfig for timeouts and ping interval"
```

---

### Task 3: room 包接受 Bot 配置

**Files:**
- Modify: `internal/room/room.go`
- Modify: `internal/room/manager.go`

- [ ] **Step 1: 在 room.go 定义 BotConfig，修改 NewRoom**

在 `room.go` import 之后、`type incoming` 之前添加：

```go
// BotConfig Bot 行为配置
type BotConfig struct {
	ActionDelay time.Duration
}
```

修改 `Room` struct，添加 `botCfg BotConfig` 字段：

```go
type Room struct {
	// ... existing fields ...
	botCfg BotConfig
}
```

修改 `NewRoom` 签名：

```go
func NewRoom(id string, botCfg BotConfig) *Room {
	// ... existing init code ...

	return &Room{
		// ... existing fields ...
		botCfg: botCfg,
	}
}
```

- [ ] **Step 2: 替换 room.go 中 Bot 延迟的硬编码**

找到 `time.Sleep(300 * time.Millisecond)`，替换为：

```go
time.Sleep(r.botCfg.ActionDelay)
```

- [ ] **Step 3: 修改 manager.go 的 Manager 和 getOrCreate**

在 `Manager` struct 添加 `botCfg BotConfig`：

```go
type Manager struct {
	mu      sync.Mutex
	rooms   map[string]*Room
	botCfg  BotConfig
}
```

修改 `NewManager` 签名：

```go
func NewManager(botCfg BotConfig) *Manager {
	return &Manager{
		rooms:  make(map[string]*Room),
		botCfg: botCfg,
	}
}
```

修改 `getOrCreate` 中 `NewRoom` 调用：

```go
r := NewRoom(roomID, m.botCfg)
```

- [ ] **Step 4: 验证 room 包编译通过**

Run: `cd /d/shengji/WebApp_PokerGame_Shengji && go build ./internal/room/...`
Expected: 无错误

- [ ] **Step 5: 提交**

```bash
git add internal/room/room.go internal/room/manager.go
git commit -m "refactor: room accepts BotConfig for bot action delay"
```

---

### Task 4: server/main.go 集成配置

**Files:**
- Modify: `cmd/server/main.go`

- [ ] **Step 1: 修改 main.go 加载配置并分发**

完整替换 `cmd/server/main.go` 为：

```go
package main

import (
	"log"
	"net/http"

	"upgrade-lan/internal/config"
	"upgrade-lan/internal/room"
	"upgrade-lan/internal/ws"
)

func main() {
	cfg, err := config.Load("config.json")
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	hub := ws.NewHub()
	go hub.Run()

	rm := room.NewManager(room.BotConfig{
		ActionDelay: cfg.Bot.ActionDelay.Duration(),
	})

	wsCfg := ws.WebSocketConfig{
		ReadDeadline:  cfg.WebSocket.ReadDeadline.Duration(),
		WriteDeadline: cfg.WebSocket.WriteDeadline.Duration(),
		PingInterval:  cfg.WebSocket.PingInterval.Duration(),
	}

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		ws.ServeWS(hub, rm, wsCfg, w, r)
	})

	http.Handle("/", http.FileServer(http.Dir("./web")))

	log.Println("server listening on", cfg.Server.Addr)
	log.Fatal(http.ListenAndServe(cfg.Server.Addr, nil))
}
```

- [ ] **Step 2: 验证全量编译 + 测试**

Run: `cd /d/shengji/WebApp_PokerGame_Shengji && go build ./... && go test ./...`
Expected: 编译无错误，测试 PASS

- [ ] **Step 3: 提交**

```bash
git add cmd/server/main.go
git commit -m "refactor: server loads config.json and wires config to ws and room"
```

---

### Task 5: 前端 .env + ConnectionPanel 默认 WS 地址

**Files:**
- Create: `frontend/.env`
- Modify: `frontend/src/components/ConnectionPanel.vue`

- [ ] **Step 1: 创建 frontend/.env**

```
VITE_WS_URL=ws://localhost:8080/ws
```

- [ ] **Step 2: 修改 ConnectionPanel.vue 默认值**

将第 7 行：

```ts
const wsBase = ref('ws://localhost:8080/ws')
```

改为：

```ts
const wsBase = ref(import.meta.env.VITE_WS_URL || 'ws://localhost:8080/ws')
```

- [ ] **Step 3: 验证前端编译**

Run: `cd /d/shengji/WebApp_PokerGame_Shengji/frontend && npx vite build`
Expected: 成功构建

- [ ] **Step 4: 提交**

```bash
git add frontend/.env frontend/src/components/ConnectionPanel.vue
git commit -m "feat: frontend WS URL from VITE_WS_URL env var with fallback"
```
