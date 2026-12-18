[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

# <img src="assets/logo.svg" width="42" alt="logo"> ARA 2008 — Robot Arm Safety Planner

> Draw the safety bubble before the arm starts moving.

## What it does

Plans collaborative robot arm zones: stopping distance, safety bubble radius, payload energy and the maximum safe speed for your separation.

The bubble grows with reach plus stopping distance plus a 0.2 m body allowance. Halving speed quarters payload energy: speed is the cheapest safety lever.

The web interface is fully trilingual (English by default, Português, Español) with a visible selector and saved preference.

## Inputs

| Field | | Demo value |
|---|---|---|
| `reach_m` | Arm reach | 1.2 m |
| `speed_ms` | Tool speed | 0.8 m/s |
| `payload_kg` | Payload | 5 kg |
| `reaction_s` | Reaction time | 0.25 s |
| `brake_ms2` | Braking deceleration | 4 m/s² |
| `separation_m` | Human separation | 1.9 m |

## Metrics

| Metric | | Demo result |
|---|---|---|
| `stopping_m` | Stopping distance | 0.280 m |
| `bubble_m` | Safety bubble radius | 1.68 m |
| `energy_j` | Payload kinetic energy | 1.60 J |
| `safe_speed_ms` | Max safe speed | 1.24 m/s |
| `score` | Safety score | 63.6 /100 |

## Demo (deterministic, offline)

```console
$ ./bin/ara2008 demo
stopping_m: 0.280 m
bubble_m: 1.68 m
energy_j: 1.60 J
safe_speed_ms: 1.24 m/s
score: 63.6 /100
verdict: mid
```

## Screenshot

![print](assets/print.png)

## Chart

![grafico](assets/grafico.svg)

## Run it

Zero dependencies, standard library only. The server binds **127.0.0.1:20080** only.

```console
./bin/ara2008 demo
./bin/ara2008 plan exemplo/cenario.json
./bin/ara2008 grafico assets/grafico.svg
./bin/ara2008 serve        # http://127.0.0.1:20080
./bin/ara2008 --version
```

## JSON API

- `GET /api/health` → `{"ok":true,"agente":"ara2008","porta":20080}`
- `GET /api/demo` → demo scenario result as JSON
- `POST /api/plan` → JSON body with the input fields above; missing fields use demo defaults, values are clamped to safe ranges

## Tests

`make check` runs the test suite (including trilingual EN/PT/ES checks), regenerates the chart and diffs it byte for byte, and runs the demo plus the main command on the example.

## Privacy

Local and private: no cloud, no telemetry, no external requests. Your scenario never leaves this machine.

## Honest limits

Planning aid only. It does not replace a risk assessment or standards such as ISO 10218 / ISO/TS 15066.

## License

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
