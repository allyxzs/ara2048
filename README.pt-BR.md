# ARA 2048 · Caderno de Avaliação de Modelos

[English](README.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Cada modelo, um placar honesto.**

Um agente ARA local-first. Roda só na sua máquina, com zero dependências e sem rede externa.

## O que faz

Avalie modelos de IA lado a lado com tarefas, métricas e registro de falhas: precisão, robustez, velocidade e eficiência de custo geram um placar comparável.

## Como funciona a pontuação

Cada item recebe 0–100 como média ponderada das quatro métricas (métricas invertidas contam como `100 − valor`). Faixas: ≥80 excelente, ≥65 bom, ≥50 atenção, abaixo disso crítico. Qualquer métrica com valor efetivo abaixo de 40 é sinalizada.

Precisão 40%, Robustez 25%, Velocidade 20%, Eficiência de custo 15%.

## Demo (determinística, offline)

`./bin/ara2048 demo` — fixed fictional data, same output every run:

| Modelos | Precisão | Robustez | Velocidade | Eficiência de custo | Score | Band |
|---|---|---|---|---|---|---|
| Model Alpha | 91 | 84 | 72 | 63 | **81.3** | Excelente |
| Model Beta | 87 | 79 | 88 | 81 | **84.3** | Excelente |
| Model Gamma | 78 | 92 | 54 | 47 | **72.1** | Bom |
| Model Delta | 84 | 71 | 95 | 90 | **83.9** | Excelente |
| Model Epsilon | 69 | 63 | 91 | 94 | **75.7** | Bom |
| Model Zeta | 93 | 88 | 61 | 52 | **79.2** | Bom |

## Print da interface

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Como rodar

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

## Testes

```sh
make check   # tests (incl. EN/PT/ES i18n) + deterministic chart diff + demo + example
```

## Privacidade

O servidor escuta só em `127.0.0.1`. Sem conta, sem telemetria, sem CDN, sem requisições externas: suas entradas nunca saem desta máquina.

## Limites honestos

Limites honestos: este caderno pontua métricas que você digita; não executa modelos nem benchmarks e não detecta conjuntos de teste enviesados ou vazados. Os modelos da demo são fictícios.

## Licença

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
