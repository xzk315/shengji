"""
PPO 训练器 — 从 jsonl 经验文件读取轨迹，用 GAE+PPO 更新网络
用法: python train/ppo_train.py --data data/ppo_experience/ --model models/bc_policy_value.pt --out models/ppo_policy_value.pt --device cpu
"""
import argparse
import json
import math
import os
from typing import List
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
                            if line:
                                records.append(json.loads(line))
        elif p.endswith(".jsonl"):
            with open(p) as f:
                for line in f:
                    line = line.strip()
                    if line:
                        records.append(json.loads(line))
    return records


def pad_to_max_cands(records: List[dict]) -> int:
    max_c = 1
    for r in records:
        mask = r.get("mask", [])
        if isinstance(mask, list):
            max_c = max(max_c, len(mask))
    return max_c


def ppo_update(net, opt, records, n_cands, clip_eps=0.2, value_coef=0.5, entropy_coef=0.01,
               batch_size=256, epochs=4, device="cpu"):
    net.train()
    n = len(records)
    if n == 0:
        return
    for ep in range(epochs):
        np.random.shuffle(records)
        for start in range(0, n, batch_size):
            batch = records[start:start + batch_size]
            if not batch:
                continue
            B = len(batch)
            obs_list = [r["obs"] for r in batch]
            obs = torch.tensor(obs_list, dtype=torch.float32, device=device)

            mask = torch.zeros(B, n_cands, dtype=torch.float32, device=device)
            cf = torch.zeros(B, n_cands, 24, dtype=torch.float32, device=device)
            for i, r in enumerate(batch):
                m = r.get("mask", [])
                c = r.get("cand_feat", [])
                for j, (mv, cv) in enumerate(zip(m, c)):
                    if j >= n_cands:
                        break
                    if mv and mv != 0:
                        mask[i, j] = 1.0
                        if cv and len(cv) == 24:
                            cf[i, j] = torch.tensor(cv, dtype=torch.float32)

            old_logp = torch.tensor([r.get("logp", 0.0) for r in batch], dtype=torch.float32, device=device)
            adv = torch.tensor([r.get("adv", 0.0) for r in batch], dtype=torch.float32, device=device)
            ret = torch.tensor([r.get("ret", 0.0) for r in batch], dtype=torch.float32, device=device)
            acts = torch.tensor([r.get("a", 0) for r in batch], dtype=torch.long, device=device)

            logits, v = net(obs, mask, cf)
            logp = F.log_softmax(logits, dim=-1)
            new_logp = logp.gather(1, acts.unsqueeze(1)).squeeze(1)

            ratio = torch.exp(new_logp - old_logp)
            adv_norm = (adv - adv.mean()) / (adv.std() + 1e-8)
            pg1 = ratio * adv_norm
            pg2 = torch.clamp(ratio, 1 - clip_eps, 1 + clip_eps) * adv_norm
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
    ap.add_argument("--data", nargs="+", required=True, help="经验数据路径")
    ap.add_argument("--model", default="models/bc_policy_value.pt", help="预训练模型")
    ap.add_argument("--out", default="models/ppo_policy_value.pt", help="输出模型")
    ap.add_argument("--epochs", type=int, default=5)
    ap.add_argument("--batch", type=int, default=256)
    ap.add_argument("--lr", type=float, default=1e-4)
    ap.add_argument("--hidden", type=int, default=256)
    ap.add_argument("--device", default="cpu")
    args = ap.parse_args()

    records = load_trajectories(args.data)
    if not records:
        raise SystemExit("no records found")

    obs_dim = len(records[0].get("obs", []))
    if obs_dim == 0:
        raise SystemExit("cannot infer obs_dim from first record")

    net = PPONet(obs_dim=obs_dim, hidden=args.hidden).to(args.device)
    if os.path.exists(args.model):
        ckpt = torch.load(args.model, map_location=args.device)
        net.load_state_dict(ckpt["state_dict"], strict=False)
        print(f"loaded pretrained model from {args.model}")

    n_cands = pad_to_max_cands(records)
    print(f"obs_dim={obs_dim} n_cands={n_cands} records={len(records)}")

    opt = torch.optim.Adam(net.parameters(), lr=args.lr)
    ppo_update(net, opt, records, n_cands, device=args.device,
               batch_size=args.batch, epochs=args.epochs)

    os.makedirs(os.path.dirname(args.out) or ".", exist_ok=True)
    torch.save({"obs_dim": obs_dim, "state_dict": net.state_dict()}, args.out)
    print(f"saved={args.out}")


if __name__ == "__main__":
    main()
