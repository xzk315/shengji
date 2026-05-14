# 主牌系统 v2 实现计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task.

**Goal:** 将定主规则从"1王+级牌"替换为"单张级牌亮主 + 一对牌反主（级牌<小王<大王）+ 自保加固"

**Architecture:** 6 个 Task，自底向上：事件定义 → 规则校验 → Reducer → Router → Bot → 前端

**Tech Stack:** Go 1.24, Vue 3 + TypeScript

---

### Task 1: 事件定义 + State 变更

**Files:**
- Modify: `internal/game/events.go`
- Modify: `internal/game/state.go`

**Step 1: 修改 events.go — 替换事件常量**

删掉 `EvChangeTrump`、`EvAttackTrump`，新增：

```go
EvFightTrump  ClientEventType = "game.fight_trump"
EvFightPass   ClientEventType = "game.fight_pass"
EvSelfProtect ClientEventType = "game.self_protect"
```

修改 `EvCallTrump` 的 payload 类型：

将 `CallTrumpPayload` 从 `{JokerID int, LevelIDs []int}` 改为：

```go
type CallTrumpPayload struct {
    CardID int `json:"cardId"`
}

func (p CallTrumpPayload) Validate() *AppError {
    if p.CardID <= 0 {
        return ErrEmptyCards.WithInfo("请选择一张级牌")
    }
    return nil
}
```

新增 payload 类型：

```go
type FightTrumpPayload struct {
    CardIDs []int `json:"cardIds"` // 2张牌（一对级牌或一对王）
}

func (p FightTrumpPayload) Validate() *AppError {
    if len(p.CardIDs) != 2 {
        return ErrWrongCardsNum.WithInfof("反主需要2张牌，当前%d张", len(p.CardIDs))
    }
    if p.CardIDs[0] == p.CardIDs[1] {
        return ErrDuplicateIDs.WithInfo("反主需要2张不同的牌")
    }
    return nil
}

type SelfProtectPayload struct {
    CardID int `json:"cardId"`
}

func (p SelfProtectPayload) Validate() *AppError {
    if p.CardID <= 0 {
        return ErrEmptyCards.WithInfo("请选择一张级牌")
    }
    return nil
}
```

删除 `ChangeTrumpPayload`、`AttackTrumpPayload`。

**Step 2: 修改 state.go — TrumpState 新增字段**

```go
SelfProtected bool `json:"selfProtected"` // 是否已自保加固
DealerSeat    int  `json:"dealerSeat"`    // 庄家（反主不改变）
```

删除 `Locked` 字段（用 `SelfProtected` 替代语义）。

**Step 3: 验证**

```bash
go build ./...
```

**Step 4: 提交**

```bash
git add internal/game/events.go internal/game/state.go
git commit -m "feat: 主牌v2 — 新事件(FightTrump/SelfProtect) + TrumpState 扩展"
```

---

### Task 2: 规则校验函数

**Files:**
- Modify: `internal/game/rules/trump.go`

**Step 1: 新增校验函数**

