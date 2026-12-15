package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
)

// Núcleo do ARA 812 — Game Design: balanceamento de combate, curvas de
// progressão, simulação Monte Carlo determinística (semente própria,
// xorshift64*) e geração procedural de masmorra com verificação BFS.
// Tudo stdlib, tudo local, nenhum número vem de relógio ou rede.

type Combatente struct {
	Nome                 string  `json:"nome"`
	Nivel                int     `json:"nivel"`
	Vida                 float64 `json:"vida"`
	DanoMin              float64 `json:"dano_min"`
	DanoMax              float64 `json:"dano_max"`
	AtaquesPorSegundo    float64 `json:"ataques_por_segundo"`
	ChanceCritico        float64 `json:"chance_critico"`        // 0..1
	MultiplicadorCritico float64 `json:"multiplicador_critico"` // ex.: 1.8
	Precisao             float64 `json:"precisao"`              // 0..1
	Armadura             float64 `json:"armadura"`
}

func (c Combatente) validar() error {
	if c.Vida <= 0 || c.DanoMin < 0 || c.DanoMax < c.DanoMin || c.AtaquesPorSegundo <= 0 {
		return fmt.Errorf("ficha inválida de %q: vida/dano/ataques fora do intervalo", c.Nome)
	}
	if c.ChanceCritico < 0 || c.ChanceCritico > 1 || c.Precisao <= 0 || c.Precisao > 1 {
		return fmt.Errorf("ficha inválida de %q: chance/precisão devem ficar entre 0 e 1", c.Nome)
	}
	if c.MultiplicadorCritico < 1 {
		return fmt.Errorf("ficha inválida de %q: multiplicador crítico menor que 1", c.Nome)
	}
	return nil
}

// DPSBruto é o dano por segundo esperado antes da armadura do alvo:
// dano médio × ataques/s × precisão × fator crítico esperado.
func (c Combatente) DPSBruto() float64 {
	medio := (c.DanoMin + c.DanoMax) / 2
	fatorCrit := 1 + c.ChanceCritico*(c.MultiplicadorCritico-1)
	return medio * c.AtaquesPorSegundo * c.Precisao * fatorCrit
}

// Mitigacao: armadura/(armadura+100) — 100 de armadura corta metade,
// 300 corta 75%; nunca chega a 100%, como nos clássicos do gênero.
func Mitigacao(armadura float64) float64 {
	if armadura <= 0 {
		return 0
	}
	return armadura / (armadura + 100)
}

func (c Combatente) DPSEfetivo(alvo Combatente) float64 {
	return c.DPSBruto() * (1 - Mitigacao(alvo.Armadura))
}

// TempoParaDerrotar: segundos esperados para zerar a vida do alvo.
func TempoParaDerrotar(atacante, alvo Combatente) float64 {
	dps := atacante.DPSEfetivo(alvo)
	if dps <= 0 {
		return math.Inf(1)
	}
	return alvo.Vida / dps
}

type Encontro struct {
	Nome    string     `json:"nome"`
	Inimigo Combatente `json:"inimigo"`
	XP      int        `json:"xp"`
	OuroMin int        `json:"ouro_min"`
	OuroMax int        `json:"ouro_max"`
}

type AvaliacaoEncontro struct {
	Encontro          string  `json:"encontro"`
	DPSEfetivoHeroi   float64 `json:"dps_efetivo_heroi"`
	TempoDerrotarSeg  float64 `json:"tempo_derrotar_seg"`
	DPSEfetivoInimigo float64 `json:"dps_efetivo_inimigo"`
	DanoEsperadoSofr  float64 `json:"dano_esperado_sofrido"`
	FracaoVidaPerdida float64 `json:"fracao_vida_perdida"`
	Dificuldade       string  `json:"dificuldade"`
	XP                int     `json:"xp"`
	OuroEsperado      float64 `json:"ouro_esperado"`
}

