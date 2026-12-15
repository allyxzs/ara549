package main

import "fmt"

// Demo determinística: papelaria fictícia, uma semana de dezembro de 2026.
// Os mesmos lançamentos estão em exemplo/caixa.csv.
func LancamentosDemo() []Lancamento {
	return []Lancamento{
		{"2026-12-07", "Venda balcão — cadernos", "Cliente balcão", "entrada", "Vendas", 18450, true},
		{"2026-12-07", "Encomenda escola", "Colégio Horizonte", "entrada", "Vendas", 125000, true},
		{"2026-12-07", "Fornecedor de papel", "", "saida", "Mercadoria", 64000, true},
		{"2026-12-08", "Venda balcão — canetas", "Cliente balcão", "entrada", "Vendas", 9230, true},
		{"2026-12-08", "Impressões e cópias", "Escritório Prado", "entrada", "Serviços", 34000, false},
		{"2026-12-08", "Aluguel da loja", "", "saida", "Aluguel", 150000, true},
		{"2026-12-09", "Venda balcão — mochilas", "Cliente balcão", "entrada", "Vendas", 45990, true},
		{"2026-12-09", "Conta de luz", "", "saida", "Utilidades", 31240, true},
		{"2026-12-10", "Encomenda escritório", "Escritório Prado", "entrada", "Vendas", 78200, false},
		{"2026-12-10", "Venda balcão — agendas", "Cliente balcão", "entrada", "Vendas", 26780, true},
		{"2026-12-10", "Frete de mercadoria", "", "saida", "Mercadoria", 18500, false},
		{"2026-12-11", "Venda balcão — papelaria fina", "Cliente balcão", "entrada", "Vendas", 31120, true},
		{"2026-12-11", "Manutenção da impressora", "", "saida", "Serviços", 22000, true},
		{"2026-12-12", "Encomenda formatura", "Colégio Horizonte", "entrada", "Vendas", 96000, false},
		{"2026-12-12", "Venda balcão — sábado", "Cliente balcão", "entrada", "Vendas", 41260, true},
		{"2026-12-12", "Impostos do mês", "", "saida", "Impostos", 28750, false},
	}
}

func ImprimirResumo(r Resumo) {
	fmt.Printf("Lançamentos: %d\n", r.Lancamentos)
	fmt.Printf("Entradas: %s | Saídas: %s | Saldo: %s\n", Reais(r.EntradasCent), Reais(r.SaidasCent), Reais(r.SaldoCent))
	fmt.Printf("Caixa (recebido-pago): %s | A receber: %s | A pagar: %s\n", Reais(r.CaixaCent), Reais(r.AReceberCent), Reais(r.APagarCent))
	fmt.Printf("Margem: %.1f%% | Ticket médio: %s | A receber/entradas: %.1f%%\n", r.MargemPct, Reais(r.TicketMedioCent), r.InadimplenciaPct)
	fmt.Println("Por categoria:")
	for _, g := range r.PorCategoria {
		fmt.Printf("  %-14s %s (%d)\n", g.Nome, Reais(g.TotalCent), g.Lancamentos)
	}
	fmt.Println("Top clientes:")
	for _, g := range r.TopClientes {
		fmt.Printf("  %-20s %s (%d compras)\n", g.Nome, Reais(g.TotalCent), g.Lancamentos)
	}
	fmt.Println("Fluxo diário (acumulado):")
	for _, d := range r.Fluxo {
		fmt.Printf("  %s entradas %s saídas %s acumulado %s\n", d.Data, Reais(d.EntradasCent), Reais(d.SaidasCent), Reais(d.AcumuladoCent))
	}
}

func RodarDemo() {
	fmt.Println("ARA 549 Pequenos Negócios — demo (papelaria fictícia, 07–12/12/2026)")
	ImprimirResumo(Resumir(LancamentosDemo()))
}
