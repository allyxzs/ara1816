# ARA 1816 · Time Zone Meeting Travel

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="72" alt="logo">

**Hora de casa, hora del viaje, hora de la llamada — en una sola banda.**

Interfaz trilingüe (inglés por defecto, portugués, español) con selector EN/PT/ES visible y preferencia guardada en `localStorage`.

## Qué hace

Conversor de husos para viajes y llamadas a casa: hora local en cada ciudad, cambio de día, quién está en horario laboral y la mejor hora base para reunir a todos.

## Demo (determinista, sin conexión, datos ficticios)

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

## Captura

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Cómo ejecutar

Requiere Go 1.22+. El servidor escucha solo en `127.0.0.1:18160` — sin cuenta, sin telemetría, sin red externa, cero dependencias (solo biblioteca estándar).

```console
./bin/ara1816 demo
./bin/ara1816 convert exemplo/fusos.json
./bin/ara1816 grafico assets/grafico.svg
./bin/ara1816 serve   # http://127.0.0.1:18160
make check
```

## API (solo local)

- `GET /api/health` → `{"ok":true,"agente":"ara1816","porta":18160}`
- `GET /api/demo` → deterministic demo result as JSON
- `POST /api/convert` → JSON body like `exemplo/fusos.json`, JSON result

## Pruebas

```console
make check
```

Core logic, the trilingual dictionaries (same key set in EN/PT/ES), the linked READMEs, the deterministic demo and the chart diff are all covered.

## Privacidad

Todo funciona en tu máquina. Las entradas se calculan en memoria y nunca se envían a ningún sitio; no hay cuenta, telemetría, CDN ni peticiones externas.

## Límites honestos

Límites honestos: los husos son números fijos que tú das — no se modela el horario de verano, así que verifica los husos actuales antes de agendar algo importante.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
