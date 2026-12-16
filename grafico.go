package main

import (
	"fmt"
	"strings"
)

// GraficoSVG: margem de equilíbrio por passo + trajetória do COM vista
// de cima sobre o polígono de apoio (determinístico, gerado pelo código).
func GraficoSVG() string {
	tarefa := TarefaDemo()
	plano := Demo()
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="880" height="470" viewBox="0 0 880 470">` + "\n")
	b.WriteString(`<rect width="100%" height="100%" fill="#f3e3c2"/>` + "\n")
	b.WriteString(`<text x="46" y="36" font-family="Georgia,serif" font-size="19" fill="#4a2f16">ARA 956 — equilíbrio do humanoide na tarefa simulada</text>` + "\n")
	// barras de margem (esquerda)
	base, topo := 380.0, 90.0
	maxMargem := 26.0
	for i, p := range plano.Passos {
		x := 70.0 + float64(i)*86
		h := (p.MargemCm / maxMargem) * (base - topo)
		cor := "#7a9b4e"
		if len(p.Bloqueios) > 0 {
			cor = "#b03a2e"
		} else if len(p.Alertas) > 0 {
			cor = "#d99a2b"
		}
		fmt.Fprintf(&b, "<rect x=\"%.0f\" y=\"%.1f\" width=\"52\" height=\"%.1f\" fill=\"%s\" rx=\"4\"/>\n", x, base-h, h, cor)
		fmt.Fprintf(&b, "<text x=\"%.0f\" y=\"%.1f\" font-family=\"Georgia,serif\" font-size=\"13\" fill=\"#4a2f16\">%.1f cm</text>\n", x+2, base-h-8, p.MargemCm)
		fmt.Fprintf(&b, "<text x=\"%.0f\" y=\"%.0f\" font-family=\"Georgia,serif\" font-size=\"12\" fill=\"#6b4a26\">passo %d</text>\n", x+2, base+20, i+1)
	}
	// linha da margem de atenção (3 cm)
	yAtencao := base - (MargemAtencaoCm/maxMargem)*(base-topo)
	fmt.Fprintf(&b, "<line x1=\"56\" y1=\"%.1f\" x2=\"500\" y2=\"%.1f\" stroke=\"#b03a2e\" stroke-dasharray=\"6 4\"/>\n", yAtencao, yAtencao)
	fmt.Fprintf(&b, "<text x=\"56\" y=\"%.1f\" font-family=\"Georgia,serif\" font-size=\"11\" fill=\"#b03a2e\">margem de atenção (3 cm)</text>\n", yAtencao-6)
	// trajetória do COM vista de cima (direita): apoio 60x64 cm de referência
	cx, cy, escala := 690.0, 235.0, 3.4
	fmt.Fprintf(&b, "<rect x=\"%.0f\" y=\"%.0f\" width=\"%.0f\" height=\"%.0f\" fill=\"#e8d3a8\" stroke=\"#8a6238\" stroke-width=\"2\" rx=\"10\"/>\n",
		cx-30*escala, cy-32*escala, 60*escala, 64*escala)
	b.WriteString(`<text x="588" y="112" font-family="Georgia,serif" font-size="13" fill="#4a2f16">COM visto de cima (polígono de apoio)</text>` + "\n")
	var pontos []string
	for _, p := range tarefa.Passos {
		pontos = append(pontos, fmt.Sprintf("%.1f,%.1f", cx+p.ComXCm*escala, cy-p.ComYCm*escala))
	}
	fmt.Fprintf(&b, "<polyline points=\"%s\" fill=\"none\" stroke=\"#8a4b1d\" stroke-width=\"2.5\" stroke-dasharray=\"5 4\"/>\n", strings.Join(pontos, " "))
	for i, p := range tarefa.Passos {
		x, y := cx+p.ComXCm*escala, cy-p.ComYCm*escala
		fmt.Fprintf(&b, "<circle cx=\"%.1f\" cy=\"%.1f\" r=\"11\" fill=\"#c98a3d\" stroke=\"#6b4a26\" stroke-width=\"2\"/>\n", x, y)
		fmt.Fprintf(&b, "<text x=\"%.1f\" y=\"%.1f\" text-anchor=\"middle\" font-family=\"Georgia,serif\" font-size=\"12\" fill=\"#fff7e8\">%d</text>\n", x, y+4, i+1)
	}
	fmt.Fprintf(&b, "<text x=\"46\" y=\"446\" font-family=\"Georgia,serif\" font-size=\"12\" fill=\"#6b4a26\">veredito da demo: %s · margem mínima %.1f cm · simulação rotulada, sem hardware real</text>\n",
		plano.Veredito, plano.MargemMinimaCm)
	b.WriteString("</svg>\n")
	return b.String()
}
