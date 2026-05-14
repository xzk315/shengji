import argparse
import json
import math
import os
from dataclasses import dataclass
from typing import Iterable, List, Tuple

import torch
import torch.nn as nn
import torch.nn.functional as F


@dataclass
class Batch:
    obs: torch.Tensor
    mask: torch.Tensor
    cand_feat: torch.Tensor
    pi: torch.Tensor
    z: torch.Tensor
    z01: torch.Tensor


def read_jsonl(path: str) -> Iterable[dict]:
    with open(path, "r", encoding="utf-8") as f:
        for line in f:
            line = line.strip()
            if not line:
                continue
            yield json.loads(line)


def iter_files(paths: List[str]) -> List[str]:
    out: List[str] = []
    for p in paths:
        if os.path.isdir(p):
            for name in os.listdir(p):
                if name.lower().endswith(".jsonl"):
                    out.append(os.path.join(p, name))
        else:
            out.append(p)
    out.sort()
    return out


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


class MultiHeadNet(nn.Module):
    """Multi-head policy-value network covering all decision phases."""
    def __init__(self, obs_dim: int, hidden: int = 256, play_cand_dim: int = 24,
                 bottom_cand_dim: int = 10, trump_cand_dim: int = 8):
        super().__init__()
        # Shared encoder
        self.obs1 = nn.Linear(obs_dim, hidden)
        self.obs2 = nn.Linear(hidden, hidden)

        # Play trick head (128 candidates x 24-dim features)
        self.play_c1 = nn.Linear(play_cand_dim, hidden)
        self.play_c2 = nn.Linear(hidden, hidden)
        self.play_bias = nn.Parameter(torch.zeros(1))

        # Bottom head (64 candidates x 10-dim features)
        self.bt_c1 = nn.Linear(bottom_cand_dim, hidden)
        self.bt_c2 = nn.Linear(hidden, hidden)
        self.bt_bias = nn.Parameter(torch.zeros(1))

        # Trump head (small candidate count, encode each with MLP)
        self.trump_c1 = nn.Linear(trump_cand_dim, hidden)
        self.trump_c2 = nn.Linear(hidden, hidden)

        # Value head (shared)
        self.v = nn.Linear(hidden, 1)

    def encode_state(self, obs: torch.Tensor) -> torch.Tensor:
        h = F.relu(self.obs1(obs))
        h = F.relu(self.obs2(h))
        return h

    def forward_play(self, h: torch.Tensor, cand_feat: torch.Tensor,
                     mask: torch.Tensor) -> Tuple[torch.Tensor, torch.Tensor]:
        c = F.relu(self.play_c1(cand_feat))
        c = F.relu(self.play_c2(c))
        logits = (c * h.unsqueeze(2)).sum(dim=-1) + self.play_bias
        logits = logits.masked_fill(mask <= 0.0, -1e9)
        v = self.v(h).squeeze(-1)
        return logits, v

    def forward_bottom(self, h: torch.Tensor, cand_feat: torch.Tensor,
                       mask: torch.Tensor) -> Tuple[torch.Tensor, torch.Tensor]:
        c = F.relu(self.bt_c1(cand_feat))
        c = F.relu(self.bt_c2(c))
        logits = (c * h.unsqueeze(2)).sum(dim=-1) + self.bt_bias
        logits = logits.masked_fill(mask <= 0.0, -1e9)
        v = self.v(h).squeeze(-1)
        return logits, v

    def forward_trump(self, h: torch.Tensor, cand_feat: torch.Tensor,
                      mask: torch.Tensor) -> Tuple[torch.Tensor, torch.Tensor]:
        c = F.relu(self.trump_c1(cand_feat))
        c = F.relu(self.trump_c2(c))
        logits = (c * h.unsqueeze(2)).sum(dim=-1) + self.play_bias
        logits = logits.masked_fill(mask <= 0.0, -1e9)
        v = self.v(h).squeeze(-1)
        return logits, v


def _split_bucket(game_id: int, step: int, seat: int) -> int:
    x = (game_id ^ (step * 0x9E3779B185EBCA87) ^ (seat * 0xC2B2AE3D27D4EB4F)) & 0xFFFFFFFFFFFFFFFF
    x ^= (x >> 33) & 0xFFFFFFFFFFFFFFFF
    x = (x * 0xFF51AFD7ED558CCD) & 0xFFFFFFFFFFFFFFFF
    x ^= (x >> 33) & 0xFFFFFFFFFFFFFFFF
    x = (x * 0xC4CEB9FE1A85EC53) & 0xFFFFFFFFFFFFFFFF
    x ^= (x >> 33) & 0xFFFFFFFFFFFFFFFF
    return int(x % 100)


