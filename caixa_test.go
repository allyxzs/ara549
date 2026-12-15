package main

import (
	"os"
	"strings"
	"testing"
)

func TestParseReais(t *testing.T) {
	casos := map[string]int64{"1234": 123400, "1234,56": 123456, "1.234,56": 123456, "1234.56": 123456, "R$ 10,00": 1000, "0,05": 5, "1.234": 123400}
	for entrada, esperado := range casos {
		got, err := ParseReais(entrada)
		if err != nil || got != esperado {
			t.Errorf("ParseReais(%q)=%d,%v esperado %d", entrada, got, err, esperado)
		}
	}
	if _, err := ParseReais("abc"); err == nil {
		t.Error("esperava erro para abc")
	}
	if _, err := ParseReais("1,234"); err == nil {
		t.Error("esperava erro para 3 casas decimais")
	}
}

func TestReais(t *testing.T) {
	if Reais(123456) != "R$ 1.234,56" || Reais(-500) != "-R$ 5,00" || Reais(5) != "R$ 0,05" {
		t.Errorf("formatação inesperada: %s %s %s", Reais(123456), Reais(-500), Reais(5))
	}
}

func TestResumoDemo(t *testing.T) {
	r := Resumir(LancamentosDemo())
	if r.Lancamentos != 16 {
		t.Fatalf("lançamentos=%d", r.Lancamentos)
	}
	if r.EntradasCent != 506030 || r.SaidasCent != 314490 || r.SaldoCent != 191540 {
		t.Errorf("entradas/saídas/saldo: %d %d %d", r.EntradasCent, r.SaidasCent, r.SaldoCent)
	}
	if r.AReceberCent != 208200 || r.APagarCent != 47250 {
		t.Errorf("a receber/pagar: %d %d", r.AReceberCent, r.APagarCent)
	}
	if r.CaixaCent != r.RecebidoCent-r.PagoCent || r.CaixaCent != 30590 {
		t.Errorf("caixa=%d recebido=%d pago=%d", r.CaixaCent, r.RecebidoCent, r.PagoCent)
	}
	if len(r.Fluxo) != 6 || r.Fluxo[5].AcumuladoCent != r.SaldoCent {
		t.Errorf("fluxo inconsistente: %+v", r.Fluxo)
	}
	if len(r.TopClientes) == 0 || r.TopClientes[0].Nome != "Colégio Horizonte" || r.TopClientes[0].TotalCent != 221000 {
		t.Errorf("top cliente: %+v", r.TopClientes)
	}
}

func TestCSVExemploIgualDemo(t *testing.T) {
	f, err := os.Open("exemplo/caixa.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	ls, err := ParseCSV(f)
	if err != nil {
		t.Fatal(err)
	}
	demo := LancamentosDemo()
	if len(ls) != len(demo) {
		t.Fatalf("csv %d linhas, demo %d", len(ls), len(demo))
	}
	for i := range ls {
		if ls[i] != demo[i] {
			t.Errorf("linha %d difere: %+v vs %+v", i, ls[i], demo[i])
		}
	}
}

func TestCSVMau(t *testing.T) {
	for _, txt := range []string{
		"data,descricao,cliente,tipo,categoria,valor,quitado\n2026-13-01,X,,entrada,Vendas,\"10,00\",sim\n",
		"data,descricao,cliente,tipo,categoria,valor,quitado\n2026-12-01,X,,outro,Vendas,\"10,00\",sim\n",
		"data,descricao,cliente,tipo,categoria,valor,quitado\n2026-12-01,X,,entrada,Vendas,\"-10,00\",sim\n",
	} {
		if _, err := ParseCSV(strings.NewReader(txt)); err == nil {
			t.Errorf("esperava erro: %q", txt)
		}
	}
}

func TestGraficoDeterministico(t *testing.T) {
	a, b := GraficoSVG(), GraficoSVG()
	if a != b || !strings.Contains(a, "Saldo da semana: R$ 1.915,40") {
		t.Error("gráfico não determinístico ou sem saldo esperado")
	}
}
