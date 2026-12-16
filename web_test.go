package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("health: %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara964" || corpo["porta"] != float64(9640) {
		t.Fatalf("health inesperado: %v", corpo)
	}
}

func TestDemoEPost(t *testing.T) {
	rec := httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/demo", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "interferencia_ms") {
		t.Fatalf("demo: %d %s", rec.Code, rec.Body.String())
	}

	entrada := `{"participante":"teste fictício","tentativas":[
		{"tipo":"atencao","condicao":"congruente","correta":true,"tempo_ms":500},
		{"tipo":"atencao","condicao":"incongruente","correta":true,"tempo_ms":700},
		{"tipo":"memoria","condicao":"sequencia","correta":true,"tempo_ms":1200,"tamanho":5}]}`
	rec = httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/avaliar",
		strings.NewReader(entrada)))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST avaliar: %d %s", rec.Code, rec.Body.String())
	}
	var r Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.InterferenciaMs != 200 || r.AmplitudeMemoria != 5 {
		t.Fatalf("resultado inesperado: %+v", r)
	}
}

func TestErrosEPagina(t *testing.T) {
	rec := httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/avaliar",
		strings.NewReader(`{"tentativas":[]}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("sessão vazia deveria dar 400, deu %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "farol") {
		t.Fatalf("página: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/nada", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("rota desconhecida deveria dar 404, deu %d", rec.Code)
	}
}