def iter_records(files: List[str], split: str, val_percent: int) -> Iterable[dict]:
    for fp in files:
        for r in read_jsonl(fp):
            if r.get("phase") != "play_trick":
                continue
            obs = r.get("obs")
            mask = r.get("mask")
            pi = r.get("pi")
            z = r.get("z")
            if obs is None or mask is None or pi is None or z is None:
                continue
            if len(mask) != 128 or len(pi) != 128:
                continue
            if not isinstance(z, int):
                continue
            gid = int(r.get("gameId", 0))
            stp = int(r.get("step", 0))
            seat = int(r.get("seat", 0))
            if split != "all":
                b = _split_bucket(gid, stp, seat)
                is_val = b < val_percent
                if split == "train" and is_val:
                    continue
                if split == "val" and not is_val:
                    continue
            yield r


def make_batches(files: List[str], batch_size: int, device: str, split: str, val_percent: int) -> Iterable[Batch]:
    buf_obs: List[List[float]] = []
    buf_mask: List[List[float]] = []
    buf_cf: List[List[List[float]]] = []
    buf_pi: List[List[float]] = []
    buf_z: List[float] = []
    buf_z01: List[float] = []

    for r in iter_records(files, split=split, val_percent=val_percent):
        obs = r["obs"]
        mask = r["mask"]
        cf = r.get("cand_feat")
        pi = r["pi"]
        z = int(r["z"])
        if cf is None:
            continue
        if len(cf) != 128:
            continue
        cf_filled: List[List[float]] = []
        for i in range(128):
            row = cf[i]
            if row is None:
                cf_filled.append([0.0] * 24)
                continue
            if len(row) != 24:
                cf_filled = []
                break
            cf_filled.append(row)
        if not cf_filled:
            continue
        buf_obs.append(obs)
        buf_mask.append(mask)
        buf_cf.append(cf_filled)
        buf_pi.append(pi)
        buf_z.append(float(z))
        buf_z01.append(float(z))
        if len(buf_obs) >= batch_size:
            yield Batch(
                obs=torch.tensor(buf_obs, dtype=torch.float32, device=device),
                mask=torch.tensor(buf_mask, dtype=torch.float32, device=device),
                cand_feat=torch.tensor(buf_cf, dtype=torch.float32, device=device),
                pi=torch.tensor(buf_pi, dtype=torch.float32, device=device),
                z=torch.tensor(buf_z, dtype=torch.float32, device=device),
                z01=torch.tensor(buf_z01, dtype=torch.float32, device=device),
            )
            buf_obs.clear()
            buf_mask.clear()
            buf_cf.clear()
            buf_pi.clear()
            buf_z.clear()
            buf_z01.clear()

    if buf_obs:
        yield Batch(
            obs=torch.tensor(buf_obs, dtype=torch.float32, device=device),
            mask=torch.tensor(buf_mask, dtype=torch.float32, device=device),
            cand_feat=torch.tensor(buf_cf, dtype=torch.float32, device=device),
            pi=torch.tensor(buf_pi, dtype=torch.float32, device=device),
            z=torch.tensor(buf_z, dtype=torch.float32, device=device),
            z01=torch.tensor(buf_z01, dtype=torch.float32, device=device),
        )


