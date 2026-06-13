#!/usr/bin/env python3
"""Vector-space consistency gate for the embedding migration (path A1).

Before pointing production EMBEDDING_URL at a NEW embedding endpoint (e.g. an
Aliyun GPU ECS running the same BGE-M3 + TEI), we MUST prove the new endpoint
produces vectors in the SAME space as the ones already stored in
materials.embedding. Otherwise the ~16% existing vectors (built by the local
BGE-M3) and the freshly backfilled ones would live in incompatible spaces and
silently poison the HNSW cosine retrieval.

This script reconstructs, for a sample of ALREADY-EMBEDDED parent rows, the
exact text that produced the stored vector --
    parentText = title + "\\n" + description + "\\n" + content[:6000 runes]
(mirrors nailforge.embedMaterial / backfill.backfillOne, parentEmbedContentCap
= 6000) -- re-embeds it through the candidate cloud endpoint, and compares the
cloud vector against the STORED vector by cosine similarity. Cosine ~ 1.0 over
the whole sample = same model, same pooling, same normalize => safe to mix and
to backfill the remaining rows with the cloud endpoint.

Stdlib only (urllib/json/math) -- runs on the dev machine, the prod host, or
anywhere with Python 3 and outbound HTTPS to the endpoint. No DB driver needed:
feed it a sample JSON exported with psql (see --help / runbook).

Sample export (run on the prod host):
    docker exec deploy-postgres-1 psql -U postgres -d forge_db -t -A -c "
      SELECT json_agg(r) FROM (
        SELECT id, title, description, content, embedding::text AS embedding
        FROM materials
        WHERE parent_id IS NULL AND embedding IS NOT NULL
        ORDER BY random() LIMIT 200) r" > sample.json

Then:
    python3 scripts/embed_consistency_check.py \\
        --sample sample.json --cloud-url http://<aliyun-gpu>:8080 \\
        [--auth-token <tok>] [--reference-url http://127.0.0.1:8089]

Exit code 0 = PASS (safe to switch/backfill), 1 = FAIL (do NOT switch).
"""
from __future__ import annotations

import argparse
import json
import math
import sys
import urllib.error
import urllib.request

PARENT_CONTENT_CAP = 6000  # runes; nailforge parentEmbedContentCap


def parent_text(row: dict) -> str:
    title = row.get("title") or ""
    desc = row.get("description") or ""
    content = row.get("content") or ""
    return title + "\n" + desc + "\n" + content[:PARENT_CONTENT_CAP]


def parse_vector(v) -> list[float]:
    """Accept a JSON list, or a pgvector text literal '[0.1,0.2,...]'."""
    if isinstance(v, list):
        return [float(x) for x in v]
    if isinstance(v, str):
        s = v.strip().lstrip("[").rstrip("]")
        if not s:
            return []
        return [float(x) for x in s.split(",")]
    raise ValueError(f"unrecognized vector type: {type(v)}")


def embed(base_url: str, texts: list[str], token: str | None, timeout: float) -> list[list[float]]:
    """POST {"inputs": texts} to <base>/embed; tolerate TEI-native and a few
    common wrapper shapes. Retries twice on network/5xx with linear backoff."""
    url = base_url.rstrip("/") + "/embed"
    body = json.dumps({"inputs": texts}).encode()
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = token if token.lower().startswith("bearer") else f"Bearer {token}"
    last = None
    for attempt in range(3):
        try:
            req = urllib.request.Request(url, data=body, headers=headers, method="POST")
            with urllib.request.urlopen(req, timeout=timeout) as resp:
                payload = json.loads(resp.read().decode())
            return _coerce_vectors(payload)
        except (urllib.error.URLError, TimeoutError, ValueError) as exc:
            last = exc
            if attempt < 2:
                import time
                time.sleep(0.5 * (attempt + 1))
    raise SystemExit(f"FATAL: embed call to {url} failed after retries: {last}")


def _coerce_vectors(payload) -> list[list[float]]:
    # TEI native: [[...], [...]]
    if isinstance(payload, list) and payload and isinstance(payload[0], list):
        return [[float(x) for x in v] for v in payload]
    # OpenAI-compatible: {"data":[{"embedding":[...]}]}
    if isinstance(payload, dict) and isinstance(payload.get("data"), list):
        return [[float(x) for x in d["embedding"]] for d in payload["data"]]
    # {"embeddings":[[...]]}
    if isinstance(payload, dict) and isinstance(payload.get("embeddings"), list):
        return [[float(x) for x in v] for v in payload["embeddings"]]
    raise ValueError(f"unrecognized embed response shape: {str(payload)[:120]}")


