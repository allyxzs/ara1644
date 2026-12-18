# ARA 1644 — Treinador de Algarismos Significativos

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="ARA 1644 logo">

**Precisão que você defende, dígito a dígito.**

## O que faz

Um agente local, privado e sem dependências para significant figures and uncertainty coach. Roda só na sua máquina, explica seus números e nunca envia dados para lugar nenhum. Conte, arredonde e propague incerteza sem inventar precisão.

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Demonstração determinística

Entrada de exemplo (`exemplo/exemplo.json`):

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

Saída da demonstração (real, capturada do CLI):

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

## Como rodar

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

## Testes

```sh
make check
```

Tests cover the core logic, the three interface languages (same dictionary keys in EN/PT/ES, selector, saved preference) and that the three READMEs exist and link to each other. `make check` also diffs `assets/grafico.svg` against a fresh chart from the code.

## Privacidade

Binds only to `127.0.0.1:16440`. No external network, no CDN, no telemetry, no accounts. Your input stays in memory for the request.

## Limites honestos

Auxílio didático apenas: siga a convenção do seu laboratório ou disciplina para relatar incerteza. Scores are transparent heuristics documented in the code, not certified measurements. Demo data is fictional and fixed (reference date 2026-12-18).

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
