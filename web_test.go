package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEDemo(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("health: %v %v", resp, err)
	}
	resp, err = http.Get(srv.URL + "/api/demo")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("demo: %v %v", resp, err)
	}
	var corpo struct {
		Resumo Resumo `json:"resumo"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&corpo); err != nil {
		t.Fatal(err)
	}
	if corpo.Resumo.SaldoCent != 191540 {
		t.Errorf("saldo via API=%d", corpo.Resumo.SaldoCent)
	}
	resp, _ = http.Get(srv.URL + "/")
	if resp.StatusCode != 200 {
		t.Errorf("UI status=%d", resp.StatusCode)
	}
}

func TestResumoPOST(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	body := `{"lancamentos":[{"data":"2026-12-13","descricao":"Venda","cliente":"Ana","tipo":"entrada","categoria":"Vendas","valor_centavos":10000,"quitado":true},{"data":"2026-12-13","descricao":"Luz","cliente":"","tipo":"saida","categoria":"Utilidades","valor_centavos":3000,"quitado":true}]}`
	resp, err := http.Post(srv.URL+"/api/resumo", "application/json", strings.NewReader(body))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("POST resumo: %v %v", resp, err)
	}
	var corpo struct {
		Resumo Resumo `json:"resumo"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&corpo)
	if corpo.Resumo.SaldoCent != 7000 || corpo.Resumo.CaixaCent != 7000 {
		t.Errorf("resumo POST: %+v", corpo.Resumo)
	}
	resp, _ = http.Post(srv.URL+"/api/resumo", "application/json", strings.NewReader(`{"lancamentos":[{"data":"x"}]}`))
	if resp.StatusCode != 400 {
		t.Errorf("lançamento inválido deveria dar 400, deu %d", resp.StatusCode)
	}
}