def cosine(a: list[float], b: list[float]) -> float:
    if len(a) != len(b):
        raise ValueError(f"dim mismatch {len(a)} vs {len(b)}")
    dot = sum(x * y for x, y in zip(a, b))
    na = math.sqrt(sum(x * x for x in a))
    nb = math.sqrt(sum(y * y for y in b))
    if na == 0 or nb == 0:
        return 0.0
    return dot / (na * nb)


def percentile(sorted_vals: list[float], pct: float) -> float:
    if not sorted_vals:
        return 0.0
    k = max(0, min(len(sorted_vals) - 1, int(round((pct / 100.0) * (len(sorted_vals) - 1)))))
    return sorted_vals[k]


def batched(seq, n):
    for i in range(0, len(seq), n):
        yield seq[i:i + n]


def report(name: str, cosines: list[float], threshold: float) -> bool:
    cosines_sorted = sorted(cosines)
    mn = cosines_sorted[0]
    mean = sum(cosines) / len(cosines)
    p1 = percentile(cosines_sorted, 1)
    p5 = percentile(cosines_sorted, 5)
    below = sum(1 for c in cosines if c < threshold)
    ok = below == 0 and mn >= threshold
    print(f"\n[{name}] n={len(cosines)} threshold={threshold}")
    print(f"  cosine  min={mn:.6f}  p1={p1:.6f}  p5={p5:.6f}  mean={mean:.6f}  max={cosines_sorted[-1]:.6f}")
    print(f"  below threshold: {below}/{len(cosines)}  ->  {'PASS' if ok else 'FAIL'}")
    return ok


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--sample", required=True, help="JSON file: [{id,title,description,content,embedding}]")
    ap.add_argument("--cloud-url", required=True, help="candidate endpoint base (we POST <base>/embed)")
    ap.add_argument("--auth-token", default=None, help="optional bearer token for the cloud endpoint")
    ap.add_argument("--reference-url", default=None,
                    help="optional 2nd endpoint (e.g. local BGE-M3 http://127.0.0.1:8089) for cloud-vs-reference cosine")
    ap.add_argument("--dim", type=int, default=1024, help="expected vector dim (must match vector(N) column)")
    ap.add_argument("--threshold", type=float, default=0.999,
                    help="min acceptable cosine vs stored vectors (default 0.999)")
    ap.add_argument("--batch", type=int, default=32, help="texts per /embed request")
    ap.add_argument("--timeout", type=float, default=120.0, help="per-request timeout seconds")
    args = ap.parse_args()

    raw = json.load(open(args.sample))
    if isinstance(raw, dict):  # tolerate {"rows":[...]} or psql wrapping
        raw = raw.get("rows") or raw.get("json_agg") or next(iter(raw.values()))
    rows = [r for r in raw if r.get("embedding")]
    if not rows:
        print("FATAL: sample is empty or has no embedding column", file=sys.stderr)
        return 1
    print(f"loaded {len(rows)} embedded sample rows from {args.sample}")

    texts = [parent_text(r) for r in rows]
    stored = [parse_vector(r["embedding"]) for r in rows]

    # dim gate
    bad_dim = [i for i, v in enumerate(stored) if len(v) != args.dim]
    if bad_dim:
        print(f"FATAL: {len(bad_dim)} stored vectors have dim != {args.dim} (first id={rows[bad_dim[0]]['id']})",
              file=sys.stderr)
        return 1

    # embed sample through the candidate cloud endpoint
    cloud: list[list[float]] = []
    for chunk in batched(texts, args.batch):
        cloud.extend(embed(args.cloud_url, chunk, args.auth_token, args.timeout))
    if len(cloud) != len(texts):
        print(f"FATAL: cloud returned {len(cloud)} vectors for {len(texts)} texts", file=sys.stderr)
        return 1
    cloud_bad_dim = [i for i, v in enumerate(cloud) if len(v) != args.dim]
    if cloud_bad_dim:
        print(f"FATAL: cloud endpoint returned dim {len(cloud[cloud_bad_dim[0]])} != {args.dim}", file=sys.stderr)
        return 1

    cloud_vs_stored = [cosine(cloud[i], stored[i]) for i in range(len(texts))]
    ok = report("cloud vs STORED db vectors", cloud_vs_stored, args.threshold)

    if args.reference_url:
        ref: list[list[float]] = []
        for chunk in batched(texts, args.batch):
            ref.extend(embed(args.reference_url, chunk, None, args.timeout))
        cloud_vs_ref = [cosine(cloud[i], ref[i]) for i in range(len(texts))]
        ok = report("cloud vs REFERENCE endpoint", cloud_vs_ref, args.threshold) and ok

    verdict = "PASS - same vector space, safe to mix/backfill/switch" if ok \
        else "FAIL - vector space differs, DO NOT switch EMBEDDING_URL or backfill"
    print(f"\n==== {verdict} ====")
    return 0 if ok else 1


if __name__ == "__main__":
    raise SystemExit(main())