// AvaliarEncontro cruza DPS dos dois lados: quanto tempo o herói leva,
// quanto dano sofre nesse tempo e que fração da vida isso representa.
func AvaliarEncontro(heroi Combatente, e Encontro) AvaliacaoEncontro {
	ttk := TempoParaDerrotar(heroi, e.Inimigo)
	dpsInimigo := e.Inimigo.DPSEfetivo(heroi)
	sofrido := dpsInimigo * ttk
	fracao := sofrido / heroi.Vida
	return AvaliacaoEncontro{
		Encontro:          e.Nome,
		DPSEfetivoHeroi:   heroi.DPSEfetivo(e.Inimigo),
		TempoDerrotarSeg:  ttk,
		DPSEfetivoInimigo: dpsInimigo,
		DanoEsperadoSofr:  sofrido,
		FracaoVidaPerdida: fracao,
		Dificuldade:       ClassificarDificuldade(fracao),
		XP:                e.XP,
		OuroEsperado:      float64(e.OuroMin+e.OuroMax) / 2,
	}
}

func ClassificarDificuldade(fracaoVida float64) string {
	switch {
	case fracaoVida < 0.10:
		return "trivial"
	case fracaoVida < 0.30:
		return "fácil"
	case fracaoVida < 0.55:
		return "equilibrado"
	case fracaoVida < 0.85:
		return "difícil"
	case fracaoVida < 1.0:
		return "quase mortal"
	default:
		return "mortal (rever números)"
	}
}

// ---- Curvas de progressão (níveis 1..20) ----

// XPParaNivel: XP acumulado para ALCANÇAR o nível n (quadrática suave).
func XPParaNivel(n int) int {
	if n <= 1 {
		return 0
	}
	return 60*n*n + 140*n - 200
}

func VidaNoNivel(n int) float64 { // base 140, +58/nível, +2,2/nível²
	return 140 + 58*float64(n-1) + 2.2*float64((n-1)*(n-1))
}

func DanoMedioNoNivel(n int) float64 { // base 14, +6,5/nível, +0,35/nível²
	return 14 + 6.5*float64(n-1) + 0.35*float64((n-1)*(n-1))
}

type PontoCurva struct {
	Nivel     int     `json:"nivel"`
	XP        int     `json:"xp_acumulado"`
	Vida      float64 `json:"vida"`
	DanoMedio float64 `json:"dano_medio"`
}

func CurvasProgressao(nivelMax int) []PontoCurva {
	if nivelMax < 1 {
		nivelMax = 1
	}
	if nivelMax > 60 {
		nivelMax = 60
	}
	pontos := make([]PontoCurva, 0, nivelMax)
	for n := 1; n <= nivelMax; n++ {
		pontos = append(pontos, PontoCurva{n, XPParaNivel(n), VidaNoNivel(n), DanoMedioNoNivel(n)})
	}
	return pontos
}

// ---- RNG determinístico (xorshift64*) ----

type RNG struct{ estado uint64 }

func NovoRNG(semente uint64) *RNG {
	if semente == 0 {
		semente = 0x9E3779B97F4A7C15
	}
	// mistura a semente para sementes vizinhas divergirem bem
	r := &RNG{estado: semente*0x2545F4914F6CDD1D + 0x9E3779B97F4A7C15}
	for i := 0; i < 8; i++ {
		r.proximo()
	}
	return r
}

func (r *RNG) proximo() uint64 {
	x := r.estado
	x ^= x >> 12
	x ^= x << 25
	x ^= x >> 27
	r.estado = x
	return x * 0x2545F4914F6CDD1D
}

// Float em [0,1)
func (r *RNG) Float() float64 { return float64(r.proximo()>>11) / (1 << 53) }

// Inteiro em [min, max] inclusive.
func (r *RNG) Inteiro(min, max int) int {
	if max <= min {
		return min
	}
	return min + int(r.proximo()%uint64(max-min+1))
}

