package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Lançamento é uma linha do livro-caixa. Valores em centavos para não
// perder precisão com ponto flutuante.
type Lancamento struct {
	Data      string `json:"data"` // AAAA-MM-DD
	Descricao string `json:"descricao"`
	Cliente   string `json:"cliente"`
	Tipo      string `json:"tipo"` // entrada | saida
	Categoria string `json:"categoria"`
	ValorCent int64  `json:"valor_centavos"`
	Quitado   bool   `json:"quitado"`
}

func (l Lancamento) validar() error {
	if _, err := time.Parse("2006-01-02", l.Data); err != nil {
		return fmt.Errorf("data inválida %q (use AAAA-MM-DD)", l.Data)
	}
	if l.Tipo != "entrada" && l.Tipo != "saida" {
		return fmt.Errorf("tipo inválido %q (entrada ou saida)", l.Tipo)
	}
	if l.ValorCent <= 0 {
		return fmt.Errorf("valor deve ser positivo: %d", l.ValorCent)
	}
	if strings.TrimSpace(l.Descricao) == "" {
		return fmt.Errorf("descrição vazia")
	}
	return nil
}

// ParseCSV lê: data,descricao,cliente,tipo,categoria,valor,quitado
// valor em reais com ponto ou vírgula decimal (ex.: 1234.56 ou 1234,56
// entre aspas); quitado: sim/nao.
func ParseCSV(r io.Reader) ([]Lancamento, error) {
	cr := csv.NewReader(r)
	cr.TrimLeadingSpace = true
	registros, err := cr.ReadAll()
	if err != nil {
		return nil, err
	}
	var out []Lancamento
	for i, reg := range registros {
		if i == 0 && len(reg) > 0 && strings.EqualFold(strings.TrimSpace(reg[0]), "data") {
			continue
		}
		if len(reg) != 7 {
			return nil, fmt.Errorf("linha %d: esperadas 7 colunas, vieram %d", i+1, len(reg))
		}
		cent, err := ParseReais(reg[5])
		if err != nil {
			return nil, fmt.Errorf("linha %d: %w", i+1, err)
		}
		q := strings.ToLower(strings.TrimSpace(reg[6]))
		l := Lancamento{
			Data: strings.TrimSpace(reg[0]), Descricao: strings.TrimSpace(reg[1]),
			Cliente: strings.TrimSpace(reg[2]), Tipo: strings.ToLower(strings.TrimSpace(reg[3])),
			Categoria: strings.TrimSpace(reg[4]), ValorCent: cent,
			Quitado: q == "sim" || q == "s" || q == "true",
		}
		if err := l.validar(); err != nil {
			return nil, fmt.Errorf("linha %d: %w", i+1, err)
		}
		out = append(out, l)
	}
	return out, nil
}

// ParseReais aceita "1234", "1234,56", "1.234,56", "1234.56", "R$ 10,00".
func ParseReais(s string) (int64, error) {
	s = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(s, "R$", ""), " ", ""))
	return parseValor(s)
}

func parseValor(s string) (int64, error) {
	if s == "" {
		return 0, fmt.Errorf("valor vazio")
	}
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	var inteiro, frac string
	if strings.Contains(s, ",") {
		partes := strings.Split(s, ",")
		if len(partes) != 2 {
			return 0, fmt.Errorf("valor inválido %q", s)
		}
		inteiro = strings.ReplaceAll(partes[0], ".", "")
		frac = partes[1]
	} else if strings.Contains(s, ".") {
		partes := strings.Split(s, ".")
		if len(partes) == 2 && len(partes[1]) <= 2 {
			inteiro, frac = partes[0], partes[1]
		} else { // pontos de milhar, sem centavos
			inteiro = strings.ReplaceAll(s, ".", "")
			frac = ""
		}
	} else {
		inteiro, frac = s, ""
	}
	if len(frac) > 2 {
		return 0, fmt.Errorf("valor com mais de 2 casas decimais %q", s)
	}
	for len(frac) < 2 {
		frac += "0"
	}
	iv, err := strconv.ParseInt(inteiro, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("valor inválido %q", s)
	}
	fv, err := strconv.ParseInt(frac, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("valor inválido %q", s)
	}
	total := iv*100 + fv
	if neg {
		total = -total
	}
	return total, nil
}

// Formata centavos como R$ 1.234,56
func Reais(cent int64) string {
	neg := cent < 0
	if neg {
		cent = -cent
	}
	inteiro := strconv.FormatInt(cent/100, 10)
	var grupos []string
	for len(inteiro) > 3 {
		grupos = append([]string{inteiro[len(inteiro)-3:]}, grupos...)
		inteiro = inteiro[:len(inteiro)-3]
	}
	grupos = append([]string{inteiro}, grupos...)
	s := fmt.Sprintf("R$ %s,%02d", strings.Join(grupos, "."), cent%100)
	if neg {
		return "-" + s
	}
	return s
}

type Grupo struct {
	Nome        string `json:"nome"`
	TotalCent   int64  `json:"total_centavos"`
	Lancamentos int    `json:"lancamentos"`
}