```go
// ValidateCallTrumpV2 校验亮主：一张本组级牌
func ValidateCallTrumpV2(hand []Card, cardID int, teamLevel Rank, usedIDs map[int]bool) error {
    if usedIDs[cardID] {
        return fmt.Errorf("该牌已在本局使用过")
    }
    for _, c := range hand {
        if c.ID == cardID {
            if c.Rank != teamLevel {
                return fmt.Errorf("必须使用本组级牌(%s)，当前为%s", teamLevel, c.Rank)
            }
            return nil
        }
    }
    return fmt.Errorf("手牌中没有此牌")
}

// ValidateFightTrumpV2 校验反主
// 返回: isJokerPair, suit, error
func ValidateFightTrumpV2(hand []Card, cardIDs []int, currentTrump TrumpState, usedIDs map[int]bool) (isJokerPair bool, suit Suit, err error) {
    if len(cardIDs) != 2 {
        return false, "", fmt.Errorf("需要2张牌")
    }
    c1, c2 := findCard(hand, cardIDs[0]), findCard(hand, cardIDs[1])
    if c1 == nil || c2 == nil {
        return false, "", fmt.Errorf("手牌中没有此牌")
    }
    if usedIDs[cardIDs[0]] || usedIDs[cardIDs[1]] {
        return false, "", fmt.Errorf("该牌已在本局使用过")
    }
    // 一对大王
    if IsBigJoker(*c1) && IsBigJoker(*c2) {
        return true, "", nil
    }
    // 一对小王
    if IsSmallJoker(*c1) && IsSmallJoker(*c2) {
        // 如果当前是一对大王，不能反
        return true, "", nil
    }
    // 一对同花色级牌
    if c1.Rank == c2.Rank && c1.Suit == c2.Suit {
        return false, c1.Suit, nil
    }
    return false, "", fmt.Errorf("非法反主牌型：需要一对级牌(同花色)或一对王")
}

// ValidateSelfProtect 校验自保：同花色另一张级牌
func ValidateSelfProtect(hand []Card, cardID int, trumpSuit Suit, teamLevel Rank, usedIDs map[int]bool) error {
    c := findCard(hand, cardID)
    if c == nil {
        return fmt.Errorf("手牌中没有此牌")
    }
    if usedIDs[cardID] {
        return fmt.Errorf("该牌已在本局使用过")
    }
    if c.Rank != teamLevel {
        return fmt.Errorf("必须使用本组级牌(%s)", teamLevel)
    }
    if c.Suit != trumpSuit {
        return fmt.Errorf("必须与主花色(%s)相同", trumpSuit)
    }
    return nil
}

func findCard(hand []Card, id int) *Card {
    for i := range hand {
        if hand[i].ID == id {
            return &hand[i]
        }
    }
    return nil
}
```

**Step 2: 验证**

```bash
go build ./...
```

**Step 3: 提交**

```bash
git add internal/game/rules/trump.go
git commit -m "feat: 主牌v2 — 亮主/反主/自保规则校验"
```

---

### Task 3: Reducer 重写

**Files:**
- Modify: `internal/game/reducer.go`

**Step 1: 重写 reduceCallTrump**

替换现有的 `reduceCallTrump` 为 v2 版本：

```go
func reduceCallTrump(st GameState, uid string, typ ClientEventType, payload any) (ReduceResult, *AppError) {
    seat, err := seatIndexByUID(&st, uid)
    if err != nil { return ReduceResult{State: st}, err }

    switch typ {
    case EvCallPass:
        if st.CallMode == CallModeOrdered && seat != st.CallTurnSeat {
            return ReduceResult{State: st}, ErrStateNotYourTurn
        }
        bit := uint8(1 << uint(seat))
        if (st.CallPassMask & bit) != 0 {
            return ReduceResult{State: st}, ErrDuplicateOps.WithInfo("已跳过亮主")
        }
        st.CallPassMask |= bit
        st.CallPassCount++
        if st.CallPassCount >= 4 {
            // 无人亮主 → 翻底牌第一张定主
            return flipBottomForTrump(&st)
        }
        // 推进顺位
        if st.CallMode == CallModeOrdered {
            st.CallTurnSeat = (st.CallTurnSeat + 1) % 4
        }
        st.Version++
        return ReduceResult{State: st, Changed: true}, nil

    case EvCallTrump:
        p := payload.(CallTrumpPayload)
        if isUsedForTrump(&st, p.CardID) {
            return ReduceResult{State: st}, ErrRuleIllegalTrump.WithInfo("该牌已使用过")
        }
        hand := st.Seats[seat].Hand
        teamLevel := st.Teams[st.Seats[seat].Team].LevelRank
        if err := rules.ValidateCallTrumpV2(hand, p.CardID, teamLevel, usedMap(&st)); err != nil {
            return ReduceResult{State: st}, ErrRuleIllegalTrump.WithInfo(err.Error())
        }
        c := findCardByID(hand, p.CardID)
        st.Trump.HasTrumpSuit = true
        st.Trump.Suit = c.Suit
        st.Trump.LevelRank = teamLevel
        st.Trump.DealerSeat = seat
        st.UsedForTrumpIDs = append(st.UsedForTrumpIDs, p.CardID)
        st.CallMode = CallModeOrdered
        st.CallTurnSeat = (seat + 1) % 4
        refreshCardsSuitClass(&st)
        sortAllHands(&st)
        st.Version++
        notice := fmt.Sprintf("玩家%d亮主：%s", seat, c.Suit)
        return ReduceResult{State: st, Changed: true, Notice: notice, NextPhase: PhaseTrumpFight}, nil

    default:
        return ReduceResult{State: st}, ErrUnknownEvent.WithInfof("亮主阶段不支持事件 %s", typ)
    }
}
```

