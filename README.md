# ARA 1816 · Time Zone Meeting Travel

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="72" alt="logo">

**Home time, trip time, call time — on one band.**

Trilingual interface (English default, Português, Español) with a visible EN/PT/ES selector and the preference saved in `localStorage`.

## What it does

Time zone converter for trips and calls home: local hour in every city, day shift, who is inside working hours, and the best base hour to gather everyone.

## Demo (deterministic, offline, fictional data)

```console
$ ./bin/ara1816 demo
{
  "baseOffset": -3,
  "hour": 10,
  "cities": [
    {
      "name": "Sao Paulo",
      "offset": -3,
      "localHour": 10,
      "dayShift": "sameDay",
      "band": "working",
      "working": true
    },
    {
      "name": "New York",
      "offset": -4,
      "localHour": 9,
      "dayShift": "sameDay",
      "band": "working",
      "working": true
    },
    {
      "name": "Lisbon",
      "offset": 1,
      "localHour": 14,
      "dayShift": "sameDay",
      "band": "working",
      "working": true
    },
    {
      "name": "Tokyo",
      "offset": 9,
      "localHour": 22,
      "dayShift": "sameDay",
      "band": "awake",
      "working": false
    }
  ],
  "workingCount": 3,
  "bestHour": 10,
  "bestWorking": 3,
  "verdict": "some",
  "recommendations": [
    "best",
    "dst"
  ]
}
```

## Screenshot

![print](assets/print.png)

## Chart

![grafico](assets/grafico.svg)

## How to run

Requires Go 1.22+. The server binds only to `127.0.0.1:18160` — no account, no telemetry, no external network, zero dependencies (standard library only).

```console
./bin/ara1816 demo
./bin/ara1816 convert exemplo/fusos.json
./bin/ara1816 grafico assets/grafico.svg
./bin/ara1816 serve   # http://127.0.0.1:18160
make check
```

## API (local only)

- `GET /api/health` → `{"ok":true,"agente":"ara1816","porta":18160}`
- `GET /api/demo` → deterministic demo result as JSON
- `POST /api/convert` → JSON body like `exemplo/fusos.json`, JSON result

## Tests

```console
make check
```

Core logic, the trilingual dictionaries (same key set in EN/PT/ES), the linked READMEs, the deterministic demo and the chart diff are all covered.

## Privacy

Everything runs on your machine. Inputs are computed in memory and never sent anywhere; there is no account, telemetry, CDN or external request.

## Honest limits

Honest limits: offsets are fixed numbers you provide — daylight saving time is not modelled, so check current offsets before booking anything that matters.

## License

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