@torch.no_grad()
def eval_metrics(net: Net, files: List[str], batch_size: int, device: str, split: str, val_percent: int) -> dict:
    net.eval()
    ce_sum = 0.0
    bce_sum = 0.0
    n = 0
    top1 = 0
    v_acc = 0
    for batch in make_batches(files, batch_size, device, split=split, val_percent=val_percent):
        logits, v = net(batch.obs, batch.mask, batch.cand_feat)
        logp = F.log_softmax(logits, dim=-1)
        ce = -(batch.pi * logp).sum(dim=-1)
        ce_sum += float(ce.mean().cpu())
        bce = F.binary_cross_entropy_with_logits(v, batch.z01, reduction="mean")
        bce_sum += float(bce.cpu())

        pred_a = torch.argmax(logits, dim=-1)
        tgt_a = torch.argmax(batch.pi, dim=-1)
        top1 += int((pred_a == tgt_a).sum().cpu())

        v_hat = (torch.sigmoid(v) >= 0.5).to(batch.z01.dtype)
        v_acc += int((v_hat == batch.z01).sum().cpu())
        n += int(batch.obs.shape[0])

    if n == 0:
        return {"val_n": 0}
    return {
        "val_n": n,
        "val_policy_ce": ce_sum / max(1, math.ceil(n / batch_size)),
        "val_value_bce": bce_sum / max(1, math.ceil(n / batch_size)),
        "val_policy_top1": top1 / n,
        "val_value_acc": v_acc / n,
    }


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--data", nargs="+")
    ap.add_argument("--train_data", nargs="+")
    ap.add_argument("--val_data", nargs="+")
    ap.add_argument("--val_percent", type=int, default=5)
    ap.add_argument("--out", default="models/policy_value.pt")
    ap.add_argument("--onnx", default="models/policy_value.onnx")
    ap.add_argument("--epochs", type=int, default=1)
    ap.add_argument("--batch", type=int, default=256)
    ap.add_argument("--hidden", type=int, default=256)
    ap.add_argument("--cand_dim", type=int, default=24)
    ap.add_argument("--lr", type=float, default=1e-3)
    ap.add_argument("--lambda_v", type=float, default=0.25)
    ap.add_argument("--device", default="cpu")
    args = ap.parse_args()

    train_inputs = args.train_data if args.train_data else args.data
    if not train_inputs:
        raise SystemExit("missing --train_data (or --data)")
    train_files = iter_files(train_inputs)
    if not train_files:
        raise SystemExit("no train data files")

    val_files: List[str] = []
    explicit_val = False
    if args.val_data:
        val_files = iter_files(args.val_data)
        explicit_val = True
        if not val_files:
            raise SystemExit("no val data files")

    os.makedirs(os.path.dirname(args.out) or ".", exist_ok=True)
    os.makedirs(os.path.dirname(args.onnx) or ".", exist_ok=True)

    obs_dim = None
    for r in read_jsonl(train_files[0]):
        if r.get("phase") == "play_trick" and isinstance(r.get("obs"), list):
            obs_dim = len(r["obs"])
            break
    if obs_dim is None:
        raise SystemExit("cannot infer obs dim")

    net = Net(obs_dim=obs_dim, cand_dim=args.cand_dim, hidden=args.hidden).to(args.device)
    opt = torch.optim.Adam(net.parameters(), lr=args.lr)

    step = 0
    for ep in range(args.epochs):
        net.train()
        loss_pi_sum = 0.0
        loss_v_sum = 0.0
        n = 0
        split = "all" if explicit_val else "train"
        for batch in make_batches(train_files, args.batch, args.device, split=split, val_percent=args.val_percent):
            logits, v = net(batch.obs, batch.mask, batch.cand_feat)
            logp = F.log_softmax(logits, dim=-1)
            loss_pi = -(batch.pi * logp).sum(dim=-1).mean()
            loss_v = F.binary_cross_entropy_with_logits(v, batch.z01)
            loss = loss_pi + args.lambda_v * loss_v
            opt.zero_grad(set_to_none=True)
            loss.backward()
            torch.nn.utils.clip_grad_norm_(net.parameters(), 1.0)
            opt.step()

            loss_pi_sum += float(loss_pi.detach().cpu())
            loss_v_sum += float(loss_v.detach().cpu())
            n += 1
            step += 1
            if step % 50 == 0:
                print(
                    f"epoch={ep+1}/{args.epochs} step={step} loss_pi={loss_pi_sum/max(n,1):.4f} loss_v={loss_v_sum/max(n,1):.4f}",
                    flush=True,
                )

        print(
            f"epoch_end={ep+1}/{args.epochs} loss_pi={loss_pi_sum/max(n,1):.4f} loss_v={loss_v_sum/max(n,1):.4f}",
            flush=True,
        )
        if explicit_val:
            m = eval_metrics(net, val_files, args.batch, args.device, split="all", val_percent=0)
        else:
            m = eval_metrics(net, train_files, args.batch, args.device, split="val", val_percent=args.val_percent)
        if m.get("val_n", 0) > 0:
            print(
                f"val n={m['val_n']} policy_ce={m['val_policy_ce']:.4f} top1={m['val_policy_top1']:.3f} value_bce={m['val_value_bce']:.4f} value_acc={m['val_value_acc']:.3f}",
                flush=True,
            )

    torch.save({"obs_dim": obs_dim, "state_dict": net.state_dict()}, args.out)

    net.eval()
    dummy_obs = torch.zeros((1, obs_dim), dtype=torch.float32, device=args.device)
    dummy_mask = torch.ones((1, 128), dtype=torch.float32, device=args.device)
    dummy_cf = torch.zeros((1, 128, args.cand_dim), dtype=torch.float32, device=args.device)
    torch.onnx.export(
        net,
        (dummy_obs, dummy_mask, dummy_cf),
        args.onnx,
        input_names=["obs", "mask", "cand_feat"],
        output_names=["policy_logits", "value_logit"],
        dynamic_axes={
            "obs": {0: "batch"},
            "mask": {0: "batch"},
            "cand_feat": {0: "batch"},
            "policy_logits": {0: "batch"},
            "value_logit": {0: "batch"},
        },
        opset_version=17,
    )
    print(f"saved_pt={args.out} saved_onnx={args.onnx}", flush=True)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
