package main

import (
	"fmt"
	"os"
)

const versao = "1.0.0"

func uso() {
	fmt.Println(`ARA 549 — Pequenos Negócios (livro-caixa local e privado)

Uso:
  ara549 demo                 demo determinística (papelaria fictícia)
  ara549 resumo <arquivo.csv> resume um CSV de lançamentos
  ara549 grafico [arquivo]    gera o SVG do fluxo diário da demo
  ara549 serve                interface web em http://127.0.0.1:5490
  ara549 --version | --help

CSV: data,descricao,cliente,tipo,categoria,valor,quitado
     tipo: entrada|saida · valor: 1234,56 (entre aspas) ou 1234.56 · quitado: sim|nao`)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		return
	}
	switch args[0] {
	case "--version", "-v", "version":
		fmt.Println("ara549 " + versao)
	case "--help", "-h", "help":
		uso()
	case "demo":
		RodarDemo()
	case "grafico":
		svg := GraficoSVG()
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(svg)
		}
	case "resumo":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "uso: ara549 resumo <arquivo.csv>")
			os.Exit(2)
		}
		f, err := os.Open(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer f.Close()
		ls, err := ParseCSV(f)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		ImprimirResumo(Resumir(ls))
	case "serve":
		if err := Servir(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n", args[0])
		uso()
		os.Exit(2)
	}
}
