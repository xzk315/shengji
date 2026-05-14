# AI 训练系统（BC+PPO 两阶段）实现计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 实现覆盖全决策阶段（定主/扣底/改主攻主/出牌）的 BC+PPO 强化学习训练系统

**Architecture:** Go 侧负责特征编码、候选生成、自对弈；Python 侧负责模型训练和推理。BC 阶段用 Bot 数据预训练，PPO 阶段自对弈进化

**Tech Stack:** Go 1.24, Python/PyTorch, ONNX Runtime, FastAPI, GAE+PPO

---

## 文件清单

| 文件 | 操作 | 职责 |
|------|------|------|
| `internal/bot/encoder.go` | **新建** | 统一特征编码器（~200 维），覆盖全阶段 |
| `internal/bot/candidates_trump.go` | **新建** | 定主/改主/攻主候选生成 |
| `internal/bot/candidates_bottom.go` | **新建** | 扣底候选生成（Top-K 方案） |
| `internal/bot/trajectory.go` | **新建** | 轨迹记录 + GAE 优势计算 |
| `internal/bot/utils.go` | **新建** | softmax/sample 等共享工具，从 policy_playtrick.go 抽出 |
| `internal/bot/cand_features.go` | **修改** | 扩展候选特征，支持非出牌阶段 |
| `internal/bot/simenv.go` | **修改** | EncodeObs 改为调用新编码器 |
| `internal/bot/play_candidates.go` | **修改** | 结构调整 |
| `internal/bot/play_types.go` | **修改** | 新增候选类型定义 |
| `internal/bot/policy_playtrick.go` | **修改** | 移除重复工具函数（迁到 utils.go） |
| `cmd/selfplay/main.go` | **修改** | 记录全阶段数据 |
| `cmd/ppo/main.go` | **新建** | PPO 自对弈 + 训练编排 |
| `cmd/eval/main.go` | **修改** | 全阶段模型评估 |
| `train/pytorch_train.py` | **修改** | 多阶段 BC 训练（多策略头 + 共享编码器） |
| `train/infer_server.py` | **新建** | HTTP ONNX 推理服务 |
| `train/ppo_train.py` | **新建** | PPO 训练器（GAE + clip） |

---

### Task 1: 统一特征编码器

**Files:**
- Create: `internal/bot/encoder.go`

- [ ] **Step 1: 创建 encoder.go，实现完整特征编码**

```go
package bot

import (
    "upgrade-lan/internal/game"
    "upgrade-lan/internal/game/rules"
)

const ObsDim = 201

var (
    allRanks = []rules.Rank{rules.R2, rules.R3, rules.R4, rules.R5, rules.R6, rules.R7, rules.R8, rules.R9, rules.R10, rules.RJ, rules.RQ, rules.RK, rules.RA}
    allSuits = []rules.Suit{rules.Heart, rules.Spade, rules.Diamond, rules.Club}
    allSC    = []rules.SuitClass{rules.SCTrump, rules.SCH, rules.SCS, rules.SCC, rules.SCD}
    rankIdx  map[rules.Rank]int
    scIdx    map[rules.SuitClass]int
)

func init() {
    rankIdx = make(map[rules.Rank]int, len(allRanks))
    for i, r := range allRanks {
        rankIdx[r] = i
    }
    scIdx = make(map[rules.SuitClass]int, len(allSC))
    for i, sc := range allSC {
        scIdx[sc] = i
    }
}

// EncodeState 将 GameState 从 seat 视角编码为固定维度特征向量
func EncodeState(st game.GameState, seat int) []float32 {
    if seat < 0 || seat > 3 {
        return make([]float32, ObsDim)
    }

    out := make([]float32, 0, ObsDim)
    // 手牌分布: 5×13 = 65
    out = append(out, encodeHandDist(st.Seats[seat].Hand)...)
    // 玩家视角: 4
    out = append(out, oneHot(seat, 4)...)
    // 队伍: 2
    out = append(out, oneHot(st.Seats[seat].Team, 2)...)
    // 阶段: 8
    out = append(out, oneHot(phaseIndex(st.Phase), 8)...)
    // 级牌等级: 13
    out = append(out, oneHot(levelRankIndex(st.Trump.LevelRank), 13)...)
    // 主花色: 5
    out = append(out, encodeTrumpSuit(st.Trump)...)
    // 各座状态: 4×3 = 12
    for i := 0; i < 4; i++ {
        s := st.Seats[i]
        if s.UID != "" {
            out = append(out, 1, 0, 0) // has_player, online, ready
            if s.Online {
                out[len(out)-3] = 0
                out[len(out)-2] = 1
            }
            if s.Ready {
                out[len(out)-3] = 0
                out[len(out)-1] = 1
            }
        } else {
            out = append(out, 0, 0, 0)
        }
    }
    // 已出牌记录: 5×13 = 65
    out = append(out, encodePlayedRecord(st)...)
    // 当前墩信息: 10
    out = append(out, encodeTrickInfo(st, seat)...)
    // 底牌/抠底: 5
    out = append(out, encodeBottomInfo(st)...)
    // 得分: 2
    out = append(out, float32(st.Points)/80.0, float32(st.Points)/160.0)

    return out
}

func encodeHandDist(hand []rules.Card) []float32 {
    v := make([]float32, 5*13)
    for _, c := range hand {
        si, ok := scIdx[c.SuitClass]
        if !ok {
            continue
        }
        ri, ok := rankIdx[c.Rank]
        if !ok {
            continue
        }
        v[si*13+ri] += 1
    }
    return v
}

func encodeTrumpSuit(t game.TrumpState) []float32 {
    v := make([]float32, 5)
    if !t.HasTrumpSuit {
        v[4] = 1
        return v
    }
    switch t.Suit {
    case rules.Heart:
        v[0] = 1
    case rules.Spade:
        v[1] = 1
    case rules.Diamond:
        v[2] = 1
    case rules.Club:
        v[3] = 1
    default:
        v[4] = 1
    }
    return v
}

func encodePlayedRecord(st game.GameState) []float32 {
    v := make([]float32, 5*13)
    for _, id := range st.PlayedIDs {
        // 从各座位手牌和底牌中反向查找卡牌信息
        for i := 0; i < 4; i++ {
            for _, c := range st.Seats[i].Hand {
                if c.ID == id {
                    si, ok := scIdx[c.SuitClass]
                    if !ok {
                        continue
                    }
                    ri, ok := rankIdx[c.Rank]
                    if !ok {
                        continue
                    }
                    v[si*13+ri] += 1
                }
            }
        }
    }
    return v
}

func encodeTrickInfo(st game.GameState, seat int) []float32 {
    v := make([]float32, 0, 10)
    if st.Phase != game.PhasePlayTrick {
        return append(v, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)
    }
    t := st.Trick
    // 是否为先手
    if t.LeaderSeat == seat {
        v = append(v, 1)
    } else {
        v = append(v, 0)
    }
    // 先手牌域
    leadSC := make([]float32, 5)
    leadType := make([]float32, 3)
    leadLen := float32(0)
    if t.LeaderSeat >= 0 && t.LeaderSeat < 4 {
        lm := t.Plays[t.LeaderSeat]
        if lm != nil && len(lm.Blocks) > 0 && len(lm.Blocks[0]) > 0 {
            b := lm.Blocks[0][0]
            if idx, ok := scIdx[b.SuitClass]; ok && idx >= 0 && idx < 5 {
                leadSC[idx] = 1
            }
            switch b.Type {
            case rules.BlockSingle:
                leadType[0] = 1
            case rules.BlockPair:
                leadType[1] = 1
            case rules.BlockTractor:
                leadType[2] = 1
                leadLen = float32(b.TractorLen)
            }
        }
    }
    v = append(v, leadSC...)
    v = append(v, leadType...)
    v = append(v, leadLen/6.0)
    return v
}

func encodeBottomInfo(st game.GameState) []float32 {
    v := make([]float32, 0, 5)
    v = append(v, float32(st.BottomPoints)/40.0)
    v = append(v, float32(st.BottomMul)/4.0)
    v = append(v, float32(st.BottomAward)/160.0)
    if st.BottomRevealed {
        v = append(v, 1)
    } else {
        v = append(v, 0)
    }
    if st.Phase == game.PhaseBottom {
        v = append(v, float32(st.BottomCount)/8.0)
    } else {
        v = append(v, 0)
    }
    return v
}

func phaseIndex(p game.Phase) int {
    switch p {
    case game.PhaseLobby:
        return 0
    case game.PhaseDealing:
        return 1
    case game.PhaseCallTrump:
        return 2
    case game.PhaseBottom:
        return 3
    case game.PhaseTrumpFight:
        return 4
    case game.PhasePlayTrick:
        return 5
    case game.PhaseRoundSettle:
        return 6
    case game.PhaseGameOver:
        return 7
    default:
        return 0
    }
}

func levelRankIndex(r rules.Rank) int {
    for i, rr := range []rules.Rank{rules.R2, rules.R3, rules.R4, rules.R5, rules.R6, rules.R7, rules.R8, rules.R9, rules.R10, rules.RJ, rules.RQ, rules.RK, rules.RA} {
        if r == rr {
            return i
        }
    }
    return 0
}

func oneHot(idx, dim int) []float32 {
    v := make([]float32, dim)
    if idx >= 0 && idx < dim {
        v[idx] = 1
    }
    return v
}
```