func (r *RNG) Intervalo(min, max float64) float64 { return min + r.Float()*(max-min) }

// ---- Monte Carlo de encontros + economia de loot ----

type ItemLoot struct {
	Nome     string  `json:"nome"`
	Chance   float64 `json:"chance"` // 0..1 por vitória
	ValorMin int     `json:"valor_min"`
	ValorMax int     `json:"valor_max"`
}

type ResultadoMonteCarlo struct {
	Semente          uint64             `json:"semente"`
	Simulacoes       int                `json:"simulacoes"`
	Vitorias         int                `json:"vitorias"`
	TaxaVitoria      float64            `json:"taxa_vitoria"`
	RodadasMedias    float64            `json:"rodadas_medias"`
	VidaRestanteMed  float64            `json:"vida_restante_media"`
	OuroMedioVitoria float64            `json:"ouro_medio_por_vitoria"`
	DropsMedios      map[string]float64 `json:"drops_medios_por_vitoria"`
	ValorLootMedio   float64            `json:"valor_loot_medio_por_vitoria"`
}

// SimularEncontros roda combates por rodadas (1 rodada = 1s; ataques
// fracionários viram probabilidade do ataque extra) e, a cada vitória,
// sorteia ouro e loot. Mesma semente => mesmo resultado, sempre.
func SimularEncontros(heroi Combatente, e Encontro, loot []ItemLoot, simulacoes int, semente uint64) ResultadoMonteCarlo {
	if simulacoes < 1 {
		simulacoes = 1
	}
	rng := NovoRNG(semente)
	vitorias := 0
	somaRodadas, somaVida, somaOuro, somaValor := 0.0, 0.0, 0.0, 0.0
	drops := map[string]int{}
	for i := 0; i < simulacoes; i++ {
		vidaH, vidaI := heroi.Vida, e.Inimigo.Vida
		rodadas := 0
		for vidaH > 0 && vidaI > 0 && rodadas < 10000 {
			rodadas++
			vidaI -= danoDaRodada(rng, heroi, e.Inimigo)
			if vidaI <= 0 {
				break
			}
			vidaH -= danoDaRodada(rng, e.Inimigo, heroi)
		}
		somaRodadas += float64(rodadas)
		if vidaI <= 0 && vidaH > 0 {
			vitorias++
			somaVida += vidaH
			somaOuro += float64(rng.Inteiro(e.OuroMin, e.OuroMax))
			for _, item := range loot {
				if rng.Float() < item.Chance {
					drops[item.Nome]++
					somaValor += float64(rng.Inteiro(item.ValorMin, item.ValorMax))
				}
			}
		}
	}
	res := ResultadoMonteCarlo{
		Semente: semente, Simulacoes: simulacoes, Vitorias: vitorias,
		TaxaVitoria:   float64(vitorias) / float64(simulacoes),
		RodadasMedias: somaRodadas / float64(simulacoes),
		DropsMedios:   map[string]float64{},
	}
	if vitorias > 0 {
		res.VidaRestanteMed = somaVida / float64(vitorias)
		res.OuroMedioVitoria = somaOuro / float64(vitorias)
		res.ValorLootMedio = somaValor / float64(vitorias)
		for nome, qtd := range drops {
			res.DropsMedios[nome] = float64(qtd) / float64(vitorias)
		}
	}
	return res
}

func danoDaRodada(rng *RNG, atacante, alvo Combatente) float64 {
	inteiros := int(atacante.AtaquesPorSegundo)
	ataques := inteiros
	if rng.Float() < atacante.AtaquesPorSegundo-float64(inteiros) {
		ataques++
	}
	total := 0.0
	for a := 0; a < ataques; a++ {
		if rng.Float() >= atacante.Precisao {
			continue
		}
		dano := rng.Intervalo(atacante.DanoMin, atacante.DanoMax)
		if rng.Float() < atacante.ChanceCritico {
			dano *= atacante.MultiplicadorCritico
		}
		total += dano * (1 - Mitigacao(alvo.Armadura))
	}
	return total
}

