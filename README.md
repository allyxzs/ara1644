# ARA 1644 — Significant Figures Coach

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="ARA 1644 logo">

**Precision you can defend, digit by digit.**

## What it does

A local, private, zero-dependency agent for significant figures and uncertainty coach. It runs only on your machine, explains its numbers, and never sends data anywhere. Count, round and propagate uncertainty without inventing precision.

![print](assets/print.png)

## Chart

![grafico](assets/grafico.svg)

## Deterministic demo

Example input (`exemplo/exemplo.json`):

```json
{
  "measurements": [
    "12.30",
    "0.00450",
    "1.20e3",
    "7.0"
  ],
  "operation": "multiply"
}
```

Demo output (real, captured from the CLI):

```text
ARA 1644 Significant Figures Coach — score 76/100 (ok)
  measurements: 4
  minSigFigs: 2
  product: 460
  relativeUncertaintyPct: 0.835
  12.30 -> 4 sig. figs, uncertainty ±0.005
  0.00450 -> 3 sig. figs, uncertainty ±5e-06
  1.20e3 -> 3 sig. figs, uncertainty ±5
  7.0 -> 2 sig. figs, uncertainty ±0.05
  Product = 460 (limited by the 2-sig.-fig. measurement)
  Relative uncertainty ≈ 0.835%
```

## Run it

```sh
./bin/ara1644 demo
./bin/ara1644 coach exemplo/exemplo.json
./bin/ara1644 grafico assets/grafico.svg
./bin/ara1644 serve   # http://127.0.0.1:16440
```

The web interface is complete in English, Portuguese and Spanish (EN/PT/ES selector, saved preference, English by default). Go standard library only.

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1644","porta":16440}`
- `GET /api/demo` → demo input + result
- `POST /api/coach` → JSON input, JSON result (score, verdict, metrics)

## Tests

```sh
make check
```

Tests cover the core logic, the three interface languages (same dictionary keys in EN/PT/ES, selector, saved preference) and that the three READMEs exist and link to each other. `make check` also diffs `assets/grafico.svg` against a fresh chart from the code.

## Privacy

Binds only to `127.0.0.1:16440`. No external network, no CDN, no telemetry, no accounts. Your input stays in memory for the request.

## Honest limits

Teaching aid only: follow your lab or course convention for reporting uncertainty. Scores are transparent heuristics documented in the code, not certified measurements. Demo data is fictional and fixed (reference date 2026-12-18).

## License

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
