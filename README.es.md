# ARA 1696 · Guardián del Cuaderno de Laboratorio

[English](README.md) · [Português](README.pt-BR.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

> Observaciones fechadas, resultados y próximos pasos — nada se pierde entre mesas.

## Qué hace

Cuaderno de laboratorio fechado con observaciones y próximos pasos — cuaderno de laboratorio abierto, dark premium glass UI with its own palette (`#22d3ee`), built in Go with the standard library only, zero dependencies. Abre la página local, cambia EN/PT/ES (la elección se guarda), busca/filtra las tarjetas, edita el JSON y ejecuta el análisis. Todo funciona sin conexión.

## Salida de la demo (sin conexión, datos fijos)

```json
{
  "total": 4,
  "average_score": 95.8,
  "top": "Buffer titration",
  "categories": {
    "Complete": 2,
    "Needs next step": 1,
    "Overdue next step": 1
  },
  "items": [
    {
      "name": "Buffer titration",
      "category": "Overdue next step",
      "detail": "2026-12-10 · pH drifted after 20 min → 7.42 ± 0.03 · next: Repeat with fresh buffer (due 2026-12-16)",
      "score": 100,
      "date": "2026-12-10",
      "due": "2026-12-16",
      "overdue": true
    },
    {
      "name": "Crystal growth",
      "category": "Complete",
      "detail": "2026-12-12 · Needles formed at 4 °C → Yield 61% · next: Photograph and weigh (due 2026-12-20)",
      "score": 100,
      "date": "2026-12-12",
      "due": "2026-12-20",
      "overdue": false
    }
  ],
  "overdue_count": 1,
  "complete_count": 3,
  "reference_date": "2026-12-18"
}
```

## Captura de la interfaz

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```sh
./bin/ara1696 demo
./bin/ara1696 review exemplo/entries.json
./bin/ara1696 grafico assets/grafico.svg
./bin/ara1696 serve   # http://127.0.0.1:16960
make check
```

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1696","porta":16960}`
- `GET /api/demo` → deterministic offline demo summary
- `POST /api/review` → JSON body like `exemplo/entries.json`

## Pruebas

`make test` / `make check` — core logic, API handler, trilingual dictionaries with identical EN/PT/ES keys, README links, and a byte-for-byte chart diff.

## Privacidad

Local-first: binds only `127.0.0.1:16960`, no cloud, no CDN, no telemetry, no external calls. Your data never leaves your machine.

## Límites honestos

Una revisión de completitud de las notas; no valida la ciencia ni reemplaza registros institucionales.

MIT © 2026 allyxzs