- [ ] **Step 2: 编译验证**

```bash
go build ./...
```

- [ ] **Step 3: 提交**

```bash
git add internal/bot/encoder.go
git commit -m "feat: 统一特征编码器 EncodeState (~201维，覆盖全阶段)"
```

---

### Task 2: 抽出共享工具函数

**Files:**
- Create: `internal/bot/utils.go`
- Modify: `internal/bot/policy_playtrick.go` — 移除 softmaxMasked/sampleFromPi/rescaleLogitsForPolicy

- [ ] **Step 1: 创建 utils.go，迁移共享工具**

```go
package bot

import (
    "math"
    "math/rand"
)

// SoftmaxMasked 计算 mask 后的 softmax 概率，返回 float32 数组
func SoftmaxMasked(logits []float64, mask int, getMask func(int) bool) []float32 {
    maxv := -math.MaxFloat64
    for i := 0; i < len(logits); i++ {
        if !getMask(i) {
            continue
        }
        if logits[i] > maxv {
            maxv = logits[i]
        }
    }
    out := make([]float32, len(logits))
    if maxv == -math.MaxFloat64 {
        return out
    }
    sum := 0.0
    tmp := make([]float64, len(logits))
    for i := 0; i < len(logits); i++ {
        if !getMask(i) {
            continue
        }
        v := math.Exp(logits[i] - maxv)
        tmp[i] = v
        sum += v
    }
    if sum <= 0 {
        return out
    }
    inv := 1.0 / sum
    for i := 0; i < len(logits); i++ {
        if !getMask(i) {
            continue
        }
        out[i] = float32(tmp[i] * inv)
    }
    return out
}

// SampleFromPi 从概率分布中采样，返回索引
func SampleFromPi(pi []float32, mask int, getMask func(int) bool, rng *rand.Rand) int {
    if rng == nil {
        rng = rand.New(rand.NewSource(1))
    }
    r := rng.Float64()
    acc := 0.0
    last := -1
    for i := 0; i < len(pi); i++ {
        if !getMask(i) {
            continue
        }
        last = i
        acc += float64(pi[i])
        if r <= acc {
            return i
        }
    }
    return last
}

// LogSoftmax 返回 log-softmax
func LogSoftmax(logits []float64, mask int, getMask func(int) bool) []float64 {
    maxv := -math.MaxFloat64
    for i := 0; i < len(logits); i++ {
        if !getMask(i) {
            continue
        }
        if logits[i] > maxv {
            maxv = logits[i]
        }
    }
    out := make([]float64, len(logits))
    if maxv == -math.MaxFloat64 {
        return out
    }
    sum := 0.0
    for i := 0; i < len(logits); i++ {
        if !getMask(i) {
            out[i] = -1e9
            continue
        }
        v := math.Exp(logits[i] - maxv)
        out[i] = logits[i] - maxv
        sum += v
    }
    logSum := math.Log(sum)
    for i := 0; i < len(logits); i++ {
        if !getMask(i) {
            continue
        }
        out[i] -= logSum
    }
    return out
}
```

- [ ] **Step 2: 修改 policy_playtrick.go，删除已迁移的函数**

删除 `softmaxMasked`、`sampleFromPi`、`rescaleLogitsForPolicy` 函数定义，将内部调用改为使用 utils.go 中的对应函数。

在 policy_playtrick.go 的 softmax 调用处替换：
```go
// 旧: pi := softmaxMasked(logits, out.Mask)
// 新:
pi := SoftmaxMasked(logits, 128, func(i int) bool { return out.Mask[i] != 0 })
```

在 sample 调用处替换：
```go
// 旧: pick := sampleFromPi(out.Pi, out.Mask, d.rnd)
// 新:
pick := SampleFromPi(out.Pi[:], 128, func(i int) bool { return out.Mask[i] != 0 }, d.rnd)
```

