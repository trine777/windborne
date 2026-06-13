#!/usr/bin/env python3
"""Dev-machine embedding server for scripts/… embed-backfill (TEI-compatible).

Serves BGE-M3 dense vectors on POST /embed {"inputs": [texts]} -> [[f32…]],
matching the production TEI contract (normalized vectors, 1024-dim), so the
Go embedclient talks to it unchanged. Runs on Apple Silicon via MPS.

Usage:
    python3 scripts/embed_backfill_server.py [--port 8089] [--device mps]

Pair with:  ssh -N -R 8089:127.0.0.1:8089 ops@<prod-host>
"""
import argparse
import json
import sys
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--port", type=int, default=8089)
    ap.add_argument("--device", default="mps")
    ap.add_argument("--model", default="BAAI/bge-m3")
    ap.add_argument("--fp16", action="store_true",
                    help="halve weights (≈2x MPS throughput, <1e-3 cosine drift vs fp32)")
    args = ap.parse_args()

    from sentence_transformers import SentenceTransformer

    print(f"loading {args.model} on {args.device} fp16={args.fp16} …", flush=True)
    model = SentenceTransformer(args.model, device=args.device)
    if args.fp16:
        model = model.half()
    lock = threading.Lock()  # serialize encode calls on the single MPS device
    print("ready", flush=True)

    class Handler(BaseHTTPRequestHandler):
        def do_POST(self):  # noqa: N802
            if self.path.rstrip("/") != "/embed":
                self.send_error(404)
                return
            try:
                body = self.rfile.read(int(self.headers.get("Content-Length", 0)))
                texts = json.loads(body)["inputs"]
                assert isinstance(texts, list) and texts
            except Exception:
                self.send_error(400, "expected {\"inputs\": [texts]}")
                return
            try:
                with lock:
                    vecs = model.encode(texts, normalize_embeddings=True,
                                        batch_size=32, show_progress_bar=False)
                payload = json.dumps([[round(float(x), 7) for x in v] for v in vecs]).encode()
            except Exception as exc:  # surface as 500 -> client retries
                self.send_error(500, str(exc)[:200])
                return
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(payload)))
            self.end_headers()
            self.wfile.write(payload)

        def log_message(self, *_):  # keep stdout to progress lines only
            pass

    srv = ThreadingHTTPServer(("127.0.0.1", args.port), Handler)
    print(f"serving on 127.0.0.1:{args.port}", flush=True)
    try:
        srv.serve_forever()
    except KeyboardInterrupt:
        sys.exit(0)


if __name__ == "__main__":
    main()
