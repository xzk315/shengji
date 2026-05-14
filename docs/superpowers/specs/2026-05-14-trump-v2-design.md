# 主牌系统 v2 设计 Spec

## 概述

将定主规则从"1王+级牌"改为"单张级牌亮主 + 一对牌反主 + 自保加固"，替换现有孝汾规则。

## 阶段模型

```
lobby
  ↓
dealing（发牌）
  ↓
call_trump（亮主窗口）
  ├─ 有人亮主 → trump_fight
  └─ 无人亮主 → 翻底牌定主 → bottom
  ↓
trump_fight（反主窗口）
  │  抢反：任何非队友可用更强牌型反
  │  自保：亮主者可加同花色另一张级牌加固
  │  无人再反 → bottom
  ↓
bottom（庄家扣底）
  ↓
play_trick（出牌）
  ↓
round_settle（结算）
```

## 亮主阶段

**事件：**
- `game.call_trump {cardId}` — 用一张级牌亮主
- `game.call_pass` — 跳过

**规则：**
- 必须是本组当前级牌点数
- 已用于亮主/反主的牌不可再用
- 四人全 pass → 翻底牌第一张定主

**效果：**
- 亮主牌花色 = 主花色
- 级牌 = 本组级牌
- 亮主者 = 庄家
- → 进入 trump_fight

## 反主阶段

**牌型强度：**
```
一对级牌(同花色) < 一对小王 < 一对大王
```

**反主规则：**
- 任何非队友可随意抢反，更强牌型覆盖
- 一对级牌 → 改主花色（庄家不变，首局除外）
- 一对大王/小王 → 硬主（HasTrumpSuit=false, Locked=true）

**自保规则：**
- 亮主者可打出同花色另一张级牌
- 加固后只能用一对王来反
- Locked=true

**事件：**
- `game.fight_trump {cardIds: [id1, id2]}` — 一对级牌/王
- `game.fight_pass` — 跳过
- `game.self_protect {cardId}` — 自保

## 无人亮主

翻底牌第一张，其花色 = 主花色，庄家 = 该花色级牌持有者（或 seat0）。

## 庄家规则

- 首局：最终亮主/反主方为庄家
- 之后牌局：反主不反庄，庄家始终是亮主方

## 数据结构变更

**TrumpState 新增字段：**
```
SelfProtected bool  // 是否已自保加固
DealerSeat    int   // 庄家座位（反主不改变）
```

**移除字段：**
```
CallerSeat  → 替换为 DealerSeat
```

**事件变更：**
- 新增 `EvSelfProtect`、`EvFightTrump`、`EvFightPass`
- 移除 `EvChangeTrump`、`EvAttackTrump`
- `EvCallTrump` 的 payload 改为 `{cardId}`
