# ARA 2048 · Cuaderno de Evaluación de Modelos

[English](README.md) · [Português](README.pt-BR.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Cada modelo, una tarjeta honesta.**

Un agente ARA local-first. Se ejecuta solo en tu máquina, con cero dependencias y sin red externa.

## Qué hace

Evalúa modelos de IA lado a lado con tareas, métricas y registro de fallos: precisión, robustez, velocidad y eficiencia de coste producen una tarjeta comparable.

## Cómo funciona la puntuación

Cada elemento recibe 0–100 como media ponderada de sus cuatro métricas (las invertidas cuentan como `100 − valor`). Bandas: ≥80 excelente, ≥65 bueno, ≥50 atención, por debajo crítico. Toda métrica con valor efectivo bajo 40 se marca.

Precisión 40%, Robustez 25%, Velocidad 20%, Eficiencia de coste 15%.

## Demo (determinista, sin conexión)

`./bin/ara2048 demo` — fixed fictional data, same output every run:

| Modelos | Precisión | Robustez | Velocidad | Eficiencia de coste | Score | Band |
|---|---|---|---|---|---|---|
| Model Alpha | 91 | 84 | 72 | 63 | **81.3** | Excelente |
| Model Beta | 87 | 79 | 88 | 81 | **84.3** | Excelente |
| Model Gamma | 78 | 92 | 54 | 47 | **72.1** | Bueno |
| Model Delta | 84 | 71 | 95 | 90 | **83.9** | Excelente |
| Model Epsilon | 69 | 63 | 91 | 94 | **75.7** | Bueno |
| Model Zeta | 93 | 88 | 61 | 52 | **79.2** | Bueno |

## Captura de pantalla

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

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

## Pruebas

```sh
make check   # tests (incl. EN/PT/ES i18n) + deterministic chart diff + demo + example
```

## Privacidad

El servidor escucha solo en `127.0.0.1`. Sin cuenta, sin telemetría, sin CDN, sin solicitudes externas: tus entradas nunca salen de esta máquina.

## Límites honestos

Límites honestos: este cuaderno puntúa métricas que escribes; no ejecuta modelos ni benchmarks y no detecta conjuntos de prueba sesgados o filtrados. Los modelos de la demo son ficticios.

## Licencia

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
