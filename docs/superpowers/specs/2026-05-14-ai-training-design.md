# AI 训练系统设计 Spec

## 概述

基于 BC（行为克隆）+ PPO（强化学习）两阶段训练，构建覆盖全决策阶段的升级 AI。第一阶段用 Bot 自对弈数据预训练策略网络，第二阶段用自对弈 PPO 让模型自我进化。

## 整体架构

```
┌─────────────────────────────────────────────────────┐
│                    训练循环                           │
│  SelfPlay Workers (多进程)  →  Experience Buffer    │
│       ↓                                              │
│  PPO Trainer (集中训练)    →  更新模型参数            │
│       ↓                                              │
│  新模型 → SelfPlay Workers → 循环                    │
└─────────────────────────────────────────────────────┘
```

模型内部结构：

```
  GameState ──→ [共享编码器] ──→ h (256 维隐向量)
                  │                    │
                  │        ┌───────────┼───────────┐
                  │        │           │           │
                  │    出牌头      定主头      扣底头  改主/攻主头
                  │   (128 logits) (候选logits) (候选logits) ...
                  │
                  └──→ [价值头] ──→ v (胜率标量)
```

## 共享编码器

输入特征（~200 维），从任意 GameState 提取：

| 特征组 | 维度 | 说明 |
|--------|------|------|
| 手牌分布 | 65 | 5 牌域 × 13 等级 one-hot |
| 玩家视角 | 4 | 当前 seat one-hot |
| 队伍 | 2 | 属于哪队 |
| 阶段 | 8 | 全部 8 个 phase one-hot |
| 级牌等级 | 13 | 本局级牌 |
| 主花色 | 5 | 4 花色 + 无主 |
| 各座状态 | 12 | 4 座 × 3 (has_player/online/ready) |
| 已出牌记录 | 65 | 5×13 记牌器 |
| 当前墩信息 | 10 | 先手牌域/牌型/拖拉机长度等 |
| 底牌/抠底 | 5 | 底牌点数/倍数/是否已揭示 |
| 得分 | 2 | 当前得分 + 80 归一化 |

编码器结构：`Input → Linear(256) → ReLU → Linear(256) → ReLU → h(256)`

编码器输入不含私有信息（其他人手牌），保证模型学到的是可从公开信息推断的策略。

## 各阶段策略头

### 出牌头（play_trick）

- 候选数：128（固定，不够 padding）
- 候选特征：24 维（suit_class, rank, is_trump 等）
- 输出：128 个 logits，mask 掉非法动作

### 定主头（call_trump）

- 动作：亮主 / pass
- 候选生成：遍历手中王牌 + 同色级牌对（所有合法组合），加 1 个 pass
- 候选特征：王牌 rank + 级牌 rank + 花色
- 输出：各候选 logits（含 pass）

### 扣底头（bottom）

- 动作：从 33 张手牌选 8 张扣底
- 动作空间大（C(33,8) ≈ 1e7），采用 **Top-K 方案**：
  - 规则筛选 32-64 个合理扣底候选（保留分牌 + 留主牌等启发式）
  - 模型对候选方案排序，选最优
- 候选特征：每个方案的统计（保留分数/主牌数/各花色张数等）

### 改主/攻主头（trump_fight）

- 动作：改主 / 攻主 / pass
- 候选生成：遍历手中合法组合 + pass
- 候选数：通常 1-5 个
- 输出：各候选 logits + pass logit

## 奖励设计

| 阶段 | 即时奖励 | 说明 |
|------|----------|------|
| 中间过程 | 0 | 不给奖励 |
| 小局结束 | ±1 | 己方得分 ≥ 80 → +1，< 80 → -1 |
| 整局结束 | ±2 | 先到 A 的队伍额外 +2 |

折扣因子 γ=0.99，用 GAE 回传奖励到每步决策。

## PPO 算法参数

| 参数 | 值 |
|------|-----|
| γ (gamma) | 0.99 |
| λ (GAE) | 0.95 |
| ε (clip) | 0.2 |
| 价值损失系数 | 0.5 |
| 熵正则系数 | 0.01 |
| 每轮更新次数 | 4 epochs |
| Batch size | 256 |
| 优化器 | Adam, lr=1e-4 |

### 损失函数

```
A_t = δ_t + γλ δ_{t+1} + (γλ)² δ_{t+2} + ...
δ_t = r_t + γ V(s_{t+1}) - V(s_t)

L = L_policy + 0.5 * L_value - 0.01 * H_entropy

L_policy = -min(ratio * A, clip(ratio, 0.8, 1.2) * A)
ratio = π_new(a|s) / π_old(a|s)
L_value = (V(s) - R_target)²
```

## 自对弈 Worker

```
Worker (Go goroutine)
  │
  ├─ 启动：连接模型推理服务
  ├─ 循环：
  │    ├─ 创建新 GameState
  │    ├─ 推进到需要决策的阶段
  │    ├─ 调用模型推理 → (policy logits, value)
  │    ├─ 按 policy 采样动作（温度探索）
  │    ├─ 记录 (s, π, V, a) 到轨迹
  │    ├─ 执行动作 → 更新 GameState
  │    └─ 小局/整局结束 → 计算 GAE → 写入经验文件
  └─ 新模型就绪时退出，重新加载
```

### 模型通信

- 方案：HTTP 服务（FastAPI），ONNX Runtime 推理
- 并行：4-8 个 Worker goroutine
- 每批经验：512 步触发一轮 PPO
- 经验格式：jsonl，包含 obs/mask/cand_feat/pi/value/logp

## BC → RL 衔接

1. **BC 预训练**：Bot 自对弈数据 → 监督学习，训练到 val accuracy 不再提升（约 5-10 epochs）
2. **权重加载**：BC 和 RL 共享同一网络结构，RL 直接加载 BC 权重
3. **RL 启动**：前 1000 步高温探索（τ=1.0），之后退火到 τ=0.1
4. **模型评估**：每轮 PPO 后新旧模型打 100 局，ELO 提升才保留
5. **终止条件**：ELO 连续 3 轮不提升，或达到 1M 步

## 实现模块

| 模块 | 语言/工具 | 职责 |
|------|-----------|------|
| 特征编码 | Go | GameState → 特征向量，替代 EncodeObs |
| 候选生成 | Go | 各阶段候选动作生成（复用现有 rules 逻辑） |
| 模型训练 | Python/PyTorch | 训练循环 + PPO 算法 |
| 模型推理 | Python/ONNX | HTTP 推理服务 |
| 自对弈 | Go | 多 Worker 并行打牌 |
| 模型评估 | Go | ELO 对比擂台赛 |
| 经验管理 | Go/Python | 经验缓冲 + 写入/读取 jsonl |

## 训练管线

```
1. 数据生成
   go run ./cmd/eval   →   data/*.jsonl (BC 数据)

2. BC 预训练
   go run ./cmd/train  →   models/bc_policy_value.pt

3. 启动推理服务
   python train/infer_server.py --model models/bc_policy_value.pt

4. PPO 自对弈 + 训练
   go run ./cmd/train --mode ppo  →  models/ppo_policy_value.pt

5. 模型评估
   go run ./cmd/eval --red models/ppo_xxx.pt --blue models/bc_xxx.pt
```