// ---- Masmorra procedural ----

type Sala struct {
	X, Y, Largura, Altura int
}

func (s Sala) Centro() (int, int) { return s.X + s.Largura/2, s.Y + s.Altura/2 }

type Masmorra struct {
	Semente      uint64   `json:"semente"`
	Largura      int      `json:"largura"`
	Altura       int      `json:"altura"`
	Salas        []Sala   `json:"salas"`
	Grade        []string `json:"grade"` // '#'=parede '.'=chão '+'=porta
	TilesChao    int      `json:"tiles_chao"`
	Conectada    bool     `json:"conectada"`
	DistanciaMax int      `json:"distancia_max_bfs"`
	EntradaX     int      `json:"entrada_x"`
	EntradaY     int      `json:"entrada_y"`
	SaidaX       int      `json:"saida_x"`
	SaidaY       int      `json:"saida_y"`
}

// GerarMasmorra: salas retangulares sem sobreposição ligadas por
// corredores em L (cadeia + um laço extra), portas onde o corredor
// cruza a borda da sala. Conectividade conferida por BFS a partir da
// entrada; a saída é o tile alcançável mais distante.
func GerarMasmorra(semente uint64, largura, altura, tentativas int) Masmorra {
	if largura < 20 {
		largura = 20
	}
	if altura < 14 {
		altura = 14
	}
	if tentativas < 1 {
		tentativas = 60
	}
	rng := NovoRNG(semente)
	grade := make([][]byte, altura)
	for y := range grade {
		grade[y] = make([]byte, largura)
		for x := range grade[y] {
			grade[y][x] = '#'
		}
	}
	var salas []Sala
	for t := 0; t < tentativas && len(salas) < 12; t++ {
		l := rng.Inteiro(5, 10)
		a := rng.Inteiro(4, 7)
		x := rng.Inteiro(1, largura-l-2)
		y := rng.Inteiro(1, altura-a-2)
		nova := Sala{x, y, l, a}
		sobrepoe := false
		for _, s := range salas {
			if x-1 < s.X+s.Largura && x+l+1 > s.X && y-1 < s.Y+s.Altura && y+a+1 > s.Y {
				sobrepoe = true
				break
			}
		}
		if sobrepoe {
			continue
		}
		salas = append(salas, nova)
		for yy := y; yy < y+a; yy++ {
			for xx := x; xx < x+l; xx++ {
				grade[yy][xx] = '.'
			}
		}
	}
	// corredores: cadeia entre centros consecutivos + laço fechando o anel
	ligar := func(a, b Sala) {
		x1, y1 := a.Centro()
		x2, y2 := b.Centro()
		horizontalPrimeiro := rng.Float() < 0.5
		cavar := func(x, y int) {
			if grade[y][x] == '#' {
				grade[y][x] = '.'
			}
		}
		if horizontalPrimeiro {
			for x := min(x1, x2); x <= max(x1, x2); x++ {
				cavar(x, y1)
			}
			for y := min(y1, y2); y <= max(y1, y2); y++ {
				cavar(x2, y)
			}
		} else {
			for y := min(y1, y2); y <= max(y1, y2); y++ {
				cavar(x1, y)
			}
			for x := min(x1, x2); x <= max(x1, x2); x++ {
				cavar(x, y2)
			}
		}
	}
	for i := 1; i < len(salas); i++ {
		ligar(salas[i-1], salas[i])
	}
	if len(salas) > 3 {
		ligar(salas[len(salas)-1], salas[0])
	}
	// portas: chão de corredor encostado na borda de uma sala
	dentroDeSala := func(x, y int) bool {
		for _, s := range salas {
			if x >= s.X && x < s.X+s.Largura && y >= s.Y && y < s.Y+s.Altura {
				return true
			}
		}
		return false
	}
	for y := 1; y < altura-1; y++ {
		for x := 1; x < largura-1; x++ {
			if grade[y][x] != '.' || dentroDeSala(x, y) {
				continue
			}
			vizinhosSala := 0
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				if dentroDeSala(x+d[0], y+d[1]) {
					vizinhosSala++
				}
			}
			if vizinhosSala == 1 {
				grade[y][x] = '+'
			}
		}
	}
	tiles := 0
	for y := range grade {
		for x := range grade[y] {
			if grade[y][x] != '#' {
				tiles++
			}
		}
	}
	m := Masmorra{Semente: semente, Largura: largura, Altura: altura, Salas: salas, TilesChao: tiles}
	if len(salas) > 0 {
		m.EntradaX, m.EntradaY = salas[0].Centro()
		dist := bfs(grade, m.EntradaX, m.EntradaY)
		alcancados := 0
		for y := range grade {
			for x := range grade[y] {
				if grade[y][x] != '#' && dist[y][x] >= 0 {
					alcancados++
					if dist[y][x] > m.DistanciaMax {
						m.DistanciaMax = dist[y][x]
						m.SaidaX, m.SaidaY = x, y
					}
				}
			}
		}
		m.Conectada = alcancados == tiles
	}
	m.Grade = make([]string, altura)
	for y := range grade {
		m.Grade[y] = string(grade[y])
	}
	return m
}