- [ ] **Step 3: 编译验证**

```bash
go build ./...
```

- [ ] **Step 4: 提交**

```bash
git add internal/bot/utils.go internal/bot/policy_playtrick.go
git commit -m "refactor: 抽出 softmax/sample/log-softmax 共享工具到 utils.go"
```

---

### Task 3: 扩展候选特征 + 候选生成

**Files:**
- Create: `internal/bot/candidates_trump.go`
- Create: `internal/bot/candidates_bottom.go`
- Modify: `internal/bot/cand_features.go`
- Modify: `internal/bot/play_types.go`
- Modify: `internal/bot/simenv.go` — EncodeObs 改为调用新 EncodeState

- [ ] **Step 1: 扩展 play_types.go，新增候选类型**

```go
// 在 play_types.go 中增加:

// TrumpCandidate 定主/改主/攻主候选
type TrumpCandidate struct {
    Kind     string        `json:"kind"` // "call_trump", "change_trump", "attack_trump", "pass"
    JokerID  int           `json:"jokerId,omitempty"`
    LevelIDs []int         `json:"levelIds,omitempty"`
    JokerIDs []int         `json:"jokerIds,omitempty"`
    Suit     rules.Suit    `json:"suit,omitempty"`
    Score    float64       `json:"score"`
}

// BottomCandidate 扣底候选
type BottomCandidate struct {
    DiscardIDs []int   `json:"discardIds"`
    Features   []float32 `json:"-"`
    Score      float64 `json:"score"`
}
```

- [ ] **Step 2: 创建 candidates_trump.go — 定主/改主/攻主候选生成**

```go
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
            if bigJoker == nil { bigJoker = &hand[i] }
        case rules.SmallJoker:
            if smallJoker == nil { smallJoker = &hand[i] }
        default:
            if c.Rank == teamLevel {
                levelsBySuit[c.Suit] = append(levelsBySuit[c.Suit], c)
            }
        }
    }

    out := make([]TrumpCandidate, 0, 5)
    if bigJoker != nil {
        for _, s := range []rules.Suit{rules.Heart, rules.Diamond} {
            lv := levelsBySuit[s]
            if len(lv) == 0 { continue }
            sort.Slice(lv, func(i, j int) bool { return lv[i].ID > lv[j].ID })
            ids := []int{lv[0].ID}
            if len(lv) >= 2 { ids = []int{lv[0].ID, lv[1].ID} }
            out = append(out, TrumpCandidate{
                Kind: "call_trump", JokerID: bigJoker.ID, LevelIDs: ids, Suit: s,
            })
        }
    }
    if smallJoker != nil {
        for _, s := range []rules.Suit{rules.Spade, rules.Club} {
            lv := levelsBySuit[s]
            if len(lv) == 0 { continue }
            sort.Slice(lv, func(i, j int) bool { return lv[i].ID > lv[j].ID })
            ids := []int{lv[0].ID}
            if len(lv) >= 2 { ids = []int{lv[0].ID, lv[1].ID} }
            out = append(out, TrumpCandidate{
                Kind: "call_trump", JokerID: smallJoker.ID, LevelIDs: ids, Suit: s,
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

    out := make([]TrumpCandidate, 0, 5)
    if !st.Trump.Locked {
        for _, s := range []rules.Suit{rules.Heart, rules.Diamond} {
            if len(bigJokerIDs) > 0 && len(levelBySuit[s]) >= 2 {
                out = append(out, TrumpCandidate{
                    Kind: "change_trump", JokerID: bigJokerIDs[0],
                    LevelIDs: []int{levelBySuit[s][0], levelBySuit[s][1]}, Suit: s,
                })
            }
        }
        for _, s := range []rules.Suit{rules.Spade, rules.Club} {
            if len(smallJokerIDs) > 0 && len(levelBySuit[s]) >= 2 {
                out = append(out, TrumpCandidate{
                    Kind: "change_trump", JokerID: smallJokerIDs[0],
                    LevelIDs: []int{levelBySuit[s][0], levelBySuit[s][1]}, Suit: s,
                })
            }
        }
    }
    if len(bigJokerIDs) >= 2 {
        out = append(out, TrumpCandidate{
            Kind: "attack_trump", JokerIDs: []int{bigJokerIDs[0], bigJokerIDs[1]},
        })
    }
    if len(smallJokerIDs) >= 2 {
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
```

- [ ] **Step 3: 创建 candidates_bottom.go — 扣底候选生成**

