package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

// Servidor da mesa do mestre: só 127.0.0.1, sem log de acesso,
// Cache-Control: no-store. Rotas: UI, saúde, demo, masmorra e
// balanceador (POST com a ficha do inimigo).

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", paginaInicial)
	mux.HandleFunc("/api/health", apiHealth)
	mux.HandleFunc("/api/demo", apiDemo)
	mux.HandleFunc("/api/masmorra", apiMasmorra)
	mux.HandleFunc("/api/balancear", apiBalancear)
	return cabecalhosSeguros(mux)
}

func cabecalhosSeguros(proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy",
			"default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'self'")
		proximo.ServeHTTP(w, r)
	})
}

func servir(porta int) error {
	srv := &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", porta),
		Handler:           novoMux(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	fmt.Printf("ARA 812 — mesa do mestre aberta em http://127.0.0.1:%d (só nesta máquina; Ctrl+C encerra a sessão)\n", porta)
	return srv.ListenAndServe()
}

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(valor)
}

func erroJSON(w http.ResponseWriter, status int, msg string) {
	escreverJSON(w, status, map[string]any{"ok": false, "erro": msg})
}

func paginaInicial(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		erroJSON(w, http.StatusNotFound, "rota não encontrada")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(paginaHTML))
}

func apiHealth(w http.ResponseWriter, r *http.Request) {
	escreverJSON(w, http.StatusOK, map[string]any{
		"ok": true, "agente": "ara812", "nome": "Game Design", "versao": versao,
	})
}

func apiDemo(w http.ResponseWriter, r *http.Request) {
	escreverJSON(w, http.StatusOK, resumoDemo())
}

func apiMasmorra(w http.ResponseWriter, r *http.Request) {
	semente := uint64(sementeDemo)
	if texto := r.URL.Query().Get("semente"); texto != "" {
		valor, err := strconv.ParseUint(texto, 10, 64)
		if err != nil {
			erroJSON(w, http.StatusBadRequest, "semente deve ser um inteiro >= 0")
			return
		}
		semente = valor
	}
	escreverJSON(w, http.StatusOK, GerarMasmorra(semente, 44, 26, 220))
}

func apiBalancear(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		erroJSON(w, http.StatusMethodNotAllowed, "use POST com a ficha JSON do inimigo")
		return
	}
	var inimigo Combatente
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64*1024))
	if err := dec.Decode(&inimigo); err != nil {
		erroJSON(w, http.StatusBadRequest, "JSON inválido: "+err.Error())
		return
	}
	if inimigo.Nome == "" {
		inimigo.Nome = "Inimigo"
	}
	if err := inimigo.validar(); err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	escreverJSON(w, http.StatusOK, AvaliarEncontro(heroiDemo(), Encontro{Nome: inimigo.Nome, Inimigo: inimigo}))
}