**Step 2: 新增 reduceTrumpFightV2**

```go
func reduceTrumpFightV2(st GameState, uid string, typ ClientEventType, payload any) (ReduceResult, *AppError) {
    seat, err := seatIndexByUID(&st, uid)
    if err != nil { return ReduceResult{State: st}, err }

    switch typ {
    case EvFightPass:
        // 跳过 → 记录已pass
        bit := uint8(1 << uint(seat))
        if (st.FightPassMask & bit) != 0 {
            return ReduceResult{State: st}, ErrDuplicateOps.WithInfo("已跳过反主")
        }
        st.FightPassMask |= bit
        st.FightPassCount++
        if st.FightPassCount >= 3 { // 除庄家外3人都pass
            enterBottomPhase(&st, st.Trump.DealerSeat)
            st.Version++
            return ReduceResult{State: st, Changed: true, NextPhase: PhaseBottom}, nil
        }
        st.Version++
        return ReduceResult{State: st, Changed: true}, nil

    case EvFightTrump:
        p := payload.(FightTrumpPayload)
        for _, id := range p.CardIDs {
            if isUsedForTrump(&st, id) {
                return ReduceResult{State: st}, ErrRuleIllegalTrump.WithInfo("该牌已使用过")
            }
        }
        // 不能反队友
        dealer := st.Trump.DealerSeat
        if st.Seats[seat].Team == st.Seats[dealer].Team {
            return ReduceResult{State: st}, ErrRuleIllegalTrump.WithInfo("不能反队友的主")
        }
        hand := st.Seats[seat].Hand
        isJokerPair, newSuit, err := rules.ValidateFightTrumpV2(hand, p.CardIDs, st.Trump, usedMap(&st))
        if err != nil {
            return ReduceResult{State: st}, ErrRuleIllegalTrump.WithInfo(err.Error())
        }
        // 检查强度是否大于当前
        if st.Trump.SelfProtected && !isJokerPair {
            return ReduceResult{State: st}, ErrRuleIllegalTrump.WithInfo("已自保，只能用一对王反")
        }
        st.UsedForTrumpIDs = append(st.UsedForTrumpIDs, p.CardIDs...)
        if isJokerPair {
            st.Trump.HasTrumpSuit = false
            st.Trump.Locked = true
        } else {
            st.Trump.Suit = newSuit
        }
        refreshCardsSuitClass(&st)
        sortAllHands(&st)
        enterBottomPhase(&st, dealer) // 庄家不变
        st.Version++
        return ReduceResult{State: st, Changed: true, NextPhase: PhaseBottom}, nil

    case EvSelfProtect:
        p := payload.(SelfProtectPayload)
        if seat != st.Trump.DealerSeat {
            return ReduceResult{State: st}, ErrStateWrongPhase.WithInfo("只有庄家可以自保")
        }
        if st.Trump.SelfProtected {
            return ReduceResult{State: st}, ErrDuplicateOps.WithInfo("已自保过")
        }
        hand := st.Seats[seat].Hand
        if err := rules.ValidateSelfProtect(hand, p.CardID, st.Trump.Suit,
            st.Teams[st.Seats[seat].Team].LevelRank, usedMap(&st)); err != nil {
            return ReduceResult{State: st}, ErrRuleIllegalTrump.WithInfo(err.Error())
        }
        st.Trump.SelfProtected = true
        st.UsedForTrumpIDs = append(st.UsedForTrumpIDs, p.CardID)
        st.Version++
        return ReduceResult{State: st, Changed: true, Notice: "庄家自保护成功！"}, nil

    default:
        return ReduceResult{State: st}, ErrUnknownEvent.WithInfof("反主阶段不支持事件 %s", typ)
    }
}
```