```go
package bot

import (
    "sort"
    "upgrade-lan/internal/game"
    "upgrade-lan/internal/game/rules"
)

const MaxBottomCandidates = 64

// BottomCandidates 生成 Top-K 扣底候选方案
func BottomCandidates(st game.GameState, seat int) []BottomCandidate {
    hand := st.Seats[seat].Hand
    if len(hand) != 33 {
        return nil
    }
    trump := st.Trump.Trump

    type scored struct {
        id    int
        score int
    }
    ss := make([]scored, len(hand))
    for i, c := range hand {
        ss[i] = scored{id: c.ID, score: keepScore(c, trump)}
    }
    sort.SliceStable(ss, func(i, j int) bool { return ss[i].score < ss[j].score })

    // 方案 1: 最低分 8 张（贪心）
    cands := make([]BottomCandidate, 0, MaxBottomCandidates)
    cands = append(cands, bottomFromScored(ss[:8]))

    // 方案 2-32: 随机替换 1-2 张（增加多样性）
    for k := 0; k < 32 && k+1 < len(ss); k++ {
        base := make([]int, 8)
        copy(base, idsFromScored(ss[:8]))
        // 用第 k+1 张替换第 k%8 张
        base[k%8] = ss[8+k].id
        sort.Ints(base)
        cands = append(cands, BottomCandidate{DiscardIDs: base})
    }

    // 去重
    dedup := map[string]bool{}
    uniq := make([]BottomCandidate, 0, len(cands))
    for _, c := range cands {
        key := idsKey(c.DiscardIDs)
        if dedup[key] { continue }
        dedup[key] = true
        // 计算特征
        c.Score = float64(evalBottom(hand, c.DiscardIDs, trump))
        c.Features = bottomFeatures(hand, c.DiscardIDs, trump)
        uniq = append(uniq, c)
    }
    sort.SliceStable(uniq, func(i, j int) bool { return uniq[i].Score < uniq[j].Score })
    if len(uniq) > MaxBottomCandidates {
        uniq = uniq[:MaxBottomCandidates]
    }
    return uniq
}

func bottomFromScored(ss []scored) BottomCandidate {
    ids := idsFromScored(ss)
    sort.Ints(ids)
    return BottomCandidate{DiscardIDs: ids}
}

func idsFromScored(ss []scored) []int {
    ids := make([]int, len(ss))
    for i, s := range ss { ids[i] = s.id }
    return ids
}

func evalBottom(hand []rules.Card, discard []int, trump rules.Trump) int {
    dm := make(map[int]bool, len(discard))
    for _, id := range discard { dm[id] = true }
    score := 0
    for _, c := range hand {
        if dm[c.ID] { continue }
        score += keepScore(c, trump)
    }
    return score
}

// BottomFeatDim 扣底候选特征维度
const BottomFeatDim = 10

func bottomFeatures(hand []rules.Card, discard []int, trump rules.Trump) []float32 {
    dm := make(map[int]bool, len(discard))
    for _, id := range discard { dm[id] = true }
    f := make([]float32, BottomFeatDim)
    var keepCards []rules.Card
    var discardCards []rules.Card
    for _, c := range hand {
        if dm[c.ID] {
            discardCards = append(discardCards, c)
        } else {
            keepCards = append(keepCards, c)
        }
    }

    // [0-1] 保留的主牌数 / 8
    // [2-3] 保留的分牌数 / 8
    // [4-7] 保留各花色的张数 / 8
    // [8-9] 扣底牌中分牌点数 / 40
    nTrump := 0
    nPoint := 0
    suitCounts := make(map[rules.SuitClass]int)
    for _, c := range keepCards {
        if c.SuitClass == rules.SCTrump { nTrump++ }
        if c.Rank == rules.R5 || c.Rank == rules.R10 || c.Rank == rules.RK { nPoint++ }
        suitCounts[c.SuitClass]++
    }
    f[0] = float32(nTrump) / 8.0
    f[1] = float32(nPoint) / 8.0
    suits := []rules.SuitClass{rules.SCTrump, rules.SCH, rules.SCS, rules.SCC, rules.SCD}
    for i, sc := range suits {
        f[2+i] = float32(suitCounts[sc]) / 8.0
    }

    dp := 0
    for _, c := range discardCards {
        switch c.Rank {
        case rules.R5: dp += 5
        case rules.R10, rules.RK: dp += 10
        }
    }
    f[7] = float32(dp) / 40.0
    f[8] = float32(len(discardCards)) / 8.0
    f[9] = 1.0 // bias
    return f
}
```

- [ ] **Step 4: 扩展 cand_features.go — 通用候选特征**

在 `cand_features.go` 中新增通用函数 `BuildCandidateFeaturesAny`：

```go
// BuildCandidateFeaturesAny 通用的候选特征构造（适配出牌/定主/扣底等各阶段）
func BuildCandidateFeaturesAny(st game.GameState, seat int, cardIDs []int, phase game.Phase) []float32 {
    switch phase {
    case game.PhasePlayTrick:
        return BuildCandidateFeatures(st, seat, cardIDs)
    case game.PhaseCallTrump, game.PhaseTrumpFight:
        // 定主/改主候选：直接返回空特征（特征在 EncodeState 中已足够）
        return make([]float32, CandidateFeatDim)
    case game.PhaseBottom:
        return make([]float32, BottomFeatDim)
    default:
        return make([]float32, CandidateFeatDim)
    }
}
```

- [ ] **Step 5: 修改 simenv.go — EncodeObs 改为调用新 EncodeState**

```go
// EncodeObs 重定向到新编码器
func EncodeObs(st game.GameState, seat int) []float32 {
    return EncodeState(st, seat)
}
```

- [ ] **Step 6: 编译验证**

```bash
go build ./...
```

- [ ] **Step 7: 提交**

```bash
git add internal/bot/candidates_trump.go internal/bot/candidates_bottom.go \
        internal/bot/play_types.go internal/bot/cand_features.go internal/bot/simenv.go
git commit -m "feat: 扩展候选生成和特征 — 定主/改主/攻主/扣底候选 + 通用特征函数"
```

---

### Task 4: 轨迹记录 + GAE

**Files:**
- Create: `internal/bot/trajectory.go`

- [ ] **Step 1: 创建 trajectory.go**

```go
package bot

import (
    "encoding/json"
    "math"
)

// StepRecord 单步经验记录
type StepRecord struct {
    GameID   int64    `json:"gameId"`
    Step     int      `json:"step"`
    Seat     int      `json:"seat"`
    Phase    string   `json:"phase"`

    Obs      []float32      `json:"obs"`
    Mask     []float32      `json:"mask"`
    CandFeat [][]float32    `json:"cand_feat"`
    Pi       []float32      `json:"pi"`
    LogProb  float64        `json:"logp"`
    Value    float64        `json:"value"`
    Action   int            `json:"a"`

    Reward   float64        `json:"reward"`
    Ret      float64        `json:"ret"`
    Adv      float64        `json:"adv"`
}

// StepRecords 单局轨迹
type StepRecords struct {
    GameID int64
    Steps  []StepRecord
}

// NewStepRecords 创建轨迹
func NewStepRecords(gameID int64) *StepRecords {
    return &StepRecords{GameID: gameID}
}

// Add 添加一步经验（不含 value/ret/adv，后续 GAE 补充）
func (r *StepRecords) Add(step int, seat int, phase game.GamePhase, obs []float32, mask []float32,
    candFeat [][]float32, pi []float32, logProb float64, action int) {
    r.Steps = append(r.Steps, StepRecord{
        GameID:   r.GameID,
        Step:     step,
        Seat:     seat,
        Phase:    string(phase),
        Obs:      obs,
        Mask:     mask,
        CandFeat: candFeat,
        Pi:       pi,
        LogProb:  logProb,
        Action:   action,
    })
}

// SetValues 设置每步的 value 预测
func (r *StepRecords) SetValues(values []float64) {
    for i := range r.Steps {
        if i < len(values) {
            r.Steps[i].Value = values[i]
        }
    }
}

// SetRewards 设置每步的即时奖励（最后一帧为小局/整局奖励）
func (r *StepRecords) SetRewards(rewards []float64) {
    for i := range r.Steps {
        if i < len(rewards) {
            r.Steps[i].Reward = rewards[i]
        }
    }
}

// ComputeGAE 计算 GAE 优势和回报
// gamma=0.99, lambda=0.95
func (r *StepRecords) ComputeGAE(gamma, lambda float64) {
    n := len(r.Steps)
    if n == 0 { return }

    adv := make([]float64, n)
    lastGAE := 0.0
    for t := n - 1; t >= 0; t-- {
        nextV := 0.0
        if t+1 < n {
            nextV = r.Steps[t+1].Value
        }
        delta := r.Steps[t].Reward + gamma*nextV - r.Steps[t].Value
        lastGAE = delta + gamma*lambda*lastGAE
        adv[t] = lastGAE
        r.Steps[t].Adv = adv[t]
        r.Steps[t].Ret = adv[t] + r.Steps[t].Value
    }
}

// ToJSON 序列化所有步骤
func (r *StepRecords) ToJSON() [][]byte {
    out := make([][]byte, 0, len(r.Steps))
    for _, s := range r.Steps {
        b, _ := json.Marshal(s)
        out = append(out, b)
    }
    return out
}

func softmaxLogProb(logits []float64, mask int, getMask func(int) bool, action int) float64 {
    logps := LogSoftmax(logits, mask, getMask)
    if action < 0 || action >= len(logps) || !getMask(action) {
        return -1e9
    }
    return logps[action]
}

// GetLogProb 获取动作的 log probability
func GetLogProb(logitsOrPi interface{}, action int, mask int, getMask func(int) bool) float64 {
    switch v := logitsOrPi.(type) {
    case []float64:
        return softmaxLogProb(v, mask, getMask, action)
    case []float32:
        if action < 0 || action >= len(v) || !getMask(action) {
            return -1e9
        }
        p := v[action]
        if p <= 0 {
            return -1e9
        }
        return math.Log(float64(p))
    }
    return -1e9
}
```

