# Replay Log 实现计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 为每局游戏记录 JSON Lines 事件日志 + 实现命令行回放工具

**Architecture:** Room 写入 jsonl → `cmd/replay` 读取重放。复用 `game.Reduce` 保证回放一致性

**Tech Stack:** Go 1.24, 标准库（encoding/json, bufio, flag, fmt）

---

### Task 1: Room 端日志记录

**Files:**
- Modify: `internal/room/room.go`

- [ ] **Step 1: 在 Room 结构体新增字段和初始化**

Read `room.go`，找到 `type Room struct` 和 `func NewRoom`。

Room struct 新增字段（在 `reqIdCache` 之后）：
```go
replayWriter *bufio.Writer
replayFile   *os.File
```

NewRoom 中初始化（在 `return &Room{...}` 之前）：
```go
if err := os.MkdirAll("data/replay", 0o755); err == nil {
    date := time.Now().Format("20060102")
    replayPath := filepath.Join("data", "replay", id+"-"+date+".jsonl")
    if f, err := os.OpenFile(replayPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
        replayFile = f
        replayWriter = bufio.NewWriterSize(f, 1<<16)
    }
}
```

需要新增 import：`"bufio"`, `"os"`, `"path/filepath"`, `"time"`。

- [ ] **Step 2: 新增 writeReplayLog 方法**

在 `room.go` 末尾新增：
```go
func (r *Room) writeReplayLog(uid string, typ string, payload json.RawMessage, notice string) {
    if r.replayWriter == nil {
        return
    }
    entry := map[string]interface{}{
        "roomId":  r.id,
        "ts":      time.Now().UnixMilli(),
        "version": r.state.Version,
        "uid":     uid,
        "type":    typ,
        "phase":   string(r.state.Phase),
    }
    if len(payload) > 0 {
        entry["payload"] = json.RawMessage(payload)
    }
    if notice != "" {
        entry["notice"] = notice
    }
    b, _ := json.Marshal(entry)
    r.replayWriter.Write(append(b, '\n'))
}
```

- [ ] **Step 3: 在 handleEvent 中调用 writeReplayLog**

找到 `handleEvent` 函数中的 `if res.Changed` 分支。在 `r.state = res.State` 之后，`if r.solo` 之前插入：

```go
r.writeReplayLog(c.UID(), typ, raw, res.Notice)
```

- [ ] **Step 4: 新增 Close 方法**

```go
func (r *Room) Close() {
    if r.replayWriter != nil {
        r.replayWriter.Flush()
    }
    if r.replayFile != nil {
        r.replayFile.Close()
    }
}
```

- [ ] **Step 5: 编译验证**

```bash
go build ./...
```

- [ ] **Step 6: 提交**

```bash
git add internal/room/room.go
git commit -m "feat: Room 端 replay log — JSON Lines 事件记录"
```

---

### Task 2: 回放工具

**Files:**
- Create: `cmd/replay/main.go`

- [ ] **Step 1: 创建回放命令**