func bfs(grade [][]byte, sx, sy int) [][]int {
	altura := len(grade)
	largura := len(grade[0])
	dist := make([][]int, altura)
	for y := range dist {
		dist[y] = make([]int, largura)
		for x := range dist[y] {
			dist[y][x] = -1
		}
	}
	fila := [][2]int{{sx, sy}}
	dist[sy][sx] = 0
	for len(fila) > 0 {
		atual := fila[0]
		fila = fila[1:]
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			nx, ny := atual[0]+d[0], atual[1]+d[1]
			if nx < 0 || ny < 0 || nx >= largura || ny >= altura {
				continue
			}
			if grade[ny][nx] == '#' || dist[ny][nx] >= 0 {
				continue
			}
			dist[ny][nx] = dist[atual[1]][atual[0]] + 1
			fila = append(fila, [2]int{nx, ny})
		}
	}
	return dist
}

func (m Masmorra) Texto() string {
	var b strings.Builder
	for y, linha := range m.Grade {
		bytes := []byte(linha)
		if y == m.EntradaY {
			bytes[m.EntradaX] = 'E'
		}
		if y == m.SaidaY {
			bytes[m.SaidaX] = 'S'
		}
		b.Write(bytes)
		b.WriteByte('\n')
	}
	return b.String()
}

// ---- Ficha em arquivo (exemplo/) ----

type FichaArquivo struct {
	Heroi     Combatente `json:"heroi"`
	Encontros []Encontro `json:"encontros"`
	Loot      []ItemLoot `json:"loot"`
}

func CarregarFicha(caminho string) (FichaArquivo, error) {
	dados, err := os.ReadFile(caminho)
	if err != nil {
		return FichaArquivo{}, err
	}
	var f FichaArquivo
	if err := json.Unmarshal(dados, &f); err != nil {
		return FichaArquivo{}, fmt.Errorf("JSON inválido em %s: %w", caminho, err)
	}
	if err := f.Heroi.validar(); err != nil {
		return FichaArquivo{}, err
	}
	for _, e := range f.Encontros {
		if err := e.Inimigo.validar(); err != nil {
			return FichaArquivo{}, err
		}
	}
	return f, nil
}

// OrdenarDrops devolve os nomes de loot em ordem alfabética (saída estável).
func OrdenarDrops(m map[string]float64) []string {
	nomes := make([]string, 0, len(m))
	for n := range m {
		nomes = append(nomes, n)
	}
	sort.Strings(nomes)
	return nomes
}