- [ ] **Step 2: 编译验证**

```bash
go build ./...
```

- [ ] **Step 3: 提交**

```bash
git add internal/bot/trajectory.go
git commit -m "feat: 轨迹记录 + GAE 优势计算"
```

---

### Task 5: 修改 selfplay — 全阶段数据记录

**Files:**
- Modify: `cmd/selfplay/main.go`

- [ ] **Step 1: 重写 selfplay，记录所有阶段的决策数据**

在 `cmd/selfplay/main.go` 中，将原来的只记录 play_trick 扩展到记录 call_trump、bottom、trump_fight、play_trick 全阶段：

核心改动：在 switch 中为每个阶段生成候选、编码特征、记录轨迹。

```go
// 在 main 循环中，switch 增加各阶段数据记录:
switch st.Phase {
case game.PhaseCallTrump:
    seat := bot.CurrentActor(st)
    cands := bot.CallTrumpCandidates(st, seat)
    obs := bot.EncodeState(st, seat)
    mask := make([]float32, len(cands))
    for i := range mask { mask[i] = 1 }
    pi := make([]float32, len(cands))
    // Bot 选择当作 pi=1 target
    typ, _, ok := d.Decide(st, seat)
    pick := 0
    if ok && typ == string(game.EvCallPass) {
        pick = len(cands) - 1 // pass 是最后一个
    }
    pi[pick] = 1
    recs = append(recs, record{
        GameID: gameID, Step: step, Seat: seat,
        Phase: string(st.Phase), Obs: obs, Mask: mask,
        Pi: pi, A: pick, Z: -1,
    })
    step++
    // 执行动作...

	case game.PhaseBottom:
	    seat := bot.CurrentActor(st)
	    cands := bot.BottomCandidates(st, seat)
	    obs := bot.EncodeState(st, seat)
	    mask := make([]float32, len(cands))
	    for i := range mask { mask[i] = 1 }
	    pi := make([]float32, len(cands))
	    _, raw, ok := d.Decide(st, seat)
	    pick := 0
	    if ok {
	        var p game.PutBottomPayload
	        json.Unmarshal(raw, &p)
	        for i, c := range cands {
	            if idsEqual(c.DiscardIDs, p.DiscardIDs) { pick = i; break }
	        }
	    }
	    pi[pick] = 1
	    recs = append(recs, record{
	        GameID: gameID, Step: step, Seat: seat,
	        Phase: string(st.Phase), Obs: obs, Mask: mask, Pi: pi, A: pick, Z: -1,
	    })
	    step++
	    st = bot.MustReduce(st, uids[seat], game.EvPutBottom,
	        game.PutBottomPayload{DiscardIDs: cands[pick].DiscardIDs})

	case game.PhaseTrumpFight:
	    seat := bot.CurrentActor(st)
	    cands := bot.TrumpFightCandidates(st, seat)
	    obs := bot.EncodeState(st, seat)
	    mask := make([]float32, len(cands))
	    for i := range mask { mask[i] = 1 }
	    pi := make([]float32, len(cands))
	    typ, _, ok := d.Decide(st, seat)
	    pick := len(cands) - 1
	    if ok {
	        for i, c := range cands {
	            if (typ == string(game.EvChangeTrump) && c.Kind == "change_trump") ||
	               (typ == string(game.EvAttackTrump) && c.Kind == "attack_trump") {
	                pick = i; break
	            }
	        }
	    }
	    pi[pick] = 1
	    recs = append(recs, record{
	        GameID: gameID, Step: step, Seat: seat,
	        Phase: string(st.Phase), Obs: obs, Mask: mask, Pi: pi, A: pick, Z: -1,
	    })
	    step++
	    ev, payload, _ := bot.TrumpCandidateToPayload(cands[pick])
	    st = bot.MustReduce(st, uids[seat], ev, payload)

	case game.PhasePlayTrick:
	    // 已有逻辑，保持不变（略）
    ...
}
```

- [ ] **Step 2: 编译验证**

```bash
go build ./cmd/selfplay/...
```

- [ ] **Step 3: 提交**

```bash
git add cmd/selfplay/main.go
git commit -m "feat: selfplay 记录全阶段决策数据"
```

---

### Task 6: 多阶段 BC 训练

**Files:**
- Modify: `train/pytorch_train.py`

- [ ] **Step 1: 修改 pytorch_train.py，支持多输出头**

```python
# 在 Net 类中增加多阶段头:
class MultiHeadNet(nn.Module):
    def __init__(self, obs_dim: int, hidden: int, cand_dim: int = 24, bottom_dim: int = 10):
        super().__init__()
        # 共享编码器
        self.obs1 = nn.Linear(obs_dim, hidden)
        self.obs2 = nn.Linear(hidden, hidden)
        # 出牌头
        self.play_c = nn.Linear(cand_dim, hidden)
        self.play_c2 = nn.Linear(hidden, hidden)
        self.play_bias = nn.Parameter(torch.zeros(1))
        # 扣底头
        self.bt_c = nn.Linear(bottom_dim, hidden)
        self.bt_c2 = nn.Linear(hidden, hidden)
        self.bt_bias = nn.Parameter(torch.zeros(1))
        # 定主/改主攻主头（小候选数，直接 concat 到 h 后 linear）
        self.trump_head = nn.Linear(hidden, hidden)
        self.trump_out = nn.Linear(hidden, 1)
        # 价值头
        self.v = nn.Linear(hidden, 1)

    def forward(self, obs, phase_batch):
        h = F.relu(self.obs1(obs))
        h = F.relu(self.obs2(h))
        v = self.v(h).squeeze(-1)
        # 各阶段头由 phase 决定输出
        return h, v
```

