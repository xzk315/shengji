# P2-3 前端组件重构 实现计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 前端组件目录分层 + ActionBar 拆分 + composable 抽取，消除 GameView 桥接

**Architecture:** 5 个 Task：删无用文件 → 新建 composables → 新建 action 组件 → 目录重组（移动+改导入）→ 更新 views + 删除旧 ActionBar。每个 Task 保持前端可 build。

**Tech Stack:** Vue 3 + TypeScript + Vite

---

### Task 1: 删除 HelloWorld.vue

**Files:**
- Delete: `frontend/src/components/HelloWorld.vue`

- [ ] **Step 1: 删除文件**

```bash
rm frontend/src/components/HelloWorld.vue
```

- [ ] **Step 2: 验证构建**

Run: `cd /d/shengji/WebApp_PokerGame_Shengji/frontend && npx vite build`
Expected: 成功构建（无引用 HelloWorld 的地方）

- [ ] **Step 3: 提交**

```bash
git add frontend/src/components/HelloWorld.vue
git commit -m "chore: remove unused HelloWorld scaffold component"
```

---

### Task 2: 新建 composables

**Files:**
- Create: `frontend/src/composables/useSelection.ts`
- Create: `frontend/src/composables/useGameActions.ts`
- Create: `frontend/src/composables/useSeatStatus.ts`

- [ ] **Step 1: 创建 useSelection.ts**

```ts
import { ref, watch, computed } from 'vue'
import { useGameStore } from '../store/game'

export function useSelection() {
  const game = useGameStore()
  const selected = ref<Set<number>>(new Set())

  const phase = computed(() => game.view?.phase)
  const hand = computed(() => game.view?.myHand ?? [])
  const totalCount = computed(() =>
    hand.value.reduce((sum: number, group: any[]) => sum + group.length, 0)
  )

  function toggle(id: number) {
    if (selected.value.has(id)) selected.value.delete(id)
    else selected.value.add(id)
  }

  function clear() {
    selected.value.clear()
  }

  function toArray(): number[] {
    return Array.from(selected.value)
  }

  // phase 变化 → 清空
  watch(phase, () => clear())
  // 手牌总数变化 → 清空
  watch(totalCount, () => clear())

  return { selected, toggle, clear, toArray }
}
```

- [ ] **Step 2: 创建 useGameActions.ts**

从 ActionBar.vue 提取 `getCardsByIds` / `isJoker` / `splitJokers`：

```ts
import { useGameStore } from '../store/game'

type Card = { id: number; suit: string; rank: string }

export function useGameActions() {
  const game = useGameStore()

  function getCardsByIds(ids: number[]): Card[] {
    const hand2D: Card[][] = (game.view?.myHand ?? []) as Card[][]
    const flat = hand2D.flat()
    const map = new Map<number, Card>()
    for (const c of flat) {
      if (c) map.set(c.id, c)
    }
    return ids
      .map((id) => map.get(id))
      .filter((c): c is Card => Boolean(c))
  }

  function isJoker(card: Card): boolean {
    return card.suit === 'SJ' || card.suit === 'BJ' || card.suit === '小王' || card.suit === '大王'
  }

  function splitJokers(ids: number[]) {
    const cards = getCardsByIds(ids)
    const jokers: Card[] = []
    const others: Card[] = []
    for (const c of cards) {
      if (isJoker(c)) jokers.push(c)
      else others.push(c)
    }
    return { jokers, others }
  }

  return { getCardsByIds, isJoker, splitJokers }
}
```

- [ ] **Step 3: 创建 useSeatStatus.ts**

从 SeatBar.vue 提取 `seatStatus()` 和 `isActiveSeat()` 逻辑：

