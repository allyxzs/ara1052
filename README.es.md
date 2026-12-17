<p align="center"><img src="assets/demo.gif" alt="ARA 1052 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1052 logo" width="120"></p>

# ARA 1052 — Atlas de Residuos

**¿Adónde va? Puntos de recolección por barrio, distancia y capacidad libre — mapeados solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1052/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1052 mapea datos y lugares de residuos: a partir de los puntos de recolección que describes (barrio, tipo, x/y esquemático en km, capacidad y toneladas usadas) calcula la distancia en línea recta desde tu origen, el porcentaje de ocupación y el estado (tiene espacio / concurrido / lleno), ordena del más cercano al más lejano y encuentra el punto más cercano de cada tipo.

- Mapa esquemático oscuro con píldoras de filtro por tipo y puntos clicables
- Distancia, ocupación % y capacidad libre por punto; llenos señalados
- Reciclaje / compostaje / peligrosos / reutilización más cercanos de un vistazo
- Interfaz trilingüe EN (por defecto) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1052](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Solo biblioteca estándar. (Go, solo biblioteca estándar)

```bash
./bin/ara1052 demo
./bin/ara1052 atlas exemplo/pontos.json
./bin/ara1052 grafico assets/grafico.svg
./bin/ara1052 serve   # http://127.0.0.1:10520
make check
```

## Demo determinista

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

## Ejemplo de entrada

Consulta [`exemplo/`](exemplo/) — datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | {"ok":true,"agente":"ara1052","porta":10520} |
| GET | `/api/demo` | atlas de la demo determinista |
| POST | `/api/atlas` | mapea {"origin":{...},"points":[...]} |

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Funciona solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Mapa esquemático a partir de coordenadas y capacidades que aportas — **no** es un mapa de calles, sin tráfico en vivo y sin registro oficial. Distancias en línea recta. Confirma horarios y materiales aceptados con el operador antes de ir; no sustituye la información oficial del municipio.

## Licencia

MIT © 2026 allyxzs. Consulta [LICENSE](LICENSE).