完整实现在训练脚本中处理多阶段数据（infer_records 接受 `phase` 过滤参数）。

- [ ] **Step 2: 测试 BC 训练能跑通**

```bash
cd train && python pytorch_train.py --train_data data/bc_train_1000.jsonl --epochs 1 --batch 64 --device cpu
```

- [ ] **Step 3: 提交**

```bash
git add train/pytorch_train.py
git commit -m "feat: 多阶段 BC 训练 — 多策略头 + 共享编码器"
```

---

### Task 7: HTTP 推理服务

**Files:**
- Create: `train/infer_server.py`

- [ ] **Step 1: 创建 infer_server.py**

```python
"""
HTTP ONNX 推理服务
用法: python infer_server.py --model models/policy_value.onnx --port 9000
接口:
  POST /predict  {"obs": [...], "mask": [...], "cand_feat": [[...], ...], "phase": "play_trick"}
  返回: {"logits": [...], "value_logit": 0.5}
"""
import argparse
import json
import numpy as np
from fastapi import FastAPI
from pydantic import BaseModel
import onnxruntime as ort
import uvicorn

class PredictReq(BaseModel):
    obs: list[float]
    mask: list[float]
    cand_feat: list[list[float]]
    phase: str = "play_trick"

app = FastAPI()
session = None

@app.post("/predict")
async def predict(req: PredictReq):
    obs = np.array([req.obs], dtype=np.float32)
    mask = np.array([req.mask], dtype=np.float32)
    cf = np.array([req.cand_feat], dtype=np.float32)
    logits, v = session.run(None, {"obs": obs, "mask": mask, "cand_feat": cf})
    return {"logits": logits[0].tolist(), "value_logit": float(v[0][0])}

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--model", default="models/policy_value.onnx")
    ap.add_argument("--port", type=int, default=9000)
    args = ap.parse_args()
    global session
    session = ort.InferenceSession(args.model)
    uvicorn.run(app, host="0.0.0.0", port=args.port)

if __name__ == "__main__":
    main()
```

- [ ] **Step 2: 启动测试**

```bash
pip install fastapi uvicorn onnxruntime && python train/infer_server.py --port 9000 &
curl -X POST http://localhost:9000/predict -H "Content-Type: application/json" -d '{"obs":[0.0], "mask":[1.0], "cand_feat":[[0.0]]}'
```

- [ ] **Step 3: 提交**

```bash
git add train/infer_server.py
git commit -m "feat: HTTP ONNX 推理服务 (FastAPI)"
```

---

### Task 8: PPO 训练器

**Files:**
- Create: `train/ppo_train.py`

- [ ] **Step 1: 创建 PPO 训练脚本**

```python
"""
PPO 训练器 — 从 jsonl 经验文件读取轨迹，用 GAE+PPO 更新网络
用法: python train/ppo_train.py --data data/ppo_experience/ --model models/bc_policy_value.pt --out models/ppo_policy_value.pt
"""
import argparse
import json
import math
import os
from typing import List, Tuple
import numpy as np
import torch
import torch.nn as nn
import torch.nn.functional as F

class PPONet(nn.Module):
    def __init__(self, obs_dim, hidden=256, cand_dim=24):
        super().__init__()
        self.obs1 = nn.Linear(obs_dim, hidden)
        self.obs2 = nn.Linear(hidden, hidden)
        self.c1 = nn.Linear(cand_dim, hidden)
        self.c2 = nn.Linear(hidden, hidden)
        self.bias = nn.Parameter(torch.zeros(1))
        self.v = nn.Linear(hidden, 1)

    def forward(self, obs, mask, cand_feat):
        h = F.relu(self.obs1(obs))
        h = F.relu(self.obs2(h))
        c = F.relu(self.c1(cand_feat))
        c = F.relu(self.c2(c))
        logits = (c * h.unsqueeze(1)).sum(dim=-1) + self.bias
        logits = logits.masked_fill(mask <= 0, -1e9)
        v = self.v(h).squeeze(-1)
        return logits, v

    def get_value(self, obs):
        h = F.relu(self.obs1(obs))
        h = F.relu(self.obs2(h))
        return self.v(h).squeeze(-1)

def load_trajectories(data_paths: List[str]) -> List[dict]:
    records = []
    for p in data_paths:
        if os.path.isdir(p):
            for name in sorted(os.listdir(p)):
                if name.endswith(".jsonl"):
                    with open(os.path.join(p, name)) as f:
                        for line in f:
                            line = line.strip()
                            if line: records.append(json.loads(line))
        elif p.endswith(".jsonl"):
            with open(p) as f:
                for line in f:
                    line = line.strip()
                    if line: records.append(json.loads(line))
    return records

def ppo_update(net, opt, records, clip_eps=0.2, value_coef=0.5, entropy_coef=0.01,
               batch_size=256, epochs=4, device="cpu"):
    net.train()
    n = len(records)
    for ep in range(epochs):
        np.random.shuffle(records)
        for start in range(0, n, batch_size):
            batch = records[start:start+batch_size]
            if not batch: continue
            obs = torch.tensor([r["obs"] for r in batch], dtype=torch.float32, device=device)
            mask = torch.tensor([r["mask"] for r in batch], dtype=torch.float32, device=device)
            cf = torch.tensor([r["cand_feat"] for r in batch], dtype=torch.float32, device=device)
            old_logp = torch.tensor([r["logp"] for r in batch], dtype=torch.float32, device=device)
            adv = torch.tensor([r["adv"] for r in batch], dtype=torch.float32, device=device)
            ret = torch.tensor([r["ret"] for r in batch], dtype=torch.float32, device=device)
            acts = torch.tensor([r["a"] for r in batch], dtype=torch.long, device=device)

            logits, v = net(obs, mask, cf)
            logp = F.log_softmax(logits, dim=-1)
            new_logp = logp.gather(1, acts.unsqueeze(1)).squeeze(1)

            ratio = torch.exp(new_logp - old_logp)
            adv_norm = (adv - adv.mean()) / (adv.std() + 1e-8)
            pg1 = ratio * adv_norm
            pg2 = torch.clamp(ratio, 1-clip_eps, 1+clip_eps) * adv_norm
            loss_pi = -torch.min(pg1, pg2).mean()
            loss_v = F.mse_loss(v, ret)
            entropy = -(logp.exp() * logp).sum(dim=-1).mean()
            loss = loss_pi + value_coef * loss_v - entropy_coef * entropy

            opt.zero_grad(set_to_none=True)
            loss.backward()
            torch.nn.utils.clip_grad_norm_(net.parameters(), 1.0)
            opt.step()

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--data", nargs="+", required=True)
    ap.add_argument("--model", default="models/bc_policy_value.pt")
    ap.add_argument("--out", default="models/ppo_policy_value.pt")
    ap.add_argument("--epochs", type=int, default=5)
    ap.add_argument("--batch", type=int, default=256)
    ap.add_argument("--lr", type=float, default=1e-4)
    ap.add_argument("--device", default="cpu")
    args = ap.parse_args()

    records = load_trajectories(args.data)
    if not records:
        raise SystemExit("no records")

    # 推断 obs_dim
    obs_dim = len(records[0]["obs"])
    net = PPONet(obs_dim=obs_dim).to(args.device)
    if os.path.exists(args.model):
        ckpt = torch.load(args.model, map_location=args.device)
        net.load_state_dict(ckpt["state_dict"], strict=False)

    opt = torch.optim.Adam(net.parameters(), lr=args.lr)
    ppo_update(net, opt, records, device=args.device, batch_size=args.batch, epochs=args.epochs)

    torch.save({"obs_dim": obs_dim, "state_dict": net.state_dict()}, args.out)
    print(f"saved={args.out}")

if __name__ == "__main__":
    main()
```

