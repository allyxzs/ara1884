<p align="center"><img src="assets/demo.gif" alt="ARA 1884 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1884 logo" width="120"></p>

# ARA 1884 — Travel Journal Keeper

**Páginas datadas, carimbos de lugares e totais honestos — sua viagem, guardada na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1884/actions/workflows/ci.yml/badge.svg)

## O que faz

Mantém um diário de viagem datado a partir dos registros que você lista (data, lugar, categoria, gasto, nota): totais por lugar e categoria, duração da viagem em dias, gasto médio por dia, nota média, lugar mais visitado e lista cronológica de carimbos.

- Dark premium interface: open journal spread with place stamps (accent `#d6c48f`)
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself
- Go, standard library only, zero dependencies

## Interface

![ARA 1884](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão.

```bash
./bin/ara1884 demo
./bin/ara1884 journal exemplo/entries.json
./bin/ara1884 grafico assets/grafico.svg
./bin/ara1884 serve   # http://127.0.0.1:18840
make check
```

## Demonstração determinística

```text
ARA 1884 — Travel Journal Keeper (demo, 2026-12-18)
- Lisbon             expense 148.00  good  3 entries, 2026-11-02 to 2026-11-12, average rating 5.00
- Porto              expense  60.00  good  2 entries, 2026-11-05 to 2026-11-06, average rating 4.50
- Coimbra            expense  31.00  warn  1 entries, 2026-11-09 to 2026-11-09, average rating 4.00
6 entries · 3 places · total 239.00 over 11 days (21.73/day) · average rating 4.67 · top place Lisbon · top category lodging · stamps: 2026-11-02 Lisbon → 2026-11-03 Lisbon → 2026-11-05 Porto → 2026-11-06 Porto → 2026-11-09 Coimbra → 2026-11-12 Lisbon
```

## Entrada de exemplo

See [`exemplo/`](exemplo/) — Dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Method | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1884","porta":18840}` |
| GET | `/api/demo` | resumo determinístico da demonstração |
| POST | `/api/journal` | analisa o JSON mostrado no exemplo |

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Os gastos são somados na única unidade que você digita — não há conversão de moeda, e as datas são tomadas como escritas. É um resumo de diário pessoal, não contabilidade nem orientação fiscal.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