```ts
import { computed } from 'vue'
import { useGameStore } from '../store/game'
import type { ViewState } from '../types/view'

export function useSeatStatus() {
  const game = useGameStore()
  const v = computed(() => game.view)

  function seatStatus(idx: number): string {
    const view = v.value
    if (!view) return ''
    const s = view.seats[idx]
    if (!s.uid) return '空位'
    if (!s.online) return '离线'
    if (view.phase === 'lobby') return s.ready ? '已准备' : '未准备'

    if (view.phase === 'call_trump') {
      if (view.callPassedSeats[idx]) return '已跳过'
      if (idx === view.callTurnSeat && view.callMode === 'ordered') return '轮到定主'
      if (view.callMode === 'race') return '抢主中'
      return '等待定主'
    }
    if (view.phase === 'bottom') {
      return idx === view.bottomOwnerSeat ? '扣底中' : '等待扣底'
    }
    if (view.phase === 'trump_fight') {
      if (idx === view.bottomOwnerSeat) return '等待他人改主/攻主'
      if (view.fightPassedSeats[idx]) return '已跳过'
      return '改主/攻主思考中'
    }
    if (view.phase === 'play_trick' || view.phase === 'follow_trick') {
      const pm = view.trick?.playedMoves?.[idx]
      const hasPlayed = !!pm
      if (hasPlayed) return idx === view.trick?.leaderSeat ? '已先手出牌' : '已出牌'
      if (idx === view.trick?.turnSeat) return '轮到出牌'
      return '等待出牌'
    }
    return ''
  }

  function isActiveSeat(idx: number): boolean {
    const view = v.value
    if (!view) return false
    if (view.phase === 'call_trump') {
      if (view.callMode === 'ordered') return idx === view.callTurnSeat
      return view.trump.callerSeat === -1 && !view.callPassedSeats[idx]
    }
    if (view.phase === 'bottom') {
      return idx === view.bottomOwnerSeat
    }
    if (view.phase === 'trump_fight') {
      if (idx === view.bottomOwnerSeat) return false
      return !view.fightPassedSeats[idx]
    }
    if (view.phase === 'play_trick' || view.phase === 'follow_trick') {
      return idx === view.trick?.turnSeat
    }
    return false
  }

  return { seatStatus, isActiveSeat }
}
```

- [ ] **Step 4: 验证构建**

Run: `cd /d/shengji/WebApp_PokerGame_Shengji/frontend && npx vite build`
Expected: 成功构建（新建文件，无引用破坏）

- [ ] **Step 5: 提交**

```bash
git add frontend/src/composables/
git commit -m "feat: add useSelection, useGameActions, useSeatStatus composables"
```

---

### Task 3: 新建 action 子组件（从 ActionBar 拆分）

**Files:**
- Create: `frontend/src/components/game/action/ActionPlayCard.vue`
- Create: `frontend/src/components/game/action/ActionCallTrump.vue`
- Create: `frontend/src/components/game/action/ActionTrumpFight.vue`
- Create: `frontend/src/components/game/action/ActionPutBottom.vue`
- Create: `frontend/src/components/game/action/ActionRoundSettle.vue`
- Create: `frontend/src/components/game/action/ActionClear.vue`

每个组件从原 `ActionBar.vue` 中提取对应部分。组件间独立，通过 `useSelection()` 获取选中牌，通过 `useGameActions()` 获取辅助函数。

- [ ] **Step 1: 创建 ActionPlayCard.vue**

```vue
<script setup lang="ts">
import { useGameStore } from '../../../store/game'
import { useSelection } from '../../../composables/useSelection'
import { computed } from 'vue'

const game = useGameStore()
const { toArray } = useSelection()
const v = computed(() => game.view)
const mySeat = computed(() => v.value?.mySeat ?? -1)
const trick = computed(() => v.value?.trick)

const canPlay = computed(() =>
  (v.value?.phase === 'play_trick' || v.value?.phase === 'follow_trick') &&
  mySeat.value >= 0 &&
  mySeat.value === trick.value?.turnSeat
)

function playCards() {
  if (!canPlay.value) return
  const ids = toArray()
  if (ids.length === 0) {
    game.pushMessage('error', '请先选择要出的牌')
    return
  }
  game.sendEvent('game.play_cards', { cardIds: ids })
}
</script>

<template>
  <button @click="playCards" :disabled="!canPlay">出牌</button>
</template>

<style scoped>
button {
  background: rgba(255, 215, 0, 1);
  margin-right: 6px;
  margin-bottom: 6px;
  min-width: 60px;
  min-height: 44px;
  border: 1px solid transparent;
  outline: none;
}
button:disabled {
  opacity: 0.3;
  cursor: not-allowed;
}
button:hover {
  background: rgba(255, 215, 0, 0.7);
}
</style>
```

- [ ] **Step 2: 创建 ActionCallTrump.vue**

