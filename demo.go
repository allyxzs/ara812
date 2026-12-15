package main

import (
	"fmt"
	"strings"
)

// Dados fixos da demonstração: herói nível 10, quatro encontros em
// escada de dificuldade, tabela de loot e masmorra de semente 812.
// A demo é determinística e offline — mesmos números em qualquer máquina.

func heroiDemo() Combatente {
	return Combatente{
		Nome: "Lia, a Ladina", Nivel: 10, Vida: 850,
		DanoMin: 42, DanoMax: 68, AtaquesPorSegundo: 1.4,
		ChanceCritico: 0.18, MultiplicadorCritico: 1.8,
		Precisao: 0.92, Armadura: 60,
	}
}

func encontrosDemo() []Encontro {
	return []Encontro{
		{Nome: "Rato de esgoto", XP: 45, OuroMin: 2, OuroMax: 8, Inimigo: Combatente{
			Nome: "Rato de esgoto", Nivel: 8, Vida: 180, DanoMin: 6, DanoMax: 12,
			AtaquesPorSegundo: 1.6, ChanceCritico: 0.05, MultiplicadorCritico: 1.5, Precisao: 0.85, Armadura: 10}},
		{Nome: "Goblin saqueador", XP: 120, OuroMin: 15, OuroMax: 40, Inimigo: Combatente{
			Nome: "Goblin saqueador", Nivel: 10, Vida: 420, DanoMin: 14, DanoMax: 24,
			AtaquesPorSegundo: 1.2, ChanceCritico: 0.10, MultiplicadorCritico: 1.6, Precisao: 0.88, Armadura: 25}},
		{Nome: "Ogromago da ponte", XP: 340, OuroMin: 80, OuroMax: 160, Inimigo: Combatente{
			Nome: "Ogromago da ponte", Nivel: 12, Vida: 1150, DanoMin: 30, DanoMax: 52,
			AtaquesPorSegundo: 0.8, ChanceCritico: 0.12, MultiplicadorCritico: 1.7, Precisao: 0.86, Armadura: 45}},
		{Nome: "Dragão filhote", XP: 900, OuroMin: 300, OuroMax: 650, Inimigo: Combatente{
			Nome: "Dragão filhote", Nivel: 14, Vida: 2000, DanoMin: 28, DanoMax: 48,
			AtaquesPorSegundo: 0.7, ChanceCritico: 0.15, MultiplicadorCritico: 2.0, Precisao: 0.90, Armadura: 80}},
	}
}

func lootDemo() []ItemLoot {
	return []ItemLoot{
		{Nome: "Poção de cura", Chance: 0.35, ValorMin: 20, ValorMax: 20},
		{Nome: "Gema bruta", Chance: 0.12, ValorMin: 60, ValorMax: 140},
		{Nome: "Pergaminho", Chance: 0.08, ValorMin: 90, ValorMax: 90},
		{Nome: "Espada runada", Chance: 0.02, ValorMin: 450, ValorMax: 700},
	}
}

const sementeDemo = 812

type ResumoDemo struct {
	Heroi      Combatente          `json:"heroi"`
	DPSBruto   float64             `json:"dps_bruto_heroi"`
	Encontros  []AvaliacaoEncontro `json:"encontros"`
	MonteCarlo ResultadoMonteCarlo `json:"monte_carlo_ogromago"`
	Curvas     []PontoCurva        `json:"curvas_1_20"`
	Masmorra   Masmorra            `json:"masmorra"`
}

func resumoDemo() ResumoDemo {
	heroi := heroiDemo()
	encontros := encontrosDemo()
	avaliacoes := make([]AvaliacaoEncontro, len(encontros))
	for i, e := range encontros {
		avaliacoes[i] = AvaliarEncontro(heroi, e)
	}
	return ResumoDemo{
		Heroi:      heroi,
		DPSBruto:   heroi.DPSBruto(),
		Encontros:  avaliacoes,
		MonteCarlo: SimularEncontros(heroi, encontros[2], lootDemo(), 10000, sementeDemo),
		Curvas:     CurvasProgressao(20),
		Masmorra:   GerarMasmorra(sementeDemo, 44, 26, 220),
	}
}

func rodarDemo() string {
	r := resumoDemo()
	var b strings.Builder
	b.WriteString("ARA 812 — Game Design · sessão de demonstração na mesa do mestre\n")
	b.WriteString("Mecânicas, níveis e balanceamento — 100% local, semente fixa 812.\n\n")
	fmt.Fprintf(&b, "Herói: %s (nível %d) · vida %.0f · dano %.0f–%.0f · %.1f ataques/s\n",
		r.Heroi.Nome, r.Heroi.Nivel, r.Heroi.Vida, r.Heroi.DanoMin, r.Heroi.DanoMax, r.Heroi.AtaquesPorSegundo)
	fmt.Fprintf(&b, "DPS bruto esperado: %.1f (crítico %.0f%% ×%.1f, precisão %.0f%%)\n\n",
		r.DPSBruto, r.Heroi.ChanceCritico*100, r.Heroi.MultiplicadorCritico, r.Heroi.Precisao*100)

	b.WriteString("Tabela de dificuldade (dano sofrido esperado × vida do herói):\n")
	for _, a := range r.Encontros {
		fmt.Fprintf(&b, "  %-20s DPS efetivo %6.1f · derrotar em %5.1fs · sofre %6.1f (%4.1f%% da vida) · %s · %d XP · %.1f ouro\n",
			a.Encontro, a.DPSEfetivoHeroi, a.TempoDerrotarSeg, a.DanoEsperadoSofr,
			a.FracaoVidaPerdida*100, a.Dificuldade, a.XP, a.OuroEsperado)
	}

	mc := r.MonteCarlo
	fmt.Fprintf(&b, "\nMonte Carlo × Ogromago da ponte: %d lutas, semente %d\n", mc.Simulacoes, mc.Semente)
	fmt.Fprintf(&b, "  vitórias %d (%.1f%%) · rodadas médias %.2f · vida restante média %.1f\n",
		mc.Vitorias, mc.TaxaVitoria*100, mc.RodadasMedias, mc.VidaRestanteMed)
	fmt.Fprintf(&b, "  economia por vitória: %.1f de ouro + %.1f em loot\n", mc.OuroMedioVitoria, mc.ValorLootMedio)
	for _, nome := range OrdenarDrops(mc.DropsMedios) {
		fmt.Fprintf(&b, "    drop %-16s %.3f por vitória\n", nome, mc.DropsMedios[nome])
	}

	c20 := r.Curvas[19]
	c10 := r.Curvas[9]
	fmt.Fprintf(&b, "\nCurvas de progressão: nível 10 = %d XP, vida %.0f, dano médio %.1f · nível 20 = %d XP, vida %.0f, dano médio %.1f\n",
		c10.XP, c10.Vida, c10.DanoMedio, c20.XP, c20.Vida, c20.DanoMedio)

	m := r.Masmorra
	fmt.Fprintf(&b, "\nMasmorra procedural (semente %d, %d×%d): %d salas, %d tiles de chão, conectada=%v, caminho entrada→saída %d passos\n",
		m.Semente, m.Largura, m.Altura, len(m.Salas), m.TilesChao, m.Conectada, m.DistanciaMax)
	b.WriteString(m.Texto())
	b.WriteString("\nE = entrada · S = saída (tile mais distante por BFS) · + = porta · # = parede\n")
	return b.String()
}
