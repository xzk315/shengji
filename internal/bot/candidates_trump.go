package bot

import (
	"encoding/json"

	"upgrade-lan/internal/game"
	"upgrade-lan/internal/game/rules"
)

// CallTrumpCandidates 生成本 seat 的定主候选（含 pass）
func CallTrumpCandidates(st game.GameState, seat int) []TrumpCandidate {
	hand := st.Seats[seat].Hand
	teamLevel := st.Teams[st.Seats[seat].Team].LevelRank

	used := make(map[int]bool, len(st.UsedForTrumpIDs))
	for _, id := range st.UsedForTrumpIDs {
		used[id] = true
	}

	out := make([]TrumpCandidate, 0, 5)
	for _, c := range hand {
		if c.Rank == teamLevel && !used[c.ID] {
			out = append(out, TrumpCandidate{
				Kind: "call_trump", CardID: c.ID, Suit: c.Suit,
			})
		}
	}
	out = append(out, TrumpCandidate{Kind: "pass"})
	return out
}

// TrumpFightCandidates 生成反主/自保候选（含 pass）
func TrumpFightCandidates(st game.GameState, seat int) []TrumpCandidate {
	hand := st.Seats[seat].Hand

	used := make(map[int]bool, len(st.UsedForTrumpIDs))
	for _, id := range st.UsedForTrumpIDs {
		used[id] = true
	}

	out := make([]TrumpCandidate, 0, 5)

	// 自保候选（仅庄家）
	if seat == st.Trump.DealerSeat && !st.Trump.SelfProtected {
		teamLevel := st.Teams[st.Seats[seat].Team].LevelRank
		for _, c := range hand {
			if c.Rank == teamLevel && c.Suit == st.Trump.Suit && !used[c.ID] {
				out = append(out, TrumpCandidate{
					Kind: "self_protect", CardID: c.ID, Suit: c.Suit,
				})
			}
		}
	}

	// 反主候选（非队友）
	dealer := st.Trump.DealerSeat
	if seat != dealer && st.Seats[seat].Team != st.Seats[dealer].Team {
		// 一对大王
		var bigIDs, smallIDs []int
		levelBySuit := make(map[rules.Suit][]int)
		level := st.Teams[st.Seats[seat].Team].LevelRank
		for _, c := range hand {
			if used[c.ID] {
				continue
			}
			if rules.IsBigJoker(c) {
				bigIDs = append(bigIDs, c.ID)
			}
			if rules.IsSmallJoker(c) {
				smallIDs = append(smallIDs, c.ID)
			}
			if c.Rank == level {
				levelBySuit[c.Suit] = append(levelBySuit[c.Suit], c.ID)
			}
		}
		if len(bigIDs) >= 2 {
			out = append(out, TrumpCandidate{Kind: "fight_trump", JokerIDs: []int{bigIDs[0], bigIDs[1]}, Score: 300})
		}
		if len(smallIDs) >= 2 {
			out = append(out, TrumpCandidate{Kind: "fight_trump", JokerIDs: []int{smallIDs[0], smallIDs[1]}, Score: 200})
		}
		for suit, ids := range levelBySuit {
			if len(ids) >= 2 {
				out = append(out, TrumpCandidate{
					Kind: "fight_trump", LevelIDs: []int{ids[0], ids[1]}, Suit: suit, Score: 100,
				})
			}
		}
	}

	out = append(out, TrumpCandidate{Kind: "pass"})
	return out
}

// TrumpCandidateToPayload 将候选转为 JSON 事件
func TrumpCandidateToPayload(c TrumpCandidate) (game.ClientEventType, json.RawMessage, bool) {
	switch c.Kind {
	case "call_trump":
		p := game.CallTrumpPayload{CardID: c.CardID}
		b, _ := json.Marshal(p)
		return game.EvCallTrump, b, true
	case "fight_trump":
		ids := c.JokerIDs
		if len(ids) == 0 {
			ids = c.LevelIDs
		}
		p := game.FightTrumpPayload{CardIDs: ids}
		b, _ := json.Marshal(p)
		return game.EvFightTrump, b, true
	case "self_protect":
		p := game.SelfProtectPayload{CardID: c.CardID}
		b, _ := json.Marshal(p)
		return game.EvSelfProtect, b, true
	case "pass":
		return game.EvFightPass, json.RawMessage(`{}`), true
	default:
		return "", nil, false
	}
}
