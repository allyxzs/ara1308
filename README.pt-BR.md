<p align="center"><img src="assets/demo.gif" alt="ARA 1308 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1308 logo" width="120"></p>

# ARA 1308 — Explorador de Patrimônio Cultural

**Peças de patrimônio como uma constelação: material, lugar, período e temas compartilhados desenham as linhas — peças-centro, estrelas solitárias e pares curiosos através dos séculos.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1308/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1308 explora conexões entre peças de patrimônio cultural que você descreve (id, título, período, lugar, material, temas/tags). Monta um grafo ponderado — material 3, lugar 3, período 2, cada tema compartilhado 2 — e relata:

- **Peças-centro (hubs)**: as estrelas mais conectadas da constelação (grau e grau ponderado)
- **Peças isoladas**: objetos que não compartilham nada com o resto
- **Pares curiosos**: conexões fortes (peso ≥ 4) entre lugares ou períodos distantes (≥ 500 anos de diferença), cada um com seus motivos e explicação por regras (`strong_link`, `distant_periods`, `distant_places`)
- Estatísticas do grafo: conexões, densidade, grau médio, componentes conectados, conexão mais forte
- Constelação clicável na interface web: clique numa estrela para acender as vizinhas
- Interface trilíngue EN (padrão) / PT / ES com preferência salva; o JSON aceita campos em português ou inglês (`pecas/titulo/periodo/lugar/temas` ou `pieces/title/period/place/tags`)
- CLI + API JSON local, demo determinística offline, gráfico SVG gerado pelo próprio código

Períodos são entendidos como anos (`1540`, `1800 a.C.`, `1500-1600`) ou séculos (`século XVI`, `16th century`, `siglo XVIII`); um campo opcional `ano`/`year` substitui a estimativa.

## Interface

![ARA 1308](assets/print.png)

## Gráfico gerado pelo próprio código

![gráfico](assets/grafico.svg)

## Como rodar

Sem dependências externas. (Go, só biblioteca padrão)

```bash
./bin/ara1308 demo
./bin/ara1308 demo --lang pt
./bin/ara1308 explore exemplo/pecas.json
./bin/ara1308 grafico assets/grafico.svg
./bin/ara1308 serve   # http://127.0.0.1:13080
make check
```

## Demo determinística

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

## Exemplo de entrada

Veja [`exemplo/pecas.json`](exemplo/pecas.json) — dados fictícios e fixos (data de referência 2026-12-17), totalmente offline.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1308","porta":13080}` |
| GET | `/api/demo` | exploração da demo determinística |
| POST | `/api/explore` | explora `{"pecas":[...]}` (ou `{"pieces":[...]}`) |

## Testes

```bash
make test
make check   # testes + diff do gráfico byte a byte + demo + exemplo
```

## Privacidade

Roda só em `127.0.0.1:13080`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

As conexões vêm só dos atributos que você fornece, ponderados por regras simples. Um "par curioso" é uma sugestão para investigar — **não** prova contato histórico, influência ou procedência, e não substitui catálogos de museus, registros de patrimônio nem especialistas. As estimativas de período para ano são aproximações (século = ponto médio).

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
