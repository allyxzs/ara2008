[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

# <img src="assets/logo.svg" width="42" alt="logo"> ARA 2008 — Robot Arm Safety Planner

> Dibuja la burbuja de seguridad antes de que el brazo se mueva.

## Qué hace

Planifica zonas de brazo robótico colaborativo: distancia de parada, radio de la burbuja de seguridad, energía de la carga y velocidad segura máxima para tu separación.

La burbuja crece con el alcance más la distancia de parada más 0,2 m de margen corporal. Reducir la velocidad a la mitad divide la energía de la carga entre cuatro: la velocidad es la palanca de seguridad más barata.

The web interface is fully trilingual (English by default, Português, Español) with a visible selector and saved preference.

## Entradas

| Campo | | Valor demo |
|---|---|---|
| `reach_m` | Alcance del brazo | 1.2 m |
| `speed_ms` | Velocidad de la herramienta | 0.8 m/s |
| `payload_kg` | Carga útil | 5 kg |
| `reaction_s` | Tiempo de reacción | 0.25 s |
| `brake_ms2` | Desaceleración de frenado | 4 m/s² |
| `separation_m` | Separación de la persona | 1.9 m |

## Métricas

| Métrica | | Resultado demo |
|---|---|---|
| `stopping_m` | Distancia de parada | 0.280 m |
| `bubble_m` | Radio de la burbuja | 1.68 m |
| `energy_j` | Energía cinética de la carga | 1.60 J |
| `safe_speed_ms` | Velocidad segura máxima | 1.24 m/s |
| `score` | Nota de seguridad | 63.6 /100 |

## Demo (determinista, sin conexión)

```console
$ ./bin/ara2008 demo
stopping_m: 0.280 m
bubble_m: 1.68 m
energy_j: 1.60 J
safe_speed_ms: 1.24 m/s
score: 63.6 /100
verdict: mid
```

## Captura de pantalla

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

Cero dependencias, solo biblioteca estándar. El servidor escucha solo en **127.0.0.1:20080**.

```console
./bin/ara2008 demo
./bin/ara2008 plan exemplo/cenario.json
./bin/ara2008 grafico assets/grafico.svg
./bin/ara2008 serve        # http://127.0.0.1:20080
./bin/ara2008 --version
```

## API JSON

- `GET /api/health` → `{"ok":true,"agente":"ara2008","porta":20080}`
- `GET /api/demo` → demo scenario result as JSON
- `POST /api/plan` → JSON body with the input fields above; missing fields use demo defaults, values are clamped to safe ranges

## Pruebas

`make check` ejecuta las pruebas (incluidas las comprobaciones trilingües EN/PT/ES), regenera el gráfico y lo compara byte a byte, y ejecuta la demo y el comando principal en el ejemplo.

## Privacidad

Local y privado: sin nube, sin telemetría, sin peticiones externas. Tu escenario nunca sale de esta máquina.

## Límites honestos

Ayuda de planificación. No sustituye una evaluación de riesgos ni normas como ISO 10218 / ISO/TS 15066.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
