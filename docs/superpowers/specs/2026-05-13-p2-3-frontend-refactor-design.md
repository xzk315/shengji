# P2-3: 前端组件重构

## 问题

前端组件结构存在以下问题：

- 组件扁平堆积在 `components/`，无分层，共 16 个文件难以定位
- `ActionBar.vue`（301行）承担全部 8 种游戏操作 + 卡牌校验，单一组件过大
- `SeatBar.vue`（259行）混合座位布局、出牌展示、各阶段状态逻辑
- `HelloWorld.vue` 为 Vite 脚手架残留
- `selectedIds` 通过 `GameView` 在 `HandArea` ↔ `ActionBar` 之间桥接，状态流脆弱
- 缺少可复用的 composable 抽象

## 方案

### 一、删除

- `HelloWorld.vue` — 脚手架残留

### 二、目录重组

```
src/components/
├── common/                   # 无业务逻辑
│   ├── CardItem.vue
│   ├── PlayedCardItem.vue
│   └── Placeholder.vue
├── lobby/                    # 大厅阶段
│   ├── ConnectionPanel.vue
│   └── SeatList.vue
└── game/                     # 游戏阶段
    ├── hand/  HandArea.vue
    ├── seat/  SeatBar.vue, TrickPlayView.vue
    ├── board/ RoundStatusBar.vue, GameStatusBar.vue, BottomArea.vue,
    │         Record.vue, MessagePanel.vue
    └── action/ ActionPlayCard.vue, ActionCallTrump.vue, ActionTrumpFight.vue,
               ActionPutBottom.vue, ActionRoundSettle.vue, ActionClear.vue
```

### 三、Composable 抽取

**新建 `composables/useSelection.ts`**：全局共享的手牌选中状态

- `selectedIds: Ref<Set<number>>`
- `toggle(id)` / `clear()` / `toArray(): number[]`
- `watch(phase)` `watch(handCount)` 自动清空

`HandArea`、`action/*` 组件直接调用 `useSelection()`，消除 `GameView` 桥接。

**新建 `composables/useGameActions.ts`**：共享的游戏操作辅助

- `getCardsByIds(ids)`, `isJoker(card)`, `splitJokers(ids)` — 从 ActionBar 移出
- 供 `ActionCallTrump` 和 `ActionTrumpFight` 共用

### 四、ActionBar 拆分

`ActionBar.vue` 删除，按游戏阶段拆为 6 个独立组件：

| 组件 | 职责 | 条件渲染 |
|---|---|---|
| `ActionPlayCard.vue` | `playCards()` + 出牌按钮 | `phase === 'play_trick'` |
| `ActionCallTrump.vue` | `callTrump()` + 定主按钮 | `phase === 'call_trump'` |
| `ActionTrumpFight.vue` | `changeTrump()` / `attackTrump()` / `callPass()` + 按钮 | `phase === 'trump_fight'` |
| `ActionPutBottom.vue` | `putBottom()` + 扣底按钮 | `phase === 'bottom'` |
| `ActionRoundSettle.vue` | `nextRound()` / `newGame()` + 按钮 | `phase === 'round_settle' \|\| 'game_over'` |
| `ActionClear.vue` | 清空选择按钮 | 多个阶段显示 |

### 五、View 层简化

**GameView.vue**：移除 `selectedIds` ref，action 组件改为条件渲染，仅保留布局编排：

```vue
<GameStatusBar />
<RoundStatusBar />
<SeatBar />
<HandArea />
<ActionPlayCard v-if="v?.phase === 'play_trick'" />
<ActionCallTrump v-if="v?.phase === 'call_trump'" />
<ActionTrumpFight v-if="v?.phase === 'trump_fight'" />
...
<BottomArea />
<MessagePanel />
<Record />
```

**RoomView.vue**：更新 import 路径。

**App.vue**：无需改动。

### 六、SeatBar 精简

将 `seatStatus()` 和 `isActiveSeat()` 的逻辑提取到 `composables/useSeatStatus.ts`，`SeatBar.vue` 只做布局渲染。

## 不改的

- 后端代码（零改动）
- 业务逻辑不变（仅搬迁、重组）
- 视觉样式不变
- store、services、types、utils 不变

## 文件变更

| 操作 | 文件 |
|---|---|
| 删除 | `components/HelloWorld.vue`, `components/ActionBar.vue` |
| 移动 | 14 个组件到 `common/`, `lobby/`, `game/*/` |
| 新建 | `composables/useSelection.ts`, `composables/useGameActions.ts`, `composables/useSeatStatus.ts` |
| 新建 | `game/action/ActionPlayCard.vue`, `ActionCallTrump.vue`, `ActionTrumpFight.vue`, `ActionPutBottom.vue`, `ActionRoundSettle.vue`, `ActionClear.vue` |
| 修改 | `views/GameView.vue`, `views/RoomView.vue` |
