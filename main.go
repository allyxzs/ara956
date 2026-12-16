package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

const Versao = "1.0.0"
const PortaPadrao = 9560

const ajuda = `ARA 956 — Robôs Humanoides (simulação rotulada, sem hardware real)
uso:
  ara956 demo                     plano determinístico offline
  ara956 planejar <arquivo.json>  avalia a tarefa do arquivo
  ara956 grafico [saida.svg]      margens e trajetória do COM (padrão: assets/grafico.svg)
  ara956 serve [--porta N]        página local em 127.0.0.1:9560
  ara956 --version`

func imprimir(plano Plano) {
	fmt.Printf("ARA 956 — Robôs Humanoides · %s\n", plano.Rotulo)
	fmt.Printf("tarefa: %s · carga %.0f kg · ref. %s\n", plano.Tarefa, plano.MassaCargaKg, plano.DataReferencia)
	for i, p := range plano.Passos {
		selo := "ok"
		if len(p.Bloqueios) > 0 {
			selo = "BLOQUEADO"
		} else if len(p.Alertas) > 0 {
			selo = "atenção"
		}
		fmt.Printf("  %d. %s — margem %.1f cm · %s\n", i+1, p.Nome, p.MargemCm, selo)
		for _, a := range p.Alertas {
			fmt.Printf("       alerta: %s\n", a)
		}
		for _, b := range p.Bloqueios {
			fmt.Printf("       bloqueio: %s\n", b)
		}
	}
	fmt.Printf("duração total: %.0f s · energia simulada: %.4f Wh\n", plano.DuracaoTotalS, plano.EnergiaTotalWh)
	fmt.Printf("margem mínima: %.1f cm no passo %q\n", plano.MargemMinimaCm, plano.PassoCritico)
	fmt.Printf("veredito: %s\n%s\n", plano.Veredito, plano.Leitura)
}

func main() {
	args := os.Args[1:]
	cmd := ""
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "", "-h", "--help", "ajuda":
		fmt.Println(ajuda)
	case "--version":
		fmt.Println("ara956", Versao)
	case "demo":
		imprimir(Demo())
	case "planejar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "uso: ara956 planejar <arquivo.json>")
			os.Exit(2)
		}
		bruto, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		var tarefa Tarefa
		if err := json.Unmarshal(bruto, &tarefa); err != nil {
			fmt.Fprintln(os.Stderr, "erro: JSON inválido:", err)
			os.Exit(1)
		}
		plano, err := Planejar(tarefa)
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		imprimir(plano)
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(GraficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		fmt.Println("grafico escrito em", destino)
	case "serve":
		porta := PortaPadrao
		for i, a := range args {
			if a == "--porta" && i+1 < len(args) {
				if v, err := strconv.Atoi(args[i+1]); err == nil {
					porta = v
				}
			}
		}
		if err := Servir(porta); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n%s\n", cmd, ajuda)
		os.Exit(2)
	}
}