```go
package main

import (
    "bufio"
    "encoding/json"
    "flag"
    "fmt"
    "os"
    "strings"
    "upgrade-lan/internal/bot"
    "upgrade-lan/internal/game"
    "upgrade-lan/internal/room"
)

type entry struct {
    RoomID  string          `json:"roomId"`
    Ts      int64           `json:"ts"`
    Version int64           `json:"version"`
    UID     string          `json:"uid"`
    Type    string          `json:"type"`
    Payload json.RawMessage `json:"payload"`
    Notice  string          `json:"notice,omitempty"`
    Phase   string          `json:"phase"`
}

func main() {
    stepMode := flag.Bool("step", false, "逐步模式")
    flag.Parse()

    if flag.NArg() < 1 {
        fmt.Fprintln(os.Stderr, "用法: go run ./cmd/replay <replay_file.jsonl> [--step]")
        os.Exit(2)
    }

    f, err := os.Open(flag.Arg(0))
    if err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(2)
    }
    defer f.Close()

    st := bot.NewSimState("replay")
    uids := []string{}
    scanner := bufio.NewScanner(f)
    scanner.Buffer(make([]byte, 0, 1<<20), 1<<20)
    lineNo := 0

    for scanner.Scan() {
        lineNo++
        line := strings.TrimSpace(scanner.Text())
        if line == "" {
            continue
        }
        var e entry
        if err := json.Unmarshal([]byte(line), &e); err != nil {
            fmt.Printf("⚠️ 第%d行解析失败: %v\n", lineNo, err)
            if *stepMode || askContinue(lineNo) {
                continue
            }
            break
        }

        evType, payload, err := room.ParseClientEvent(e.Type, e.Payload)
        if err != nil {
            fmt.Printf("⚠️ 第%d行: %s\n", lineNo, err.Error())
            continue
        }

        res, err := game.Reduce(st, e.UID, evType, payload)
        if err != nil {
            fmt.Printf("❌ 第%d行 REDUCE失败: %s\n", lineNo, err.Error())
            *stepMode = true // 出错自动切逐步
        }
        if res.Changed {
            st = res.State
        }

        if *stepMode || res.Notice != "" || res.Changed {
            printStep(lineNo, st, e, res.Notice)
        }

        if *stepMode {
            fmt.Print("[回车继续, q退出] ")
            var input string
            fmt.Scanln(&input)
            if strings.ToLower(input) == "q" {
                fmt.Println("退出回放")
                break
            }
        }
    }

    if err := scanner.Err(); err != nil {
        fmt.Fprintf(os.Stderr, "读取错误: %v\n", err)
        os.Exit(1)
    }

    fmt.Println("\n===== 回放结束 =====")
    fmt.Printf("阶段: %s | 得分: %d/80 | 轮次: %d\n", st.Phase, st.Points, st.RoundIndex)
}

func printStep(n int, st game.GameState, e entry, notice string) {
    fmt.Printf("\n[Step %d] v%d | %s: %s → %s", n, st.Version, e.UID, e.Type, st.Phase)
    if notice != "" {
        fmt.Printf(" | %s", notice)
    }
    fmt.Println()
    if st.Phase == game.PhasePlayTrick {
        t := st.Trick
        fmt.Printf("  墩#%d | 先手: seat%d | 轮: seat%d", st.TrickIndex, t.LeaderSeat, t.TurnSeat)
        if t.WinnerSeat >= 0 {
            fmt.Printf(" | 赢: seat%d", t.WinnerSeat)
        }
        fmt.Printf(" | 得分: %d\n", st.Points)
    }
}

func askContinue(n int) bool {
    fmt.Printf("第%d行出错，继续? [y/n]: ", n)
    var input string
    fmt.Scanln(&input)
    return strings.ToLower(input) == "y"
}
```

- [ ] **Step 2: 编译验证**

```bash
go build ./cmd/replay/...
```

- [ ] **Step 3: 提交**

```bash
git add cmd/replay/main.go
git commit -m "feat: replay 回放工具 — 逐步模式 + 自动错误定位"
```

---

### Task 3: 集成测试

**Files:**
- Create: `internal/room/room_test.go`（新增，可选）

- [ ] **Step 1: 手动验证端到端**

启动服务端，打一局游戏，确认 `data/replay/` 下有文件生成：
```bash
ls data/replay/
```
应看到 `{roomId}-{date}.jsonl` 文件。

- [ ] **Step 2: 回放验证**

```bash
go run ./cmd/replay data/replay/<filename>.jsonl --step
```
逐步推进，验证每步状态正确。

- [ ] **Step 3: 提交（如有修改）**
```bash
git add -A && git commit -m "test: replay log 端到端验证"
```

---

## 执行顺序

```
Task 1 (Room 记录) → Task 2 (回放工具) → Task 3 (集成测试)
```
