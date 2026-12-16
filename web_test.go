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
	NovoManipulador().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara956" || corpo["porta"] != float64(9560) {
		t.Fatalf("health = %v", corpo)
	}
}

func TestPaginaEDemo(t *testing.T) {
	rec := httptest.NewRecorder()
	NovoManipulador().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if !strings.Contains(rec.Body.String(), "Robôs Humanoides") ||
		!strings.Contains(rec.Body.String(), "SIMULAÇÃO ROTULADA") {
		t.Fatal("página incompleta")
	}
	rec = httptest.NewRecorder()
	NovoManipulador().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var plano Plano
	if err := json.Unmarshal(rec.Body.Bytes(), &plano); err != nil {
		t.Fatal(err)
	}
	if plano.Veredito != "seguro" || len(plano.Passos) != 5 {
		t.Fatalf("demo = %+v", plano)
	}
}

func TestPostPlanejar(t *testing.T) {
	corpo := `{"nome":"teste","massa_carga_kg":2,"passos":[{"nome":"ficar de pé","duracao_s":2,"com_x_cm":0,"com_y_cm":0,"apoio_largura_cm":44,"apoio_profundidade_cm":30,"juntas":{"quadril":5,"joelho":8,"tornozelo":2,"ombro":10,"cotovelo":15},"velocidade_ms":0.1,"forca_n":30}]}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/planejar", strings.NewReader(corpo))
	NovoManipulador().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var plano Plano
	if err := json.Unmarshal(rec.Body.Bytes(), &plano); err != nil {
		t.Fatal(err)
	}
	if plano.Veredito != "seguro" {
		t.Fatalf("veredito = %q", plano.Veredito)
	}
	rec = httptest.NewRecorder()
	NovoManipulador().ServeHTTP(rec, httptest.NewRequest("POST", "/api/planejar", strings.NewReader(`{"nome":"x"}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("inválido deveria dar 400, deu %d", rec.Code)
	}
}