type DiaFluxo struct {
	Data          string `json:"data"`
	EntradasCent  int64  `json:"entradas_centavos"`
	SaidasCent    int64  `json:"saidas_centavos"`
	SaldoDiaCent  int64  `json:"saldo_dia_centavos"`
	AcumuladoCent int64  `json:"acumulado_centavos"`
}

type Resumo struct {
	Lancamentos      int        `json:"lancamentos"`
	EntradasCent     int64      `json:"entradas_centavos"`
	SaidasCent       int64      `json:"saidas_centavos"`
	SaldoCent        int64      `json:"saldo_centavos"`
	RecebidoCent     int64      `json:"recebido_centavos"`
	PagoCent         int64      `json:"pago_centavos"`
	CaixaCent        int64      `json:"caixa_centavos"` // recebido - pago
	AReceberCent     int64      `json:"a_receber_centavos"`
	APagarCent       int64      `json:"a_pagar_centavos"`
	MargemPct        float64    `json:"margem_pct"` // saldo/entradas*100
	TicketMedioCent  int64      `json:"ticket_medio_centavos"`
	InadimplenciaPct float64    `json:"inadimplencia_pct"` // a receber / entradas
	PorCategoria     []Grupo    `json:"por_categoria"`
	TopClientes      []Grupo    `json:"top_clientes"`
	Fluxo            []DiaFluxo `json:"fluxo"`
}

func Resumir(ls []Lancamento) Resumo {
	r := Resumo{Lancamentos: len(ls)}
	cat := map[string]*Grupo{}
	cli := map[string]*Grupo{}
	dias := map[string]*DiaFluxo{}
	nEntradas := 0
	for _, l := range ls {
		g := cat[l.Categoria]
		if g == nil {
			g = &Grupo{Nome: l.Categoria}
			cat[l.Categoria] = g
		}
		g.Lancamentos++
		d := dias[l.Data]
		if d == nil {
			d = &DiaFluxo{Data: l.Data}
			dias[l.Data] = d
		}
		if l.Tipo == "entrada" {
			r.EntradasCent += l.ValorCent
			nEntradas++
			g.TotalCent += l.ValorCent
			d.EntradasCent += l.ValorCent
			if l.Quitado {
				r.RecebidoCent += l.ValorCent
			} else {
				r.AReceberCent += l.ValorCent
			}
			if l.Cliente != "" {
				c := cli[l.Cliente]
				if c == nil {
					c = &Grupo{Nome: l.Cliente}
					cli[l.Cliente] = c
				}
				c.TotalCent += l.ValorCent
				c.Lancamentos++
			}
		} else {
			r.SaidasCent += l.ValorCent
			g.TotalCent -= l.ValorCent
			d.SaidasCent += l.ValorCent
			if l.Quitado {
				r.PagoCent += l.ValorCent
			} else {
				r.APagarCent += l.ValorCent
			}
		}
	}
	r.SaldoCent = r.EntradasCent - r.SaidasCent
	r.CaixaCent = r.RecebidoCent - r.PagoCent
	if r.EntradasCent > 0 {
		r.MargemPct = float64(r.SaldoCent) / float64(r.EntradasCent) * 100
		r.InadimplenciaPct = float64(r.AReceberCent) / float64(r.EntradasCent) * 100
	}
	if nEntradas > 0 {
		r.TicketMedioCent = r.EntradasCent / int64(nEntradas)
	}
	for _, g := range cat {
		r.PorCategoria = append(r.PorCategoria, *g)
	}
	sort.Slice(r.PorCategoria, func(i, j int) bool {
		if r.PorCategoria[i].TotalCent != r.PorCategoria[j].TotalCent {
			return r.PorCategoria[i].TotalCent > r.PorCategoria[j].TotalCent
		}
		return r.PorCategoria[i].Nome < r.PorCategoria[j].Nome
	})
	for _, g := range cli {
		r.TopClientes = append(r.TopClientes, *g)
	}
	sort.Slice(r.TopClientes, func(i, j int) bool {
		if r.TopClientes[i].TotalCent != r.TopClientes[j].TotalCent {
			return r.TopClientes[i].TotalCent > r.TopClientes[j].TotalCent
		}
		return r.TopClientes[i].Nome < r.TopClientes[j].Nome
	})
	if len(r.TopClientes) > 5 {
		r.TopClientes = r.TopClientes[:5]
	}
	var datas []string
	for d := range dias {
		datas = append(datas, d)
	}
	sort.Strings(datas)
	var acum int64
	for _, dt := range datas {
		d := dias[dt]
		d.SaldoDiaCent = d.EntradasCent - d.SaidasCent
		acum += d.SaldoDiaCent
		d.AcumuladoCent = acum
		r.Fluxo = append(r.Fluxo, *d)
	}
	if r.PorCategoria == nil {
		r.PorCategoria = []Grupo{}
	}
	if r.TopClientes == nil {
		r.TopClientes = []Grupo{}
	}
	if r.Fluxo == nil {
		r.Fluxo = []DiaFluxo{}
	}
	return r
}
