import argparse
import random
import sys
import time


def main() -> int:
    p = argparse.ArgumentParser()
    p.add_argument("--steps", type=int, default=200)
    p.add_argument("--interval", type=float, default=0.1)
    args = p.parse_args()

    steps = max(1, int(args.steps))
    interval = max(0.01, float(args.interval))

    loss = 1.5
    for i in range(1, steps + 1):
        loss = max(0.02, loss * (0.995 + random.random() * 0.003))
        if i % 10 == 0 or i == 1 or i == steps:
            print(f"step={i}/{steps} loss={loss:.4f}")
            sys.stdout.flush()
        time.sleep(interval)
    print("done")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

