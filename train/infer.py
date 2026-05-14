import argparse
import json
import sys
from typing import Dict, Tuple

import torch
import torch.nn as nn
import torch.nn.functional as F


class Net(nn.Module):
    def __init__(self, obs_dim: int, cand_dim: int, hidden: int):
        super().__init__()
        self.obs1 = nn.Linear(obs_dim, hidden)
        self.obs2 = nn.Linear(hidden, hidden)
        self.c1 = nn.Linear(cand_dim, hidden)
        self.c2 = nn.Linear(hidden, hidden)
        self.bias = nn.Parameter(torch.zeros(1))
        self.v = nn.Linear(hidden, 1)

    def forward(self, obs: torch.Tensor, mask: torch.Tensor, cand_feat: torch.Tensor) -> Tuple[torch.Tensor, torch.Tensor]:
        h = F.relu(self.obs1(obs))
        h = F.relu(self.obs2(h))
        c = F.relu(self.c1(cand_feat))
        c = F.relu(self.c2(c))
        logits = (c * h.unsqueeze(1)).sum(dim=-1) + self.bias
        logits = logits.masked_fill(mask <= 0.0, -1e9)
        v = self.v(h).squeeze(-1)
        return logits, v


def load_model(path: str, cand_dim: int, hidden: int, device: str) -> Tuple[Net, int]:
    ckpt: Dict = torch.load(path, map_location=device)
    obs_dim = int(ckpt["obs_dim"])
    net = Net(obs_dim=obs_dim, cand_dim=cand_dim, hidden=hidden).to(device)
    net.load_state_dict(ckpt["state_dict"])
    net.eval()
    return net, obs_dim


@torch.no_grad()
def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--model", default="models/policy_value.pt")
    ap.add_argument("--hidden", type=int, default=256)
    ap.add_argument("--cand_dim", type=int, default=24)
    ap.add_argument("--device", default="cpu")
    args = ap.parse_args()

    net, obs_dim = load_model(args.model, args.cand_dim, args.hidden, args.device)
    print(json.dumps({"ready": True, "obs_dim": obs_dim}), flush=True)

    for line in sys.stdin:
        line = line.strip()
        if not line:
            continue
        req = json.loads(line)
        obs = req.get("obs")
        mask = req.get("mask")
        cand_feat = req.get("cand_feat")
        if obs is None or mask is None or cand_feat is None:
            sys.stdout.write(json.dumps({"error": "missing obs/mask/cand_feat"}) + "\n")
            sys.stdout.flush()
            continue
        if len(mask) != 128:
            sys.stdout.write(json.dumps({"error": "mask must be len 128"}) + "\n")
            sys.stdout.flush()
            continue
        if len(cand_feat) != 128:
            sys.stdout.write(json.dumps({"error": "cand_feat must be len 128"}) + "\n")
            sys.stdout.flush()
            continue
        if len(obs) != obs_dim:
            sys.stdout.write(json.dumps({"error": f"obs dim mismatch want {obs_dim} got {len(obs)}"}) + "\n")
            sys.stdout.flush()
            continue

        cf_filled = []
        for i in range(128):
            row = cand_feat[i]
            if row is None:
                cf_filled.append([0.0] * args.cand_dim)
                continue
            if len(row) != args.cand_dim:
                sys.stdout.write(json.dumps({"error": "cand_feat row dim mismatch"}) + "\n")
                sys.stdout.flush()
                cf_filled = None
                break
            cf_filled.append(row)
        if cf_filled is None:
            continue

        obs_t = torch.tensor([obs], dtype=torch.float32, device=args.device)
        mask_t = torch.tensor([mask], dtype=torch.float32, device=args.device)
        cf_t = torch.tensor([cf_filled], dtype=torch.float32, device=args.device)
        logits, v = net(obs_t, mask_t, cf_t)
        out = {
            "logits": logits.squeeze(0).to("cpu").tolist(),
            "value_logit": float(v.squeeze(0).to("cpu")),
        }
        sys.stdout.write(json.dumps(out) + "\n")
        sys.stdout.flush()
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