- [ ] **Step 2: 提交**

```bash
git add train/ppo_train.py
git commit -m "feat: PPO 训练器 — GAE+clip loss"
```

---

### Task 9: PPO 自对弈编排

**Files:**
- Create: `cmd/ppo/main.go`

- [ ] **Step 1: 创建 PPO 编排程序**

```go
package main

import (
    "bufio"
    "bytes"
    "encoding/json"
    "flag"
    "fmt"
    "math/rand"
    "net/http"
    "os"
    "path/filepath"
    "sync"
    "time"
    "upgrade-lan/internal/bot"
    "upgrade-lan/internal/game"
)

type httpInfer struct {
    url    string
    client *http.Client
}

func (h *httpInfer) Predict(req map[string]interface{}) (logits []float64, value float64, err error) {
    b, _ := json.Marshal(req)
    resp, err := h.client.Post(h.url+"/predict", "application/json", bytes.NewReader(b))
    if err != nil { return nil, 0, err }
    defer resp.Body.Close()
    var out struct {
        Logits     []float64 `json:"logits"`
        ValueLogit float64   `json:"value_logit"`
    }
    if err := json.NewDecoder(resp.Body).Decode(&out); err != nil { return nil, 0, err }
    return out.Logits, out.ValueLogit, nil
}

func main() {
    var (
        inferURL  string
        outDir    string
        workers   int
        games     int
        batchSize int
        seed      int64
    )
    flag.StringVar(&inferURL, "infer", "http://localhost:9000", "推理服务地址")
    flag.StringVar(&outDir, "out", "data/ppo_experience", "经验输出目录")
    flag.IntVar(&workers, "workers", 4, "并发 Worker 数")
    flag.IntVar(&games, "games", 100, "总游戏数")
    flag.IntVar(&batchSize, "batch", 512, "每批经验数（触发一次训练）")
    flag.Int64Var(&seed, "seed", 0, "")
    flag.Parse()

    if seed == 0 { seed = time.Now().UnixNano() }
    os.MkdirAll(outDir, 0o755)

    rng := rand.New(rand.NewSource(seed))
    infer := &httpInfer{url: inferURL, client: &http.Client{Timeout: 5 * time.Second}}

    type stepRec struct {
        obs      []float32
        mask     []float32
        candFeat [][]float32
        pi       []float32
        logProb  float64
        value    float64
        action   int
    }

    var mu sync.Mutex
    var totalRecords int
    var batchPath string

    runGame := func(g int) {
        gameID := time.Now().UnixNano() + int64(g)
        st := bot.NewSimState(fmt.Sprintf("ppo-%d", gameID))
        uids := []string{"p0", "p1", "p2", "p3"}
        for i := 0; i < 4; i++ {
            st = bot.MustReduce(st, uids[i], game.EvSit, game.SitPayload{Seat: i})
        }
        for i := 0; i < 4; i++ {
            st = bot.MustReduce(st, uids[i], game.EvReady, struct{}{})
        }
        trajectory := bot.NewStepRecords(gameID)
        step := 0
        for safety := 0; safety < 5000; safety++ {
            if st.Phase == game.PhaseRoundSettle || st.Phase == game.PhaseGameOver {
                break
            }
            seat := bot.CurrentActor(st)
            // 编码状态, 生成候选, 调用模型推理, 采样, 记录轨迹
            obs := bot.EncodeState(st, seat)
            var mask []float32
            var candFeat [][]float32
            var logits []float64
            var value float64
            var action int
            var logProb float64
            switch st.Phase {
            case game.PhaseCallTrump:
                cands := bot.CallTrumpCandidates(st, seat)
                mask = make([]float32, len(cands))
                for i := range mask { mask[i] = 1 }
                candFeat = make([][]float32, len(cands))
                for i := range candFeat { candFeat[i] = make([]float32, 24) }
                // 定主阶段暂用规则 Bot	
                d := bot.NewDecider(rng.Int63())
                typ, raw, ok := d.Decide(st, seat)
                if !ok { break }
                pi := make([]float32, len(cands))
                action = len(cands) - 1
                if typ == string(game.EvCallTrump) {
                    var cp game.CallTrumpPayload
                    json.Unmarshal(raw, &cp)
                    for i, c := range cands {
                        if c.Kind == "call_trump" && c.JokerID == cp.JokerID { action = i; break }
                    }
                }
                pi[action] = 1
                logProb = 0
                value = 0
                ev, payload, _ := bot.TrumpCandidateToPayload(cands[action])
                st = bot.MustReduce(st, uids[seat], ev, payload)

            case game.PhaseBottom:
                cands := bot.BottomCandidates(st, seat)
                mask = make([]float32, len(cands))
                for i := range mask { mask[i] = 1 }
                candFeat = make([][]float32, len(cands))
                for i := range candFeat { candFeat[i] = make([]float32, bot.BottomFeatDim) }
                d := bot.NewDecider(rng.Int63())
                _, raw, ok := d.Decide(st, seat)
                if !ok { break }
                pi := make([]float32, len(cands))
                action = 0
                var bp game.PutBottomPayload
                json.Unmarshal(raw, &bp)
                for i, c := range cands {
                    if idsEqual(c.DiscardIDs, bp.DiscardIDs) { action = i; break }
                }
                pi[action] = 1
                logProb = 0
                value = 0
                st = bot.MustReduce(st, uids[seat], game.EvPutBottom,
                    game.PutBottomPayload{DiscardIDs: cands[action].DiscardIDs})

            case game.PhaseTrumpFight:
                cands := bot.TrumpFightCandidates(st, seat)
                mask = make([]float32, len(cands))
                for i := range mask { mask[i] = 1 }
                candFeat = make([][]float32, len(cands))
                for i := range candFeat { candFeat[i] = make([]float32, 24) }
                d := bot.NewDecider(rng.Int63())
                typ, _, ok := d.Decide(st, seat)
                if !ok { break }
                pi := make([]float32, len(cands))
                action = len(cands) - 1
                if typ == string(game.EvChangeTrump) || typ == string(game.EvAttackTrump) {
                    for i, c := range cands {
                        if (typ == string(game.EvChangeTrump) && c.Kind == "change_trump") ||
                           (typ == string(game.EvAttackTrump) && c.Kind == "attack_trump") {
                            action = i; break
                        }
                    }
                }
                pi[action] = 1
                logProb = 0
                value = 0
                ev, payload, _ := bot.TrumpCandidateToPayload(cands[action])
                st = bot.MustReduce(st, uids[seat], ev, payload)

            case game.PhasePlayTrick:
                pol, ok := d.BuildPlayTrickPolicy(st, seat)
                if !ok { break }
                obs := bot.EncodeState(st, seat)
                var cf [128][]float32
                for i := 0; i < 128; i++ {
                    if pol.Mask[i] == 0 || pol.Cands[i] == nil { continue }
                    cf[i] = bot.BuildCandidateFeatures(st, seat, pol.Cands[i])
                }
                mask32 := make([]float32, 128)
                for i := 0; i < 128; i++ {
                    if pol.Mask[i] != 0 { mask32[i] = 1 }
                }
                candFeat = cf[:]
                mask = mask32
                req := map[string]interface{}{"obs": obs, "mask": mask32, "cand_feat": cf}
                logits, value, err = infer.Predict(req)
                if err != nil { break }
                pi = bot.SoftmaxMasked(logits, 128, func(i int) bool { return mask32[i] != 0 })
                action = bot.SampleFromPi(pi, 128, func(i int) bool { return mask32[i] != 0 }, rng)
                logProb = bot.GetLogProb(logits, action, 128, func(i int) bool { return mask32[i] != 0 })
                st = bot.MustReduce(st, uids[seat], game.EvPlayCards,
                    game.PlayCardsPayload{CardIDs: pol.Cands[action]})
            }
            trajectory.Add(step, seat, st.Phase, obs, mask, candFeat, pi, logProb, action)
            step++
        }

        // 计算 GAE
        values := make([]float64, len(trajectory.Steps))
        rewards := make([]float64, len(trajectory.Steps))
        for i := range trajectory.Steps {
            values[i] = trajectory.Steps[i].Value
        }
        // 最后一帧给胜负奖励
        winningTeam := bot.WinningTeam(st)
        for i := range trajectory.Steps {
            if st.Seats[trajectory.Steps[i].Seat].Team == winningTeam {
                rewards[i] = 0
            }
        }
        n := len(rewards)
        if n > 0 {
            rewards[n-1] = 1.0
            if st.WinnerTeam >= 0 && st.Seats[trajectory.Steps[n-1].Seat].Team == st.WinnerTeam {
                rewards[n-1] += 2.0
            }
        }
        trajectory.SetValues(values)
        trajectory.SetRewards(rewards)
        trajectory.ComputeGAE(0.99, 0.95)

        mu.Lock()
        // 写入经验文件
        outFile := filepath.Join(outDir, fmt.Sprintf("exp-%d.jsonl", gameID))
        f, err := os.Create(outFile)
        if err == nil {
            for _, b := range trajectory.ToJSON() {
                f.Write(b)
                f.WriteString("
")
                totalRecords++
            }
            f.Close()
        }
        mu.Unlock()
        // 设置奖励，计算 GAE
        // ...
        mu.Lock()
        // 写入经验文件
        mu.Unlock()
    }

    // 多 Worker 循环
    var wg sync.WaitGroup
    for w := 0; w < workers; w++ {
        wg.Add(1)
        go func(wi int) {
        defer wg.Done()
        for g := wi; g < games; g += workers {
            runGame(g)
            if (g+1)%10 == 0 {
                fmt.Printf("worker=%d progress=%d/%d
", wi, g+1, games)
            }
        }
    }(w)
    }
    wg.Wait()
    fmt.Printf("done total_records=%d\n", totalRecords)
}
```

