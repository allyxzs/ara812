package main

import (
	"fmt"
	"strings"
)

// graficoSVG desenha as curvas de progressão (XP acumulado, vida e dano
// médio por nível, cada uma normalizada pelo seu máximo) sobre papel
// quadriculado de mesa de mestre. Determinístico byte a byte.
func graficoSVG() string {
	const (
		largura, altura  = 820, 460
		margemE, margemD = 70, 150
		margemT, margemB = 78, 56
	)
	plotL := float64(largura - margemE - margemD)
	plotA := float64(altura - margemT - margemB)
	pontos := CurvasProgressao(20)
	maxXP := float64(pontos[19].XP)
	maxVida := pontos[19].Vida
	maxDano := pontos[19].DanoMedio

	x := func(nivel int) float64 { return float64(margemE) + plotL*float64(nivel-1)/19 }
	y := func(fracao float64) float64 { return float64(margemT) + plotA*(1-fracao) }

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", largura, altura, largura, altura)
	b.WriteString(`<rect width="820" height="460" fill="#f3e9d2"/>` + "\n")
	// papel quadriculado
	for gx := margemE; gx <= largura-margemD; gx += 25 {
		fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#d8c9a3" stroke-width="1"/>`+"\n", gx, margemT, gx, altura-margemB)
	}
	for gy := margemT; gy <= altura-margemB; gy += 25 {
		fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#d8c9a3" stroke-width="1"/>`+"\n", margemE, gy, largura-margemD, gy)
	}
	b.WriteString(`<text x="70" y="40" font-family="Georgia,serif" font-size="24" fill="#3b2a18">ARA 812 · Curvas de progressão (níveis 1–20)</text>` + "\n")
	b.WriteString(`<text x="70" y="62" font-family="Georgia,serif" font-size="13" fill="#6b543a">cada curva normalizada pelo valor do nível 20 · gerado pelo próprio código Go</text>` + "\n")

	series := []struct {
		nome   string
		cor    string
		valor  func(PontoCurva) float64
		rotulo string
	}{
		{"XP acumulado", "#8a3324", func(p PontoCurva) float64 { return float64(p.XP) / maxXP },
			fmt.Sprintf("XP acumulado · nv20 = %d", pontos[19].XP)},
		{"Vida", "#2e6b46", func(p PontoCurva) float64 { return p.Vida / maxVida },
			fmt.Sprintf("Vida · nv20 = %.0f", maxVida)},
		{"Dano médio", "#274b73", func(p PontoCurva) float64 { return p.DanoMedio / maxDano },
			fmt.Sprintf("Dano médio · nv20 = %.1f", maxDano)},
	}
	for i, s := range series {
		var pts strings.Builder
		for _, p := range pontos {
			fmt.Fprintf(&pts, "%.1f,%.1f ", x(p.Nivel), y(s.valor(p)))
		}
		fmt.Fprintf(&b, `<polyline points="%s" fill="none" stroke="%s" stroke-width="3" stroke-linejoin="round"/>`+"\n", strings.TrimSpace(pts.String()), s.cor)
		for _, p := range pontos {
			fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3" fill="%s"/>`+"\n", x(p.Nivel), y(s.valor(p)), s.cor)
		}
		ly := margemT + 20 + i*34
		fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="%s" stroke-width="3"/>`+"\n", largura-margemD+16, ly-4, largura-margemD+40, ly-4, s.cor)
		partes := strings.SplitN(s.rotulo, " · ", 2)
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="Georgia,serif" font-size="13" fill="#3b2a18">%s</text>`+"\n", largura-margemD+16, ly+14, partes[0])
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="Georgia,serif" font-size="12" fill="#6b543a">%s</text>`+"\n", largura-margemD+16, ly+30, partes[1])
	}
	// eixos e marcos
	fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#3b2a18" stroke-width="2"/>`+"\n", margemE, altura-margemB, largura-margemD, altura-margemB)
	for _, n := range []int{1, 5, 10, 15, 20} {
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-family="Georgia,serif" font-size="12" text-anchor="middle" fill="#3b2a18">nv %d</text>`+"\n", x(n), altura-margemB+20, n)
	}
	fmt.Fprintf(&b, `<text x="70" y="%d" font-family="Georgia,serif" font-size="12" fill="#6b543a">XP(n) = 60n² + 140n − 200 · vida e dano com termo quadrático suave — suba de nível sem quebrar a mesa.</text>`+"\n", altura-14)
	b.WriteString("</svg>\n")
	return b.String()
}