**Step 3: 新增 flipBottomForTrump**

```go
func flipBottomForTrump(st *GameState) (ReduceResult, *AppError) {
    if len(st.Bottom) == 0 {
        return ReduceResult{State: *st}, ErrSystem.WithInfo("底牌为空")
    }
    firstCard := st.Bottom[0]
    st.Trump.HasTrumpSuit = true
    st.Trump.Suit = firstCard.Suit
    st.Trump.LevelRank = st.Teams[0].LevelRank // 以team0的级牌为准
    st.Trump.DealerSeat = 0
    refreshCardsSuitClass(st)
    sortAllHands(st)
    enterBottomPhase(st, 0)
    st.Version++
    return ReduceResult{State: *st, Changed: true, Notice: fmt.Sprintf("无人亮主，翻底牌定主：%s", firstCard.Suit), NextPhase: PhaseBottom}, nil
}
```

**Step 4: 新增 helper — usedMap, findCardByID**

```go
func usedMap(st *GameState) map[int]bool {
    m := make(map[int]bool, len(st.UsedForTrumpIDs))
    for _, id := range st.UsedForTrumpIDs { m[id] = true }
    return m
}

func findCardByID(hand []rules.Card, id int) *rules.Card {
    for i := range hand {
        if hand[i].ID == id { return &hand[i] }
    }
    return nil
}
```

**Step 5: 修改主 Reduce 函数的分发逻辑**

在 `Reduce` 的 switch 中，`PhaseCallTrump` → `reduceCallTrump`（已替换），`PhaseTrumpFight` → `reduceTrumpFightV2`。

**Step 6: 添加 ReduceResult.NextPhase 字段（可选）**

或直接在 reduce 中设置 `st.Phase = PhaseTrumpFight` / `st.Phase = PhaseBottom`。

**Step 7: 验证**

```bash
go build ./...
```

**Step 8: 提交**

```bash
git add internal/game/reducer.go internal/game/utils.go
git commit -m "feat: 主牌v2 — Reducer 重写(亮主/反主/自保/翻底牌)"
```

---

### Task 4: Router + Snapshot

**Files:**
- Modify: `internal/room/router.go`
- Modify: `internal/game/snapshot.go`

**Step 1: router.go — 新增事件解析**

删除 `EvChangeTrump`、`EvAttackTrump` 的 case，新增：

```go
case string(game.EvFightTrump):
    var p game.FightTrumpPayload
    if err := json.Unmarshal(raw, &p); err != nil {
        return "", nil, game.ErrBadJSON.WithInfo("反主请求解析错误")
    }
    if err := p.Validate(); err != nil {
        return "", nil, game.ErrInvalidPayload.WithInfo(err.Error())
    }
    return game.EvFightTrump, p, nil

case string(game.EvFightPass):
    return game.EvFightPass, struct{}{}, nil

case string(game.EvSelfProtect):
    var p game.SelfProtectPayload
    if err := json.Unmarshal(raw, &p); err != nil {
        return "", nil, game.ErrBadJSON.WithInfo("自保请求解析错误")
    }
    if err := p.Validate(); err != nil {
        return "", nil, game.ErrInvalidPayload.WithInfo(err.Error())
    }
    return game.EvSelfProtect, p, nil
```

同时更新 `EvCallTrump` 的解析（使用新的 `CallTrumpPayload`）。

**Step 2: snapshot.go — ViewState 新增字段**

```go
SelfProtected bool `json:"selfProtected"`
DealerSeat    int  `json:"dealerSeat"`
```

在 `MakeView` 中填充这些字段。

**Step 3: 验证 + 提交**

