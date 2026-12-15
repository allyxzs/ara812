package main

import (
	"math"
	"strings"
	"testing"
)

func perto(t *testing.T, nome string, obtido, esperado, tol float64) {
	t.Helper()
	if math.Abs(obtido-esperado) > tol {
		t.Errorf("%s: obtido %.4f, esperado %.4f (±%.4f)", nome, obtido, esperado, tol)
	}
}

func TestDPSBruto(t *testing.T) {
	// média 55 × 1.4 × 0.92 × (1+0.18×0.8) = 55×1.4×0.92×1.144
	perto(t, "DPS bruto da Lia", heroiDemo().DPSBruto(), 55*1.4*0.92*1.144, 0.001)
}

func TestMitigacao(t *testing.T) {
	perto(t, "0 de armadura", Mitigacao(0), 0, 1e-9)
	perto(t, "100 de armadura", Mitigacao(100), 0.5, 1e-9)
	perto(t, "300 de armadura", Mitigacao(300), 0.75, 1e-9)
	if Mitigacao(100000) >= 1 {
		t.Error("mitigação nunca deve chegar a 100%")
	}
}

func TestTempoParaDerrotar(t *testing.T) {
	heroi := heroiDemo()
	rato := encontrosDemo()[0].Inimigo
	ttk := TempoParaDerrotar(heroi, rato)
	// DPS efetivo contra armadura 10: bruto × (1-10/110)
	esperado := 180 / (heroi.DPSBruto() * (1 - 10.0/110))
	perto(t, "TTK do rato", ttk, esperado, 0.001)
	if ttk <= 0 || ttk > 5 {
		t.Errorf("rato deveria cair rápido, TTK=%.2fs", ttk)
	}
}

func TestEscadaDeDificuldade(t *testing.T) {
	heroi := heroiDemo()
	anterior := -1.0
	for _, e := range encontrosDemo() {
		a := AvaliarEncontro(heroi, e)
		if a.FracaoVidaPerdida <= anterior {
			t.Errorf("encontros fora da escada: %s com %.3f depois de %.3f", e.Nome, a.FracaoVidaPerdida, anterior)
		}
		anterior = a.FracaoVidaPerdida
	}
	primeiro := AvaliarEncontro(heroi, encontrosDemo()[0])
	if primeiro.Dificuldade != "trivial" {
		t.Errorf("rato deveria ser trivial, veio %q", primeiro.Dificuldade)
	}
}

func TestClassificarDificuldade(t *testing.T) {
	casos := map[float64]string{0.05: "trivial", 0.2: "fácil", 0.4: "equilibrado",
		0.7: "difícil", 0.9: "quase mortal", 1.2: "mortal (rever números)"}
	for fracao, esperado := range casos {
		if obtido := ClassificarDificuldade(fracao); obtido != esperado {
			t.Errorf("fração %.2f: obtido %q, esperado %q", fracao, obtido, esperado)
		}
	}
}

func TestCurvasProgressao(t *testing.T) {
	if XPParaNivel(1) != 0 {
		t.Error("nível 1 começa com 0 XP")
	}
	pontos := CurvasProgressao(20)
	if len(pontos) != 20 {
		t.Fatalf("esperava 20 pontos, veio %d", len(pontos))
	}
	for i := 1; i < len(pontos); i++ {
		if pontos[i].XP <= pontos[i-1].XP || pontos[i].Vida <= pontos[i-1].Vida || pontos[i].DanoMedio <= pontos[i-1].DanoMedio {
			t.Errorf("curvas devem crescer sempre (nível %d)", pontos[i].Nivel)
		}
	}
	if pontos[19].XP != 60*400+140*20-200 {
		t.Errorf("XP do nível 20 inesperado: %d", pontos[19].XP)
	}
}