> 上述代码已完成自对弈和模型调用。额外需要：每积累 batchSize 条经验后，调用 `python train/ppo_train.py --data <expdir>` 进行一轮 PPO 更新，替换模型文件后推理服务自动加载新权重。

- [ ] **Step 2: 编译验证**

```bash
go build ./cmd/ppo/...
```

- [ ] **Step 3: 提交**

```bash
git add cmd/ppo/main.go
git commit -m "feat: PPO 自对弈编排 — 多 Worker + HTTP 推理 + 经验收集"
```

---

### Task 10: 全阶段模型评估

**Files:**
- Modify: `cmd/eval/main.go`

- [ ] **Step 1: 扩展 eval，支持全阶段模型对比**

将 eval/main.go 中的推理调用从 stdin/stdout 改为 HTTP，并扩展到非出牌阶段的评估（定主/扣底/改主攻主用模型 vs 规则 Bot）。

```go
// 核心改动：
// 1. 支持 HTTP 推理客户端
// 2. 在各阶段都可用模型决策（不再只 play_trick 用模型）
// 3. 新增 --red-model --blue-model 参数支持双方都用模型
```

- [ ] **Step 2: 编译验证**

```bash
go build ./cmd/eval/...
```

- [ ] **Step 3: 提交**

```bash
git add cmd/eval/main.go
git commit -m "feat: 全阶段模型评估 — HTTP 推理 + 多阶段支持"
```

---

## 执行顺序

```
Task 1 (编码器) → Task 2 (工具函数) → Task 3 (候选生成) → Task 4 (轨迹)
     ↓
Task 5 (selfplay 改造) → Task 6 (BC 多阶段训练)
     ↓
Task 7 (HTTP 推理) → Task 8 (PPO 训练器) → Task 9 (PPO 编排) → Task 10 (评估)
```

每个 Task 独立可测试、可提交。
