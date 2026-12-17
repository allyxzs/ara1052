<p align="center"><img src="assets/demo.gif" alt="ARA 1052 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1052 logo" width="120"></p>

# ARA 1052 — Atlas de Resíduos

**Para onde vai? Pontos de coleta por bairro, distância e capacidade livre — mapeados só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1052/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1052 mapeia dados e lugares de resíduos: a partir dos pontos de coleta que você descreve (bairro, tipo, x/y esquemático em km, capacidade e toneladas usadas) ele calcula a distância em linha reta da sua origem, o percentual de ocupação e o estado (tem vaga / movimentado / lotado), ordena do mais perto ao mais longe e acha o ponto mais próximo de cada tipo.

- Mapa esquemático escuro com pílulas de filtro por tipo e pontos clicáveis
- Distância, ocupação % e capacidade livre por ponto; lotados sinalizados
- Reciclagem / compostagem / perigosos / reuso mais próximos num relance
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo offline determinística, gráfico SVG do próprio código

## Interface

![ARA 1052](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão. (Go, só biblioteca padrão)

```bash
./bin/ara1052 demo
./bin/ara1052 atlas exemplo/pontos.json
./bin/ara1052 grafico assets/grafico.svg
./bin/ara1052 serve   # http://127.0.0.1:10520
make check
```

## Demo determinística

```text
ARA 1052 — Waste Atlas (demo, 2026-12-17)
- Central Recycling        Downtown     recycling   1.44 km  fill  62.5%  ok    free 15.0 t
- Reuse Warehouse          Old Market   reuse       2.20 km  fill  48.0%  ok    free 13.0 t
- Riverside Compost        Riverside    compost     2.88 km  fill  38.9%  ok    free 11.0 t
- Garden Compost           Botanical    compost     3.23 km  fill  98.3%  full  free 0.2 t
- East Recycling           East Hills   recycling   4.65 km  fill  85.7%  busy  free 5.0 t
- South Reuse Hub          South Fields reuse       4.80 km  fill  25.0%  ok    free 15.0 t
- North Hazardous Depot    North Gate   hazardous   5.66 km  fill  96.0%  full  free 0.4 t
nearest compost    Riverside Compost (2.88 km)
nearest hazardous  North Hazardous Depot (5.66 km)
nearest recycling  Central Recycling (1.44 km)
nearest reuse      Reuse Warehouse (2.20 km)
7 points · mean 3.55 km · 59.6 t free · 2 full
```

## Exemplo de entrada

Veja [`exemplo/`](exemplo/) — dados fictícios e fixos (data de referência 2026-12-17), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | {"ok":true,"agente":"ara1052","porta":10520} |
| GET | `/api/demo` | atlas da demo determinística |
| POST | `/api/atlas` | mapeia {"origin":{...},"points":[...]} |

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Mapa esquemático a partir de coordenadas e capacidades que você fornece — **não** é mapa de ruas, sem trânsito ao vivo e sem cadastro oficial. Distâncias em linha reta. Confirme horários e materiais aceitos com o operador antes de ir; não substitui a informação oficial do município.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
