<p align="center"><img src="assets/demo.gif" alt="ARA 1308 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1308 logo" width="120"></p>

# ARA 1308 — Explorador del Patrimonio Cultural

**Piezas de patrimonio como una constelación: el material, el lugar, el período y los temas compartidos dibujan las líneas — piezas centrales, estrellas solitarias y pares curiosos a través de los siglos.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1308/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1308 explora conexiones entre piezas de patrimonio cultural que describes (id, título, período, lugar, material, temas/tags). Construye un grafo ponderado — material 3, lugar 3, período 2, cada tema compartido 2 — e informa:

- **Piezas centrales (hubs)**: las estrellas más conectadas de la constelación (grado y grado ponderado)
- **Piezas aisladas**: objetos que no comparten nada con el resto
- **Pares curiosos**: conexiones fuertes (peso ≥ 4) entre lugares o períodos distantes (≥ 500 años de diferencia), cada uno con sus motivos y explicación por reglas (`strong_link`, `distant_periods`, `distant_places`)
- Estadísticas del grafo: conexiones, densidad, grado medio, componentes conectados, conexión más fuerte
- Constelación clicable en la interfaz web: haz clic en una estrella para iluminar a sus vecinas
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada; el JSON acepta campos en inglés o portugués (`pieces/title/period/place/tags` o `pecas/titulo/periodo/lugar/temas`)
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG generado por el propio código

Los períodos se entienden como años (`1540`, `1800 a. C.`, `1500-1600`) o siglos (`siglo XVIII`, `16th century`, `século XVI`); un campo opcional `year`/`ano` sustituye la estimación.

## Interfaz

![ARA 1308](assets/print.png)

## Gráfico generado por el propio código

![gráfico](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. (Go, solo biblioteca estándar)

```bash
./bin/ara1308 demo
./bin/ara1308 demo --lang es
./bin/ara1308 explore exemplo/pecas.json
./bin/ara1308 grafico assets/grafico.svg
./bin/ara1308 serve   # http://127.0.0.1:13080
make check
```

## Demo determinista

```text
ARA 1308 — Cultural Heritage Explorer (2026-12-17)
8 pieces · 15 connections · density 0.536 · avg degree 3.75 · 2 components
- hub: Brass astrolabe (degree 5, weighted 24)
- hub: Silk sea chart (degree 4, weighted 18)
- hub: Silk festival banner (degree 5, weighted 13)
- isolated: Granite millstone (Faroe Islands, 20th century)
- curious pair: Brass astrolabe × Brass telescope (weight 7, year gap 220, material:brass, tag:astronomy, tag:navigation) [strong_link+distant_places]
- curious pair: Silk sea chart × Silk festival banner (weight 5, year gap 70, material:silk, tag:trade) [strong_link+distant_places]
- curious pair: Brass astrolabe × Clay star tablet (weight 4, year gap 3340, tag:astronomy, tag:trade) [strong_link+distant_periods+distant_places]
strongest: Brass astrolabe × Silk sea chart (weight 9)
```

## Ejemplo de entrada

Consulta [`exemplo/pecas.json`](exemplo/pecas.json) — datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1308","porta":13080}` |
| GET | `/api/demo` | exploración de la demo determinista |
| POST | `/api/explore` | explora `{"pieces":[...]}` (o `{"pecas":[...]}`) |

## Pruebas

```bash
make test
make check   # pruebas + diff del gráfico byte a byte + demo + ejemplo
```

## Privacidad

Funciona solo en `127.0.0.1:13080`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Las conexiones vienen solo de los atributos que aportas, ponderados por reglas simples. Un «par curioso» es una sugerencia para investigar — **no** prueba contacto histórico, influencia ni procedencia, y no sustituye catálogos de museos, registros de patrimonio ni especialistas. Las estimaciones de período a año son aproximaciones (siglo = punto medio).

## Licencia

MIT © 2026 allyxzs. Consulta [LICENSE](LICENSE).
