# ARA 1244 · Simulador de Compras

**English** · [Português](README.pt-BR.md) · [Español](README.es.md)

![ARA 1244 · Simulador de Compras demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1244 logo" width="96" align="left">

**E se os preços subirem, você negociar mais duro ou trocar de fornecedor? Veja o custo antes de se comprometer.**

O ARA 1244 testa cenários e custos de compras: combine inflação, desconto negociado, mudança de volume e custo único de troca num horizonte de meses, e compare custo mensal/total versus um cenário atual estável, com o mês de equilíbrio da troca. Só biblioteca padrão do Go, zero dependências.

<br clear="left">

![Print da interface](assets/print.png)

## O que faz

- **Comparação de cenários** — custo mensal e total por cenário, versus cenário atual em dinheiro e percentual.
- **Mês de equilíbrio** — quando a economia da troca de fornecedor paga o custo de troca, se dentro do horizonte.
- **Mais barato / diferença** — o cenário vencedor e a distância em dinheiro entre melhor e pior.
- **Página-simulador cobre claro trilíngue** — interface completa EN (padrão)/PT/ES com seletor e preferência salva; controles de inflação/desconto/volume adicionam um cenário personalizado aos do JSON, com barras de custo e tabela comparativa.

![Gráfico gerado pelo agente](assets/grafico.svg)

## Exemplo real (demo determinística)

```console
$ ./bin/ara1244 demo
ARA 1244 Simulador de Compras — demo (cenários fictícios) (2026-12-17)
Base monthly spend: 20000.00 · horizon 12 months
  status_quo             monthly   20000.00 · total   240000.00 · vs status quo +0.00 (+0.00%) · break-even month -
  negotiated_discount    monthly   19136.00 · total   229632.00 · vs status quo -10368.00 (-4.32%) · break-even month 1
  growth                 monthly   23202.40 · total   278428.80 · vs status quo +38428.80 (+16.01%) · break-even month -
  new_supplier           monthly   18849.60 · total   232195.20 · vs status quo -7804.80 (-3.25%) · break-even month 6
Cheapest: negotiated_discount · most expensive: growth · spread 48796.80
```

Seus dados, no mesmo formato de [`exemplo/cenarios.json`](exemplo/cenarios.json):

```console
./bin/ara1244 simulate exemplo/cenarios.json
```

## Como rodar

```console
./bin/ara1244 serve        # http://127.0.0.1:12440
./bin/ara1244 demo
./bin/ara1244 simulate exemplo/cenarios.json
./bin/ara1244 grafico assets/grafico.svg
./bin/ara1244 --version
make check
```

Zero dependências, só biblioteca padrão. A página é trilíngue: inglês padrão, seletor EN/PT/ES visível e preferência salva em `localStorage`.

## API

- `GET /` — interface web trilíngue
- `GET /api/health` → `{"ok":true,"agente":"ara1244","porta":12440}`
- `GET /api/demo` — resultado da demo determinística em JSON
- `POST /api/simulate` — cenários em JSON → custos mensais/totais, equilíbrio, mais barato

## Testes

Rode `make check`: testes unitários/de integração (incluindo chaves i18n EN/PT/ES iguais, seletor + `localStorage` e os três READMEs linkados), diff do gráfico determinístico, demo e comando principal no arquivo de exemplo — tudo offline.

## Privacidade

Local e privado: o servidor escuta só em `127.0.0.1`, sem conta, telemetria, CDN ou rede externa, e seus dados nunca saem desta máquina.

## Limites honestos

Apenas estimativas, **não é aconselhamento financeiro**. O modelo é deliberadamente simples (gasto mensal estável, efeitos percentuais) e ignora impostos, contratos, qualidade, risco de prazo e mercado. Verifique cotações e condições reais antes de se comprometer.

## Licença

MIT — Copyright (c) 2026 allyxzs. Parte da família ARA (12xx — Trabalho, Negócios & Produção).
