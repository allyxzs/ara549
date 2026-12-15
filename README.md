# ARA 549 — Pequenos Negócios

![Demonstração do livro-caixa de balcão com a gaveta abrindo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo do ARA 549: livro-caixa pautado com fita vermelha">

> **O livro-caixa do balcão, sem sair da sua máquina.** Gestão, clientes e caixa de um pequeno negócio: lançamentos, saldo, o que tem a receber e a pagar, margem e fluxo diário — tudo local e privado, só com a biblioteca padrão do Go.

Família ARA 5xx (Agentes de Domínio). Nada é enviado para a nuvem: sem contas, sem integração bancária fingida, sem IA. Você anota (ou importa um CSV) e o agente faz as contas em centavos, sem erro de ponto flutuante.

## O que faz

- **Livro-caixa completo**: entradas e saídas por data, descrição, cliente, categoria e se já foi quitado.
- **Resumo honesto**: entradas, saídas, saldo, caixa real (recebido − pago), a receber, a pagar, margem %, ticket médio e quanto das entradas ainda está a receber.
- **Por categoria e top clientes**: onde o dinheiro entra e sai, quem mais compra.
- **Fluxo diário** com saldo acumulado dia a dia.
- **Importação CSV** simples (veja `exemplo/caixa.csv`), valores em `1.234,56` ou `1234.56`.

## Demo (valores conferidos)

`./bin/ara549 demo` roda uma papelaria fictícia, 07–12/12/2026, 16 lançamentos:

```
Entradas: R$ 5.060,30 | Saídas: R$ 3.144,90 | Saldo: R$ 1.915,40
Caixa (recebido-pago): R$ 305,90 | A receber: R$ 2.082,00 | A pagar: R$ 472,50
Margem: 37.9% | Ticket médio: R$ 506,03 | A receber/entradas: 41.1%
Top clientes: Colégio Horizonte R$ 2.210,00 · Cliente balcão R$ 1.728,30 · Escritório Prado R$ 1.122,00
```

Repare na diferença que importa no balcão: o **saldo** da semana é R$ 1.915,40, mas o **caixa** (o que de fato entrou menos o que de fato saiu) é só R$ 305,90 — porque R$ 2.082,00 ainda estão a receber.

![Interface: livro-caixa pautado com colunas de crédito e débito e a gaveta aberta](assets/print.png)

![Gráfico do fluxo diário gerado pelo próprio código](assets/grafico.svg)

## Como rodar

Requer Go 1.22+. Sem dependências externas.

```sh
./bin/ara549 demo                       # demo determinística, offline
./bin/ara549 resumo exemplo/caixa.csv   # resume o seu CSV
./bin/ara549 grafico                    # SVG do fluxo diário (stdout)
./bin/ara549 serve                      # interface web
./bin/ara549 --help
```

### Formato do CSV

```csv
data,descricao,cliente,tipo,categoria,valor,quitado
2026-12-07,Encomenda escola,Colégio Horizonte,entrada,Vendas,"1.250,00",sim
2026-12-08,Aluguel da loja,,saida,Aluguel,"1.500,00",sim
```

`tipo` é `entrada` ou `saida`; `quitado` é `sim` ou `nao` (o que não foi quitado vira "a receber"/"a pagar").

## Interface web

`./bin/ara549 serve` abre em **http://127.0.0.1:5490** (só localhost): um livro-caixa de balcão pautado, com colunas de crédito/débito, fita marcadora, carimbo de conferido e a **gaveta do balcão** — clique nela para ver o caixa decomposto em notas e moedas. O formulário anota um lançamento novo e recalcula tudo pela API local.

## API JSON (local)

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara549",...}` |
| `GET /api/demo` | lançamentos da demo + resumo calculado |
| `POST /api/resumo` | recebe `{"lancamentos":[...]}` e devolve o resumo (400 se algum lançamento for inválido) |

Valores monetários trafegam em `valor_centavos` (inteiro).

## Testes

```sh
make test    # go vet + go test (8 testes: núcleo, CSV, gráfico, servidor)
make check   # testes + gráfico byte a byte + demo + resumo do exemplo
```

## Privacidade

Local e privado por construção: o servidor escuta só em `127.0.0.1`, não há chamadas de rede, telemetria nem dependências. Os dados do seu negócio ficam no seu CSV, na sua máquina. Este agente organiza e soma; não substitui contabilidade nem aconselhamento fiscal.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