```vue
<script setup lang="ts">
import { useGameStore } from '../../../store/game'
import { useSelection } from '../../../composables/useSelection'
import { useGameActions } from '../../../composables/useGameActions'
import { computed } from 'vue'

const game = useGameStore()
const { toArray } = useSelection()
const { splitJokers } = useGameActions()
const v = computed(() => game.view)
const mySeat = computed(() => v.value?.mySeat ?? -1)

const canCall = computed(() =>
  v.value?.phase === 'call_trump' &&
  mySeat.value >= 0 &&
  (v.value.callMode === 'race'
    ? v.value.trump.callerSeat === -1
    : mySeat.value === v.value.callTurnSeat)
)

function callTrump() {
  if (!canCall.value) return
  const ids = toArray()
  if (!v.value?.myHand || v.value.myHand.length === 0) {
    game.pushMessage('error', '手牌尚未同步，无法操作')
    return
  }
  const { jokers, others } = splitJokers(ids)
  if (jokers.length !== 1) {
    game.pushMessage('error', '定主：请选择且仅选择 1 张王')
    return
  }
  const joker = jokers[0]
  if (!joker) return
  if (others.length !== 1 && others.length !== 2) {
    game.pushMessage('error', '定主：还需选择 1~2 张级牌')
    return
  }
  game.sendEvent('game.call_trump', {
    jokerId: joker.id,
    levelIds: others.map((c) => c.id),
  })
}
</script>

<template>
  <button @click="callTrump" :disabled="!canCall">定主</button>
</template>

<style scoped>
button {
  background: rgba(255, 215, 0, 1);
  margin-right: 6px;
  margin-bottom: 6px;
  min-width: 60px;
  min-height: 44px;
  border: 1px solid transparent;
  outline: none;
}
button:disabled { opacity: 0.3; cursor: not-allowed; }
button:hover { background: rgba(255, 215, 0, 0.7); }
</style>
```

- [ ] **Step 3: 创建 ActionTrumpFight.vue**

```vue
<script setup lang="ts">
import { useGameStore } from '../../../store/game'
import { useSelection } from '../../../composables/useSelection'
import { useGameActions } from '../../../composables/useGameActions'
import { computed } from 'vue'

const game = useGameStore()
const { toArray } = useSelection()
const { splitJokers } = useGameActions()
const v = computed(() => game.view)
const mySeat = computed(() => v.value?.mySeat ?? -1)

const canFight = computed(() =>
  v.value?.phase === 'trump_fight' &&
  mySeat.value >= 0 &&
  mySeat.value !== v.value?.bottomOwnerSeat
)

const canChange = computed(() => canFight.value && v.value?.trump.locked === false)
const canAttack = computed(() => canFight.value)

const canPass = computed(() => {
  if (mySeat.value < 0) return false
  if (v.value?.phase === 'trump_fight') {
    if (mySeat.value === v.value?.bottomOwnerSeat) return false
    return !v.value?.fightPassedSeats?.[mySeat.value]
  }
  return false
})

function changeTrump() {
  if (!canChange.value) return
  const ids = toArray()
  const { jokers, others } = splitJokers(ids)
  if (jokers.length !== 1) {
    game.pushMessage('error', '改主：请选择且仅选择 1 张王')
    return
  }
  const joker = jokers[0]
  if (!joker) return
  if (others.length !== 2) {
    game.pushMessage('error', '改主：还需选择 2 张级牌')
    return
  }
  game.sendEvent('game.change_trump', {
    jokerId: joker.id,
    levelIds: others.map((c) => c.id),
  })
}

function attackTrump() {
  if (!canAttack.value) return
  const ids = toArray()
  const { jokers, others } = splitJokers(ids)
  if (others.length !== 0) {
    game.pushMessage('error', '攻主：只能选择王牌（2 张）')
    return
  }
  if (jokers.length !== 2) {
    game.pushMessage('error', '攻主：请选择正好 2 张王')
    return
  }
  game.sendEvent('game.attack_trump', {
    jokerIds: jokers.map((c) => c.id),
  })
}

function callPass() {
  if (!canPass.value) return
  game.sendEvent('game.call_pass', {})
}
</script>

<template>
  <button @click="changeTrump" :disabled="!canChange">改主</button>
  <button @click="attackTrump" :disabled="!canAttack">攻主</button>
  <button @click="callPass" :disabled="!canPass">跳过</button>
</template>

<style scoped>
button {
  background: rgba(255, 215, 0, 1);
  margin-right: 6px;
  margin-bottom: 6px;
  min-width: 60px;
  min-height: 44px;
  border: 1px solid transparent;
  outline: none;
}
button:disabled { opacity: 0.3; cursor: not-allowed; }
button:hover { background: rgba(255, 215, 0, 0.7); }
</style>
```