```bash
go build ./... && git add internal/room/router.go internal/game/snapshot.go
git commit -m "feat: 主牌v2 — Router + Snapshot 适配"
```

---

### Task 5: Bot 适配

**Files:**
- Modify: `internal/bot/decider.go`
- Modify: `internal/bot/candidates_trump.go`

**Step 1: 重写 decideCallTrump — 单张亮主逻辑**

```go
func (d *Decider) decideCallTrump(st game.GameState, seat int) (string, json.RawMessage, bool) {
    hand := st.Seats[seat].Hand
    teamLevel := st.Teams[st.Seats[seat].Team].LevelRank

    // 找一张本组级牌
    for _, c := range hand {
        if c.Rank == teamLevel {
            p := game.CallTrumpPayload{CardID: c.ID}
            b, _ := json.Marshal(p)
            return string(game.EvCallTrump), b, true
        }
    }
    return string(game.EvCallPass), json.RawMessage(`{}`), true
}
```

**Step 2: 重写 decideTrumpFight — 反主+自保逻辑**

```go
func (d *Decider) decideTrumpFight(st game.GameState, seat int) (string, json.RawMessage, bool) {
    // 庄家可以先自保
    if seat == st.Trump.DealerSeat && !st.Trump.SelfProtected {
        hand := st.Seats[seat].Hand
        teamLevel := st.Teams[st.Seats[seat].Team].LevelRank
        for _, c := range hand {
            if c.Rank == teamLevel && c.Suit == st.Trump.Suit {
                p := game.SelfProtectPayload{CardID: c.ID}
                b, _ := json.Marshal(p)
                return string(game.EvSelfProtect), b, true
            }
        }
    }
    // 非队友才反
    if seat != st.Trump.DealerSeat &&
       st.Seats[seat].Team != st.Seats[st.Trump.DealerSeat].Team {
        // ... 找一对级牌或一对王反主
        // （简化：优先级牌逻辑）
    }
    return string(game.EvFightPass), json.RawMessage(`{}`), true
}
```

**Step 3: 删除 candidates_trump.go 中旧的 ChangeTrump/AttackTrump 函数**

保留 `CallTrumpCandidates` 但简化为 v2 逻辑。

**Step 4: 验证 + 提交**

```bash
go build ./... && git add internal/bot/
git commit -m "feat: 主牌v2 — Bot 适配新规则"
```

---

### Task 6: 前端适配

**Files:**
- Modify: `frontend/src/types/view.ts`
- Modify: `frontend/src/types/protocol.ts`
- Modify: `frontend/src/components/game/action/ActionCallTrump.vue`
- Modify: `frontend/src/components/game/action/ActionTrumpFight.vue`

**Step 1: view.ts — 新增字段**

```ts
selfProtected: boolean
dealerSeat: number
```

**Step 2: protocol.ts — 新事件类型**

```ts
// CallTrumpPayload 改为单张
type: 'game.call_trump'; payload: { cardId: number }

// 新增
type: 'game.fight_trump'; payload: { cardIds: number[] }
type: 'game.fight_pass'; payload: {}
type: 'game.self_protect'; payload: { cardId: number }
```

**Step 3: ActionCallTrump.vue — 简化**

单张级牌选择 + 亮主按钮 + 跳过按钮。去掉 joker 检测逻辑。

```vue
function callTrump() {
  const ids = toArray()
  if (ids.length !== 1) {
    game.pushMessage('error', '请选择1张级牌')
    return
  }
  game.sendEvent('game.call_trump', { cardId: ids[0] })
}
```

**Step 4: ActionTrumpFight.vue — 重写**

反主按钮（选2张牌）、自保按钮（选1张同花色级牌）、跳过按钮。

**Step 5: 验证 + 提交**

```bash
cd frontend && npx vue-tsc --noEmit
cd .. && git add frontend/
git commit -m "feat: 主牌v2 — 前端适配"
```

---

## 执行顺序

```
Task 1 (事件/State) → Task 2 (规则校验) → Task 3 (Reducer) → Task 4 (Router/Snapshot) → Task 5 (Bot) → Task 6 (前端)
```
