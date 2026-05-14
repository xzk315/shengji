"""
HTTP ONNX 推理服务
用法: python infer_server.py --model models/policy_value.onnx --port 9000
接口:
  POST /predict  {"obs": [...], "mask": [...], "cand_feat": [[...], ...], "phase": "play_trick"}
  返回: {"logits": [...], "value_logit": 0.5}
"""
import argparse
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


@app.get("/health")
async def health():
    return {"status": "ok"}


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--model", default="models/policy_value.onnx")
    ap.add_argument("--port", type=int, default=9000)
    ap.add_argument("--host", default="0.0.0.0")
    args = ap.parse_args()
    global session
    session = ort.InferenceSession(args.model)
    print(f"model loaded from {args.model}, listening on {args.host}:{args.port}")
    uvicorn.run(app, host=args.host, port=args.port)


if __name__ == "__main__":
    main()
