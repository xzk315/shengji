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
	stepMode := flag.Bool("step", false, "逐步模式：每步按回车推进")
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
			if *stepMode {
				fmt.Print("[回车继续] ")
				fmt.Scanln()
			}
			continue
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
