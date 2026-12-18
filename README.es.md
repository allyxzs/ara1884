<p align="center"><img src="assets/demo.gif" alt="ARA 1884 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1884 logo" width="120"></p>

# ARA 1884 — Travel Journal Keeper

**Páginas fechadas, sellos de lugares y totales honestos — tu viaje, guardado en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1884/actions/workflows/ci.yml/badge.svg)

## Qué hace

Mantiene un diario de viaje fechado desde los registros que listas (fecha, lugar, categoría, gasto, nota): totales por lugar y categoría, duración del viaje en días, gasto medio por día, nota media, lugar más visitado y lista cronológica de sellos.

- Dark premium interface: open journal spread with place stamps (accent `#d6c48f`)
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself
- Go, standard library only, zero dependencies

## Interfaz

![ARA 1884](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar.

```bash
./bin/ara1884 demo
./bin/ara1884 journal exemplo/entries.json
./bin/ara1884 grafico assets/grafico.svg
./bin/ara1884 serve   # http://127.0.0.1:18840
make check
```

## Demostración determinista

```text
ARA 1884 — Travel Journal Keeper (demo, 2026-12-18)
- Lisbon             expense 148.00  good  3 entries, 2026-11-02 to 2026-11-12, average rating 5.00
- Porto              expense  60.00  good  2 entries, 2026-11-05 to 2026-11-06, average rating 4.50
- Coimbra            expense  31.00  warn  1 entries, 2026-11-09 to 2026-11-09, average rating 4.00
6 entries · 3 places · total 239.00 over 11 days (21.73/day) · average rating 4.67 · top place Lisbon · top category lodging · stamps: 2026-11-02 Lisbon → 2026-11-03 Lisbon → 2026-11-05 Porto → 2026-11-06 Porto → 2026-11-09 Coimbra → 2026-11-12 Lisbon
```

## Entrada de ejemplo

See [`exemplo/`](exemplo/) — Datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

| Method | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1884","porta":18840}` |
| GET | `/api/demo` | resumen determinista de la demostración |
| POST | `/api/journal` | analiza el JSON mostrado en el ejemplo |

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Funciona solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Los gastos se suman en la única unidad que introduces — no hay conversión de moneda, y las fechas se toman como están escritas. Es un resumen de diario personal, no contabilidad ni asesoría fiscal.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