func TestMonteCarloDeterministico(t *testing.T) {
	heroi := heroiDemo()
	ogro := encontrosDemo()[2]
	a := SimularEncontros(heroi, ogro, lootDemo(), 2000, 812)
	b := SimularEncontros(heroi, ogro, lootDemo(), 2000, 812)
	if a.Vitorias != b.Vitorias || a.RodadasMedias != b.RodadasMedias || a.OuroMedioVitoria != b.OuroMedioVitoria {
		t.Error("mesma semente deve dar o mesmo resultado")
	}
	if a.TaxaVitoria <= 0.5 || a.TaxaVitoria > 1 {
		t.Errorf("taxa de vitória do Ogromago fora do esperado: %.3f", a.TaxaVitoria)
	}
	// economia: ouro médio perto do centro de 80–160
	perto(t, "ouro médio", a.OuroMedioVitoria, 120, 8)
	// drop de 35% deve aparecer perto de 0.35/vitória
	perto(t, "drop poção", a.DropsMedios["Poção de cura"], 0.35, 0.05)
}

func TestMonteCarloInimigoImpossivel(t *testing.T) {
	heroi := heroiDemo()
	chefe := Encontro{Nome: "Impossível", OuroMin: 0, OuroMax: 0, Inimigo: Combatente{
		Nome: "Impossível", Vida: 100000, DanoMin: 500, DanoMax: 600,
		AtaquesPorSegundo: 2, ChanceCritico: 0, MultiplicadorCritico: 1.5, Precisao: 1, Armadura: 0}}
	res := SimularEncontros(heroi, chefe, nil, 100, 7)
	if res.Vitorias != 0 {
		t.Errorf("ninguém vence o impossível, vitórias=%d", res.Vitorias)
	}
}

func TestMasmorraConectadaEDeterministica(t *testing.T) {
	for _, semente := range []uint64{1, 42, 812, 2026, 99999} {
		m := GerarMasmorra(semente, 44, 26, 80)
		if !m.Conectada {
			t.Errorf("semente %d: masmorra desconectada", semente)
		}
		if len(m.Salas) < 5 {
			t.Errorf("semente %d: só %d salas", semente, len(m.Salas))
		}
		if len(m.Grade) != 26 || len(m.Grade[0]) != 44 {
			t.Errorf("semente %d: grade com tamanho errado", semente)
		}
		if m.DistanciaMax <= 0 {
			t.Errorf("semente %d: saída colada na entrada", semente)
		}
	}
	a := GerarMasmorra(812, 44, 26, 80)
	b := GerarMasmorra(812, 44, 26, 80)
	if a.Texto() != b.Texto() {
		t.Error("mesma semente deve gerar a mesma masmorra")
	}
	if !strings.Contains(a.Texto(), "E") || !strings.Contains(a.Texto(), "S") {
		t.Error("mapa deve marcar entrada e saída")
	}
}

func TestSalasNaoSobrepoem(t *testing.T) {
	m := GerarMasmorra(812, 44, 26, 80)
	for i := range m.Salas {
		for j := i + 1; j < len(m.Salas); j++ {
			a, b := m.Salas[i], m.Salas[j]
			if a.X < b.X+b.Largura && a.X+a.Largura > b.X && a.Y < b.Y+b.Altura && a.Y+a.Altura > b.Y {
				t.Errorf("salas %d e %d sobrepostas", i, j)
			}
		}
	}
}

func TestCarregarFichaExemplo(t *testing.T) {
	ficha, err := CarregarFicha("exemplo/ficha-exemplo.json")
	if err != nil {
		t.Fatal(err)
	}
	if ficha.Heroi.Nome != heroiDemo().Nome || len(ficha.Encontros) != 4 || len(ficha.Loot) != 4 {
		t.Errorf("ficha de exemplo divergiu da demo: %+v", ficha.Heroi)
	}
}

func TestDemoDeterministica(t *testing.T) {
	a, b := rodarDemo(), rodarDemo()
	if a != b {
		t.Error("demo deve ser byte a byte igual entre execuções")
	}
	for _, trecho := range []string{"ARA 812", "Monte Carlo", "Masmorra procedural", "conectada=true"} {
		if !strings.Contains(a, trecho) {
			t.Errorf("demo sem o trecho %q", trecho)
		}
	}
}

func TestGraficoDeterministico(t *testing.T) {
	a, b := graficoSVG(), graficoSVG()
	if a != b {
		t.Error("grafico.svg deve ser determinístico")
	}
	if !strings.HasPrefix(a, "<svg") || !strings.Contains(a, "Curvas de progressão") {
		t.Error("grafico.svg malformado")
	}
	if strings.Count(a, "<polyline") != 3 {
		t.Error("grafico deve ter 3 curvas")
	}
}
