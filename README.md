# ARA 1696 · Laboratory Notebook Keeper

[Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

> Dated observations, results and next steps — nothing lost between benches.

## What it does

Dated lab notebook with observations and next steps — bound lab notebook spread, dark premium glass UI with its own palette (`#22d3ee`), built in Go with the standard library only, zero dependencies. Open the local page, switch EN/PT/ES (your choice is saved), search/filter the cards, edit the JSON and run the analysis. Everything works offline.

## Demo output (offline, fixed data)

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

## Screenshot

![print](assets/print.png)

## Chart

![grafico](assets/grafico.svg)

## Run it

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

## Tests

`make test` / `make check` — core logic, API handler, trilingual dictionaries with identical EN/PT/ES keys, README links, and a byte-for-byte chart diff.

## Privacy

Local-first: binds only `127.0.0.1:16960`, no cloud, no CDN, no telemetry, no external calls. Your data never leaves your machine.

## Honest limits

A completeness check for your notes; it does not validate the science or replace institutional records.

MIT © 2026 allyxzs
