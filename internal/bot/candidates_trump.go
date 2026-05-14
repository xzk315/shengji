package bot

import (
	"encoding/json"
	"sort"

	"upgrade-lan/internal/game"
	"upgrade-lan/internal/game/rules"
)

// CallTrumpCandidates 生成本 seat 的定主候选（含 pass）
func CallTrumpCandidates(st game.GameState, seat int) []TrumpCandidate {
	hand := st.Seats[seat].Hand
	teamLevel := st.Teams[st.Seats[seat].Team].LevelRank

	var bigJoker *rules.Card
	var smallJoker *rules.Card
	levelsBySuit := map[rules.Suit][]rules.Card{
		rules.Heart: {}, rules.Diamond: {}, rules.Spade: {}, rules.Club: {},
	}
	for i := range hand {
		c := hand[i]
		switch c.Suit {
		case rules.BigJoker:
			if bigJoker == nil {
				bigJoker = &hand[i]
			}
		case rules.SmallJoker:
			if smallJoker == nil {
				smallJoker = &hand[i]
			}
		default:
			if c.Rank == teamLevel {
				levelsBySuit[c.Suit] = append(levelsBySuit[c.Suit], c)
			}
		}
	}

	used := make(map[int]bool, len(st.UsedForTrumpIDs))
	for _, id := range st.UsedForTrumpIDs {
		used[id] = true
	}

	out := make([]TrumpCandidate, 0, 5)
	if bigJoker != nil && !used[bigJoker.ID] {
		for _, s := range []rules.Suit{rules.Heart, rules.Diamond} {
			lv := levelsBySuit[s]
			if len(lv) == 0 {
				continue
			}
			sort.Slice(lv, func(i, j int) bool { return lv[i].ID > lv[j].ID })
			ids := []int{lv[0].ID}
			if len(lv) >= 2 {
				ids = []int{lv[0].ID, lv[1].ID}
			}
			var cleanIDs []int
			for _, id := range ids {
				if !used[id] {
					cleanIDs = append(cleanIDs, id)
				}
			}
			if len(cleanIDs) == 0 {
				continue
			}
			out = append(out, TrumpCandidate{
				Kind: "call_trump", JokerID: bigJoker.ID, LevelIDs: cleanIDs, Suit: s,
			})
		}
	}
	if smallJoker != nil && !used[smallJoker.ID] {
		for _, s := range []rules.Suit{rules.Spade, rules.Club} {
			lv := levelsBySuit[s]
			if len(lv) == 0 {
				continue
			}
			sort.Slice(lv, func(i, j int) bool { return lv[i].ID > lv[j].ID })
			ids := []int{lv[0].ID}
			if len(lv) >= 2 {
				ids = []int{lv[0].ID, lv[1].ID}
			}
			var cleanIDs []int
			for _, id := range ids {
				if !used[id] {
					cleanIDs = append(cleanIDs, id)
				}
			}
			if len(cleanIDs) == 0 {
				continue
			}
			out = append(out, TrumpCandidate{
				Kind: "call_trump", JokerID: smallJoker.ID, LevelIDs: cleanIDs, Suit: s,
			})
		}
	}
	out = append(out, TrumpCandidate{Kind: "pass"})
	return out
}

// TrumpFightCandidates 生成改主/攻主候选（含 pass）
func TrumpFightCandidates(st game.GameState, seat int) []TrumpCandidate {
	hand := st.Seats[seat].Hand
	level := st.Trump.LevelRank

	var bigJokerIDs []int
	var smallJokerIDs []int
	levelBySuit := map[rules.Suit][]int{
		rules.Heart: {}, rules.Diamond: {}, rules.Spade: {}, rules.Club: {},
	}
	for _, c := range hand {
		if rules.IsBigJoker(c) {
			bigJokerIDs = append(bigJokerIDs, c.ID)
		} else if rules.IsSmallJoker(c) {
			smallJokerIDs = append(smallJokerIDs, c.ID)
		} else if c.Rank == level {
			levelBySuit[c.Suit] = append(levelBySuit[c.Suit], c.ID)
		}
	}

	used := make(map[int]bool, len(st.UsedForTrumpIDs))
	for _, id := range st.UsedForTrumpIDs {
		used[id] = true
	}

	out := make([]TrumpCandidate, 0, 5)
	if !st.Trump.Locked {
		for _, s := range []rules.Suit{rules.Heart, rules.Diamond} {
			if len(bigJokerIDs) > 0 && len(levelBySuit[s]) >= 2 {
				if used[bigJokerIDs[0]] || used[levelBySuit[s][0]] || used[levelBySuit[s][1]] {
					continue
				}
				out = append(out, TrumpCandidate{
					Kind: "change_trump", JokerID: bigJokerIDs[0],
					LevelIDs: []int{levelBySuit[s][0], levelBySuit[s][1]}, Suit: s,
				})
			}
		}
		for _, s := range []rules.Suit{rules.Spade, rules.Club} {
			if len(smallJokerIDs) > 0 && len(levelBySuit[s]) >= 2 {
				if used[smallJokerIDs[0]] || used[levelBySuit[s][0]] || used[levelBySuit[s][1]] {
					continue
				}
				out = append(out, TrumpCandidate{
					Kind: "change_trump", JokerID: smallJokerIDs[0],
					LevelIDs: []int{levelBySuit[s][0], levelBySuit[s][1]}, Suit: s,
				})
			}
		}
	}
	if len(bigJokerIDs) >= 2 && !used[bigJokerIDs[0]] && !used[bigJokerIDs[1]] {
		out = append(out, TrumpCandidate{
			Kind: "attack_trump", JokerIDs: []int{bigJokerIDs[0], bigJokerIDs[1]},
		})
	}
	if len(smallJokerIDs) >= 2 && !used[smallJokerIDs[0]] && !used[smallJokerIDs[1]] {
		out = append(out, TrumpCandidate{
			Kind: "attack_trump", JokerIDs: []int{smallJokerIDs[0], smallJokerIDs[1]},
		})
	}
	out = append(out, TrumpCandidate{Kind: "pass"})
	return out
}

// TrumpCandidateToPayload 将候选转为 JSON 事件
func TrumpCandidateToPayload(c TrumpCandidate) (game.ClientEventType, json.RawMessage, bool) {
	switch c.Kind {
	case "call_trump":
		p := game.CallTrumpPayload{JokerID: c.JokerID, LevelIDs: c.LevelIDs}
		b, _ := json.Marshal(p)
		return game.EvCallTrump, b, true
	case "change_trump":
		p := game.ChangeTrumpPayload{JokerID: c.JokerID, LevelIDs: c.LevelIDs}
		b, _ := json.Marshal(p)
		return game.EvChangeTrump, b, true
	case "attack_trump":
		p := game.AttackTrumpPayload{JokerIDs: c.JokerIDs}
		b, _ := json.Marshal(p)
		return game.EvAttackTrump, b, true
	case "pass":
		return game.EvCallPass, json.RawMessage(`{}`), true
	default:
		return "", nil, false
	}
}