- [ ] **Step 4: 创建 ActionPutBottom.vue**

```vue
<script setup lang="ts">
import { useGameStore } from '../../../store/game'
import { useSelection } from '../../../composables/useSelection'
import { computed } from 'vue'

const game = useGameStore()
const { toArray } = useSelection()
const v = computed(() => game.view)
const mySeat = computed(() => v.value?.mySeat ?? -1)

const canPut = computed(() =>
  v.value?.phase === 'bottom' &&
  mySeat.value >= 0 &&
  mySeat.value === v.value?.bottomOwnerSeat
)

function putBottom() {
  if (!canPut.value) return
  const ids = toArray()
  if (ids.length !== 8) {
    game.pushMessage('error', '扣底必须选择正好 8 张牌')
    return
  }
  game.sendEvent('game.put_bottom', { discardIds: ids })
}
</script>

<template>
  <button @click="putBottom" :disabled="!canPut">扣底</button>
</template>

<style scoped>
button {
  background: rgba(255, 215, 0, 1);
  margin-right: 6px;
  margin-bottom: 6px;
  min-width: 60px;
  min-height: 44px;
  border: 1px solid transparent;
  outline: none;
}
button:disabled { opacity: 0.3; cursor: not-allowed; }
button:hover { background: rgba(255, 215, 0, 0.7); }
</style>
```

- [ ] **Step 5: 创建 ActionRoundSettle.vue**

```vue
<script setup lang="ts">
import { useGameStore } from '../../../store/game'
import { computed } from 'vue'

const game = useGameStore()
const v = computed(() => game.view)
const mySeat = computed(() => v.value?.mySeat ?? -1)

const canNextRound = computed(() =>
  mySeat.value >= 0 &&
  v.value?.phase === 'round_settle' &&
  mySeat.value === v.value?.nextStarterSeat
)

const canNewGame = computed(() =>
  mySeat.value >= 0 &&
  v.value?.phase === 'game_over'
)

function nextRound() {
  if (!canNextRound.value) return
  game.sendEvent('game.start_next_round', {})
}

function newGame() {
  if (!canNewGame.value) return
  game.sendEvent('game.new_game', {})
}
</script>

<template>
  <button @click="nextRound" :disabled="!canNextRound">下一小局</button>
  <button @click="newGame" :disabled="!canNewGame">开始新局</button>
</template>

<style scoped>
button {
  background: rgba(255, 215, 0, 1);
  margin-right: 6px;
  margin-bottom: 6px;
  min-width: 60px;
  min-height: 44px;
  border: 1px solid transparent;
  outline: none;
}
button:disabled { opacity: 0.3; cursor: not-allowed; }
button:hover { background: rgba(255, 215, 0, 0.7); }
</style>
```

- [ ] **Step 6: 创建 ActionClear.vue**

```vue
<script setup lang="ts">
import { useSelection } from '../../../composables/useSelection'

const { clear } = useSelection()
</script>

<template>
  <button @click="clear">清空选择</button>
</template>

<style scoped>
button {
  background: rgba(255, 215, 0, 1);
  margin-right: 6px;
  margin-bottom: 6px;
  min-width: 60px;
  min-height: 44px;
  border: 1px solid transparent;
  outline: none;
}
button:disabled { opacity: 0.3; cursor: not-allowed; }
button:hover { background: rgba(255, 215, 0, 0.7); }
</style>
```

- [ ] **Step 7: 验证构建**

Run: `cd /d/shengji/WebApp_PokerGame_Shengji/frontend && npx vite build`
Expected: 成功构建（新文件，不影响现有代码）

- [ ] **Step 8: 提交**

```bash
git add frontend/src/components/game/
git commit -m "feat: split ActionBar into phase-specific action components"
```

