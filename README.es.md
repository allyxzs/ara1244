# ARA 1244 · Simulador de Compras

**English** · [Português](README.pt-BR.md) · [Español](README.es.md)

![ARA 1244 · Simulador de Compras demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1244 logo" width="96" align="left">

**¿Y si suben los precios, negocias más duro o cambias de proveedor? Ve el coste antes de comprometerte.**

ARA 1244 prueba escenarios y costes de compras: combina inflación, descuento negociado, cambio de volumen y coste único de cambio en un horizonte de meses, y compara coste mensual/total frente a un escenario actual estable, con el mes de equilibrio del cambio. Solo biblioteca estándar de Go, cero dependencias.

<br clear="left">

![Captura de la interfaz](assets/print.png)

## Qué hace

- **Comparación de escenarios**: coste mensual y total por escenario, frente al escenario actual en dinero y porcentaje.
- **Mes de equilibrio**: cuándo el ahorro del cambio de proveedor paga su coste de cambio, si está dentro del horizonte.
- **Más barato / diferencia**: el escenario ganador y la distancia en dinero entre mejor y peor.
- **Página-simulador cobre claro trilingüe**: interfaz completa EN (por defecto)/PT/ES con selector y preferencia guardada; controles de inflación/descuento/volumen añaden un escenario personalizado a los del JSON, con barras de coste y tabla comparativa.

![Gráfico generado por el agente](assets/grafico.svg)

## Ejemplo real (demo determinista)

```console
$ ./bin/ara1244 demo
ARA 1244 Simulador de Compras — demo (escenarios ficticios) (2026-12-17)
Base monthly spend: 20000.00 · horizon 12 months
  status_quo             monthly   20000.00 · total   240000.00 · vs status quo +0.00 (+0.00%) · break-even month -
  negotiated_discount    monthly   19136.00 · total   229632.00 · vs status quo -10368.00 (-4.32%) · break-even month 1
  growth                 monthly   23202.40 · total   278428.80 · vs status quo +38428.80 (+16.01%) · break-even month -
  new_supplier           monthly   18849.60 · total   232195.20 · vs status quo -7804.80 (-3.25%) · break-even month 6
Cheapest: negotiated_discount · most expensive: growth · spread 48796.80
```

Tus datos, con el mismo formato que [`exemplo/cenarios.json`](exemplo/cenarios.json):

```console
./bin/ara1244 simulate exemplo/cenarios.json
```

## Cómo ejecutarlo

```console
./bin/ara1244 serve        # http://127.0.0.1:12440
./bin/ara1244 demo
./bin/ara1244 simulate exemplo/cenarios.json
./bin/ara1244 grafico assets/grafico.svg
./bin/ara1244 --version
make check
```

Cero dependencias, solo biblioteca estándar. La página es trilingüe: inglés por defecto, selector EN/PT/ES visible y preferencia guardada en `localStorage`.

## API

- `GET /` — interfaz web trilingüe
- `GET /api/health` → `{"ok":true,"agente":"ara1244","porta":12440}`
- `GET /api/demo` — resultado de la demo determinista en JSON
- `POST /api/simulate` — escenarios en JSON → costes mensuales/totales, equilibrio, más barato

## Pruebas

Ejecuta `make check`: pruebas unitarias/de integración (incluidas claves i18n EN/PT/ES iguales, selector + `localStorage` y los tres README enlazados), diff del gráfico determinista, demo y comando principal sobre el archivo de ejemplo, todo sin conexión.

## Privacidad

Local y privado: el servidor escucha solo en `127.0.0.1`, sin cuenta, telemetría, CDN ni red externa, y tus datos nunca salen de esta máquina.

## Límites honestos

Solo estimaciones, **no es asesoramiento financiero**. El modelo es deliberadamente simple (gasto mensual estable, efectos porcentuales) e ignora impuestos, contratos, calidad, riesgo de plazo y mercado. Verifica cotizaciones y condiciones reales antes de comprometerte.

## Licencia

MIT — Copyright (c) 2026 allyxzs. Parte de la familia ARA (12xx — Trabajo, Negocios y Producción).
