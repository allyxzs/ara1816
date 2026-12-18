# ARA 1816 · Time Zone Meeting Travel

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="72" alt="logo">

**Hora de casa, hora da viagem, hora da ligação — numa faixa só.**

Interface trilíngue (inglês padrão, português, espanhol) com seletor EN/PT/ES visível e preferência salva em `localStorage`.

## O que faz

Conversor de fusos para viagens e ligações para casa: hora local em cada cidade, virada de dia, quem está em horário comercial e a melhor hora base para reunir todo mundo.

## Demo (determinística, offline, dados fictícios)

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

## Print

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Como rodar

Requer Go 1.22+. O servidor escuta só em `127.0.0.1:18160` — sem conta, sem telemetria, sem rede externa, zero dependências (só biblioteca padrão).

```console
./bin/ara1816 demo
./bin/ara1816 convert exemplo/fusos.json
./bin/ara1816 grafico assets/grafico.svg
./bin/ara1816 serve   # http://127.0.0.1:18160
make check
```

## API (só local)

- `GET /api/health` → `{"ok":true,"agente":"ara1816","porta":18160}`
- `GET /api/demo` → deterministic demo result as JSON
- `POST /api/convert` → JSON body like `exemplo/fusos.json`, JSON result

## Testes

```console
make check
```

Core logic, the trilingual dictionaries (same key set in EN/PT/ES), the linked READMEs, the deterministic demo and the chart diff are all covered.

## Privacidade

Tudo roda na sua máquina. As entradas são calculadas em memória e nunca enviadas a lugar nenhum; não há conta, telemetria, CDN nem requisição externa.

## Limites honestos

Limites honestos: os fusos são números fixos que você fornece — horário de verão não é modelado, então confira os fusos atuais antes de marcar algo importante.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
