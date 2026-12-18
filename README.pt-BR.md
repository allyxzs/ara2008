[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

# <img src="assets/logo.svg" width="42" alt="logo"> ARA 2008 — Robot Arm Safety Planner

> Desenhe a bolha de segurança antes de o braço se mover.

## O que faz

Planeja zonas de braço robótico colaborativo: distância de parada, raio da bolha de segurança, energia da carga e velocidade segura máxima para a sua separação.

A bolha cresce com o alcance mais a distância de parada mais 0,2 m de folga corporal. Reduzir a velocidade à metade divide a energia da carga por quatro: velocidade é a alavanca de segurança mais barata.

The web interface is fully trilingual (English by default, Português, Español) with a visible selector and saved preference.

## Entradas

| Campo | | Valor demo |
|---|---|---|
| `reach_m` | Alcance do braço | 1.2 m |
| `speed_ms` | Velocidade da ferramenta | 0.8 m/s |
| `payload_kg` | Carga útil | 5 kg |
| `reaction_s` | Tempo de reação | 0.25 s |
| `brake_ms2` | Desaceleração de frenagem | 4 m/s² |
| `separation_m` | Separação da pessoa | 1.9 m |

## Métricas

| Métrica | | Resultado demo |
|---|---|---|
| `stopping_m` | Distância de parada | 0.280 m |
| `bubble_m` | Raio da bolha de segurança | 1.68 m |
| `energy_j` | Energia cinética da carga | 1.60 J |
| `safe_speed_ms` | Velocidade segura máxima | 1.24 m/s |
| `score` | Nota de segurança | 63.6 /100 |

## Demo (determinística, offline)

```console
$ ./bin/ara2008 demo
stopping_m: 0.280 m
bubble_m: 1.68 m
energy_j: 1.60 J
safe_speed_ms: 1.24 m/s
score: 63.6 /100
verdict: mid
```

## Print da interface

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Como rodar

Zero dependências, só biblioteca padrão. O servidor escuta só em **127.0.0.1:20080**.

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

## Testes

`make check` roda os testes (incluindo as conferências trilíngues EN/PT/ES), regenera o gráfico e compara byte a byte, e executa a demo e o comando principal no exemplo.

## Privacidade

Local e privado: sem nuvem, sem telemetria, sem requisições externas. Seu cenário nunca sai desta máquina.

## Limites honestos

Auxílio de planejamento. Não substitui avaliação de risco nem normas como ISO 10218 / ISO/TS 15066.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
