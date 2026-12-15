package main

import (
	"fmt"
	"strings"
)

// GraficoSVG: fluxo diário da demo — barras de entradas (verde) e saídas
// (vermelho) por dia, gerado pelo próprio código, determinístico.
func GraficoSVG() string {
	r := Resumir(LancamentosDemo())
	const W, H = 820, 360
	const base, topo = 300, 50
	var maximo int64 = 1
	for _, d := range r.Fluxo {
		if d.EntradasCent > maximo {
			maximo = d.EntradasCent
		}
		if d.SaidasCent > maximo {
			maximo = d.SaidasCent
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", W, H, W, H)
	b.WriteString(`<rect width="820" height="360" fill="#fdf6e3"/>` + "\n")
	b.WriteString(`<text x="410" y="30" text-anchor="middle" font-family="Georgia,serif" font-size="19" fill="#4a3721">Livro-caixa — fluxo diário da demo (07–12/12/2026)</text>` + "\n")
	fmt.Fprintf(&b, `<line x1="60" y1="%d" x2="780" y2="%d" stroke="#8a6d3b" stroke-width="2"/>`+"\n", base, base)
	larguraGrupo := 720 / len(r.Fluxo)
	for i, d := range r.Fluxo {
		x := 60 + i*larguraGrupo
		he := int(float64(base-topo) * float64(d.EntradasCent) / float64(maximo))
		hs := int(float64(base-topo) * float64(d.SaidasCent) / float64(maximo))
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="34" height="%d" fill="#2e7d4f"/>`+"\n", x+14, base-he, he)
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="34" height="%d" fill="#b03a2e"/>`+"\n", x+52, base-hs, hs)
		fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="middle" font-family="Georgia,serif" font-size="13" fill="#4a3721">%s</text>`+"\n", x+larguraGrupo/2, base+22, d.Data[8:10]+"/"+d.Data[5:7])
		fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="middle" font-family="monospace" font-size="11" fill="#2e7d4f">%s</text>`+"\n", x+31, base-he-6, Reais(d.EntradasCent))
		fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="middle" font-family="monospace" font-size="11" fill="#b03a2e">%s</text>`+"\n", x+69, base-hs-6, Reais(d.SaidasCent))
	}
	fmt.Fprintf(&b, `<text x="410" y="345" text-anchor="middle" font-family="Georgia,serif" font-size="14" fill="#4a3721">Saldo da semana: %s · Caixa: %s · A receber: %s</text>`+"\n", Reais(r.SaldoCent), Reais(r.CaixaCent), Reais(r.AReceberCent))
	b.WriteString("</svg>\n")
	return b.String()
}
