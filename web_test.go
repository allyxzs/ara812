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
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var saude map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&saude); err != nil {
		t.Fatal(err)
	}
	if saude["ok"] != true || saude["agente"] != "ara812" {
		t.Errorf("health inesperado: %v", saude)
	}

	resp2, err := http.Get(srv.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	var demo ResumoDemo
	if err := json.NewDecoder(resp2.Body).Decode(&demo); err != nil {
		t.Fatal(err)
	}
	if len(demo.Encontros) != 4 || !demo.Masmorra.Conectada {
		t.Errorf("demo da API incompleta: %d encontros, conectada=%v", len(demo.Encontros), demo.Masmorra.Conectada)
	}
	if demo.MonteCarlo.Simulacoes != 10000 {
		t.Errorf("Monte Carlo da demo deveria ter 10000 lutas, veio %d", demo.MonteCarlo.Simulacoes)
	}
}

func TestPaginaInicial(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	corpo := make([]byte, 64*1024)
	n, _ := resp.Body.Read(corpo)
	html := string(corpo[:n])
	for _, trecho := range []string{"Mesa do Mestre", "Bandeja de dados", "Balanceador"} {
		if !strings.Contains(html, trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}
	if strings.Contains(html, "http://cdn") || strings.Contains(html, "https://cdn") {
		t.Error("página não pode usar CDN")
	}
}

func TestMasmorraAPI(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/masmorra?semente=42")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var m Masmorra
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		t.Fatal(err)
	}
	if m.Semente != 42 || !m.Conectada {
		t.Errorf("masmorra da API inesperada: semente=%d conectada=%v", m.Semente, m.Conectada)
	}
	resp2, err := http.Get(srv.URL + "/api/masmorra?semente=abc")
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusBadRequest {
		t.Errorf("semente inválida deveria dar 400, veio %d", resp2.StatusCode)
	}
}

func TestBalancearAPI(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	corpo := `{"nome":"Ogromago","vida":1150,"dano_min":30,"dano_max":52,"ataques_por_segundo":0.8,"chance_critico":0.12,"multiplicador_critico":1.7,"precisao":0.86,"armadura":45}`
	resp, err := http.Post(srv.URL+"/api/balancear", "application/json", strings.NewReader(corpo))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var a AvaliacaoEncontro
	if err := json.NewDecoder(resp.Body).Decode(&a); err != nil {
		t.Fatal(err)
	}
	esperado := AvaliarEncontro(heroiDemo(), encontrosDemo()[2])
	if a.TempoDerrotarSeg != esperado.TempoDerrotarSeg || a.Dificuldade != esperado.Dificuldade {
		t.Errorf("balancear divergiu do núcleo: %+v vs %+v", a, esperado)
	}

	resp2, err := http.Post(srv.URL+"/api/balancear", "application/json", strings.NewReader(`{"vida":-5}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusBadRequest {
		t.Errorf("ficha inválida deveria dar 400, veio %d", resp2.StatusCode)
	}
}