---

### Task 4: 目录重组 — 移动现有组件

**Files:**
- Move 14 components to new directories
- Update ALL import paths

创建目标目录然后逐个移动文件，使用 `git mv` 保留历史。每个移动后立即更新该文件内部 import 和所有引用它的外部 import。

- [ ] **Step 1: 创建目录结构**

```bash
mkdir -p frontend/src/components/common
mkdir -p frontend/src/components/lobby
mkdir -p frontend/src/components/game/hand
mkdir -p frontend/src/components/game/seat
mkdir -p frontend/src/components/game/board
```

- [ ] **Step 2: 移动 common 组件**

```bash
git mv frontend/src/components/CardItem.vue frontend/src/components/common/CardItem.vue
git mv frontend/src/components/PlayedCardItem.vue frontend/src/components/common/PlayedCardItem.vue
git mv frontend/src/components/Placeholder.vue frontend/src/components/common/Placeholder.vue
```

更新 common/CardItem.vue 的 import（`../utils/card` → `../../utils/card`）：
```ts
import { suitToSymbol } from '../../utils/card'
```

更新 common/PlayedCardItem.vue 的 import（`../utils/card` → `../../utils/card`）：
```ts
import { suitToSymbol } from '../../utils/card'
```

- [ ] **Step 3: 移动 lobby 组件**

```bash
git mv frontend/src/components/ConnectionPanel.vue frontend/src/components/lobby/ConnectionPanel.vue
git mv frontend/src/components/SeatList.vue frontend/src/components/lobby/SeatList.vue
```

更新 lobby/ConnectionPanel.vue 的 import（`../store/game` → `../../store/game`）：
```ts
import { useGameStore } from '../../store/game'
```

更新 lobby/SeatList.vue 的 import（`../store/game` → `../../store/game`）：
```ts
import { useGameStore } from '../../store/game'
```

- [ ] **Step 4: 移动 game/hand 组件**

```bash
git mv frontend/src/components/HandArea.vue frontend/src/components/game/hand/HandArea.vue
```

更新 game/hand/HandArea.vue 的 imports：
```ts
import { useGameStore } from '../../../store/game'
import CardItem from '../../common/CardItem.vue'
```

- [ ] **Step 5: 移动 game/seat 组件**

```bash
git mv frontend/src/components/SeatBar.vue frontend/src/components/game/seat/SeatBar.vue
git mv frontend/src/components/TrickPlayView.vue frontend/src/components/game/seat/TrickPlayView.vue
```

更新 game/seat/SeatBar.vue 的 imports：
```ts
import { useGameStore } from '../../../store/game'
import TrickPlayView from './TrickPlayView.vue'
```

更新 game/seat/TrickPlayView.vue 的 import（`./PlayedCardItem.vue` → `../common/PlayedCardItem.vue`）：
```ts
import PlayedCardItem from '../common/PlayedCardItem.vue'
```

- [ ] **Step 6: 移动 game/board 组件**

```bash
git mv frontend/src/components/GameStatusBar.vue frontend/src/components/game/board/GameStatusBar.vue
git mv frontend/src/components/RoundStatusBar.vue frontend/src/components/game/board/RoundStatusBar.vue
git mv frontend/src/components/BottomArea.vue frontend/src/components/game/board/BottomArea.vue
git mv frontend/src/components/Record.vue frontend/src/components/game/board/Record.vue
git mv frontend/src/components/MessagePanel.vue frontend/src/components/game/board/MessagePanel.vue
```

更新 board 组件的内部 import：

`game/board/GameStatusBar.vue`：
```ts
import { useGameStore } from '../../../store/game'
```

`game/board/RoundStatusBar.vue`：
```ts
import { useGameStore } from '../../../store/game'
import { suitToSymbol } from '../../../utils/card'
```

`game/board/BottomArea.vue`：
```ts
import { useGameStore } from '../../../store/game'
import PlayedCardItem from '../../common/PlayedCardItem.vue'
```

`game/board/Record.vue`：
```ts
import { useGameStore } from '../../../store/game'
```

`game/board/MessagePanel.vue`：
```ts
import { useGameStore } from '../../../store/game'
```

- [ ] **Step 7: 验证构建**

