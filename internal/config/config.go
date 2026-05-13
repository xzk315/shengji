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
