# ARA 2048 · Model Evaluation Notebook

[Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Every model, one honest scorecard.**

A local-first ARA agent. It runs only on your machine, with zero dependencies and no external network.

## What it does

Evaluate AI models side by side with tasks, metrics and a failure log: accuracy, robustness, speed and cost efficiency produce a comparable scorecard.

## How scoring works

Each item is scored 0–100 as a weighted mean of its four metrics (inverted metrics count as `100 − value`). Bands: ≥80 excellent, ≥65 good, ≥50 watch, below that critical. Any metric whose effective value is under 40 is flagged.

Accuracy 40%, Robustness 25%, Speed 20%, Cost efficiency 15%.

## Demo (deterministic, offline)

`./bin/ara2048 demo` — fixed fictional data, same output every run:

| Models | Accuracy | Robustness | Speed | Cost efficiency | Score | Band |
|---|---|---|---|---|---|---|
| Model Alpha | 91 | 84 | 72 | 63 | **81.3** | Excellent |
| Model Beta | 87 | 79 | 88 | 81 | **84.3** | Excellent |
| Model Gamma | 78 | 92 | 54 | 47 | **72.1** | Good |
| Model Delta | 84 | 71 | 95 | 90 | **83.9** | Excellent |
| Model Epsilon | 69 | 63 | 91 | 94 | **75.7** | Good |
| Model Zeta | 93 | 88 | 61 | 52 | **79.2** | Good |

## Screenshot

![print](assets/print.png)

## Chart

![grafico](assets/grafico.svg)

## Run it

```sh
./bin/ara2048 demo
./bin/ara2048 evaluate exemplo/items.json
./bin/ara2048 grafico assets/grafico.svg
./bin/ara2048 serve          # http://127.0.0.1:20480
./bin/ara2048 --version
```

The web interface is trilingual (EN/PT/ES) with a visible selector; English is
the default and your choice is saved in `localStorage`.

## API

- `GET /api/health` → `{"ok":true,"agente":"ara2048","porta":20480}`
- `GET /api/demo` → scored demo items as JSON
- `POST /api/evaluate` with `{"items":[{"name":"…", …metrics 0–100}]}` → scored result

## Tests

```sh
make check   # tests (incl. EN/PT/ES i18n) + deterministic chart diff + demo + example
```

## Privacy

The server binds only to `127.0.0.1`. No account, no telemetry, no CDN, no external requests: your inputs never leave this machine.

## Honest limits

Honest limits: this notebook scores metrics you enter; it does not run models or benchmarks and cannot detect biased or leaked test sets. Demo models are fictional.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