Run: `cd /d/shengji/WebApp_PokerGame_Shengji/frontend && npx vite build`
Expected: 成功构建（所有导入路径正确）

- [ ] **Step 8: 提交**

```bash
git add frontend/src/components/
git commit -m "refactor: restructure components into common/lobby/game dirs"
```

---

### Task 5: 更新 views + 删除旧 ActionBar

**Files:**
- Modify: `frontend/src/views/GameView.vue`
- Modify: `frontend/src/views/RoomView.vue`
- Delete: `frontend/src/components/ActionBar.vue`
- Modify: `frontend/src/components/game/seat/SeatBar.vue`（改用 useSeatStatus composable）

- [ ] **Step 1: 更新 GameView.vue**

完全替换 `frontend/src/views/GameView.vue`：

```vue
<script setup lang="ts">
import { computed } from 'vue'
import { useGameStore } from '../store/game'
import GameStatusBar from '../components/game/board/GameStatusBar.vue'
import RoundStatusBar from '../components/game/board/RoundStatusBar.vue'
import SeatBar from '../components/game/seat/SeatBar.vue'
import HandArea from '../components/game/hand/HandArea.vue'
import MessagePanel from '../components/game/board/MessagePanel.vue'
import BottomArea from '../components/game/board/BottomArea.vue'
import Record from '../components/game/board/Record.vue'
import ActionPlayCard from '../components/game/action/ActionPlayCard.vue'
import ActionCallTrump from '../components/game/action/ActionCallTrump.vue'
import ActionTrumpFight from '../components/game/action/ActionTrumpFight.vue'
import ActionPutBottom from '../components/game/action/ActionPutBottom.vue'
import ActionRoundSettle from '../components/game/action/ActionRoundSettle.vue'
import ActionClear from '../components/game/action/ActionClear.vue'

const game = useGameStore()
const v = computed(() => game.view)
</script>

<template>
  <div class="view-container">
    <GameStatusBar />
    <RoundStatusBar />
    <SeatBar />
    <HandArea />
    <ActionPlayCard v-if="v?.phase === 'play_trick' || v?.phase === 'follow_trick'" />
    <ActionCallTrump v-if="v?.phase === 'call_trump'" />
    <ActionPutBottom v-if="v?.phase === 'bottom'" />
    <ActionTrumpFight v-if="v?.phase === 'trump_fight'" />
    <ActionRoundSettle v-if="v?.phase === 'round_settle' || v?.phase === 'game_over'" />
    <ActionClear v-if="v?.phase === 'play_trick' || v?.phase === 'call_trump' || v?.phase === 'bottom' || v?.phase === 'trump_fight'" />
    <BottomArea />
    <MessagePanel />
    <Record />
  </div>
</template>
```

- [ ] **Step 2: 更新 RoomView.vue**

替换 import 路径：

```vue
<script setup lang="ts">
import ConnectionPanel from '../components/lobby/ConnectionPanel.vue'
import SeatList from '../components/lobby/SeatList.vue'
</script>

<template>
  <div class="view-container">
    <h2>大厅-房间界面</h2>
    <ConnectionPanel />
    <SeatList />
  </div>
</template>
```

- [ ] **Step 3: 精简 SeatBar.vue**

移除 `seatStatus()` 和 `isActiveSeat()` 函数体，改用 composable。将以下两个函数替换为一行 import + 调用：

```ts
// 删除原有的 seatStatus(idx) 和 isActiveSeat(idx) 两个函数
// 在 script setup 顶部添加：
import { useSeatStatus } from '../../../composables/useSeatStatus'
const { seatStatus, isActiveSeat } = useSeatStatus()
```

（template 中 `seatStatus()` 和 `isActiveSeat()` 调用保持不变。）

- [ ] **Step 4: 删除旧 ActionBar.vue**

```bash
rm frontend/src/components/ActionBar.vue
```

- [ ] **Step 5: 验证构建**

Run: `cd /d/shengji/WebApp_PokerGame_Shengji/frontend && npx vite build`
Expected: 成功构建

- [ ] **Step 6: 提交**

```bash
git add frontend/src/views/GameView.vue frontend/src/views/RoomView.vue frontend/src/components/game/seat/SeatBar.vue
git add frontend/src/components/ActionBar.vue
git commit -m "refactor: update views with new component paths, delete old ActionBar"
```
