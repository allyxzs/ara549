package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const Porta = 5490

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, map[string]any{"ok": true, "agente": "ara549", "nome": "Pequenos Negócios", "porta": Porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		ls := LancamentosDemo()
		escreverJSON(w, map[string]any{"lancamentos": ls, "resumo": Resumir(ls)})
	})
	mux.HandleFunc("/api/resumo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		var corpo struct {
			Lancamentos []Lancamento `json:"lancamentos"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&corpo); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			escreverJSON(w, map[string]any{"erro": "JSON inválido: " + err.Error()})
			return
		}
		for i, l := range corpo.Lancamentos {
			if err := l.validar(); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				escreverJSON(w, map[string]any{"erro": fmt.Sprintf("lançamento %d: %s", i, err)})
				return
			}
		}
		escreverJSON(w, map[string]any{"resumo": Resumir(corpo.Lancamentos)})
	})
	return mux
}

func escreverJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

func Servir() error {
	fmt.Printf("ARA 549 Pequenos Negócios em http://127.0.0.1:%d (só localhost)\n", Porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", Porta), novoMux())
}
