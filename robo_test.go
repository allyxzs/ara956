package main

import (
	"strings"
	"testing"
)

func TestMargemEquilibrio(t *testing.T) {
	p := Passo{ApoioLarguraCm: 44, ApoioProfundidadeCm: 30, ComXCm: 2, ComYCm: 10.5}
	if m := MargemEquilibrio(p); m != 4.5 {
		t.Fatalf("margem = %v, esperado 4.5", m)
	}
	p.ComYCm = 16
	if m := MargemEquilibrio(p); m != -1 {
		t.Fatalf("margem fora do apoio = %v, esperado -1", m)
	}
}

func TestDemoSeguraEDeterministica(t *testing.T) {
	a, b := Demo(), Demo()
	if a.Veredito != "seguro" {
		t.Fatalf("veredito da demo = %q, esperado seguro (%+v)", a.Veredito, a.Passos)
	}
	if a.MargemMinimaCm != b.MargemMinimaCm || a.EnergiaTotalWh != b.EnergiaTotalWh {
		t.Fatal("demo não é determinística")
	}
	if a.MargemMinimaCm != 4.5 || a.PassoCritico != "fechar as mãos na caixa" {
		t.Fatalf("crítico = %q %.1f cm", a.PassoCritico, a.MargemMinimaCm)
	}
	if !strings.Contains(a.Rotulo, "simulação rotulada") {
		t.Fatal("rótulo ausente")
	}
}

func TestBloqueios(t *testing.T) {
	tarefa := Tarefa{Nome: "arriscada", Passos: []Passo{
		{Nome: "inclinar demais", DuracaoS: 2, ComYCm: 20,
			ApoioLarguraCm: 44, ApoioProfundidadeCm: 30,
			Juntas: Juntas{Joelho: 200}, VelocidadeMS: 2.5, ForcaN: 400},
	}}
	plano, err := Planejar(tarefa)
	if err != nil {
		t.Fatal(err)
	}
	if plano.Veredito != "bloqueado" {
		t.Fatalf("veredito = %q", plano.Veredito)
	}
	// COM fora + joelho + velocidade + força = 4 bloqueios
	if n := len(plano.Passos[0].Bloqueios); n != 4 {
		t.Fatalf("bloqueios = %d: %v", n, plano.Passos[0].Bloqueios)
	}
	if plano.Passos[0].Estavel {
		t.Fatal("passo com COM fora não pode ser estável")
	}
}

func TestAlertaMargemApertada(t *testing.T) {
	tarefa := Tarefa{Nome: "apertada", Passos: []Passo{
		{Nome: "quase na borda", DuracaoS: 2, ComYCm: 13,
			ApoioLarguraCm: 44, ApoioProfundidadeCm: 30},
	}}
	plano, _ := Planejar(tarefa)
	if plano.Veredito != "atenção" || len(plano.Passos[0].Alertas) != 1 {
		t.Fatalf("plano = %+v", plano)
	}
}

func TestValidacao(t *testing.T) {
	for _, tarefa := range []Tarefa{
		{},
		{Nome: "x"},
		{Nome: "x", MassaCargaKg: 500, Passos: []Passo{{Nome: "p", DuracaoS: 1, ApoioLarguraCm: 10, ApoioProfundidadeCm: 10}}},
		{Nome: "x", Passos: []Passo{{Nome: "p", DuracaoS: 0, ApoioLarguraCm: 10, ApoioProfundidadeCm: 10}}},
	} {
		if _, err := Planejar(tarefa); err == nil {
			t.Fatalf("tarefa inválida aceita: %+v", tarefa)
		}
	}
}

func TestGraficoDeterministico(t *testing.T) {
	if GraficoSVG() != GraficoSVG() {
		t.Fatal("gráfico não determinístico")
	}
	if !strings.Contains(GraficoSVG(), "COM visto de cima") {
		t.Fatal("gráfico sem trajetória do COM")
	}
}
