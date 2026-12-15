package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

const versao = "1.0.0"

const ajuda = `ARA 812 — Game Design
Role o d20, confira o DPS: mecânicas, níveis e balanceamento de jogos, 100% local.

Uso:
  ara812 demo                    sessão de demonstração (determinística, semente 812)
  ara812 balancear [opções]      balanceia um encontro contra a heroína da demo
  ara812 balancear --ficha arq   balanceia todos os encontros de uma ficha JSON
  ara812 masmorra [--semente N]  gera masmorra procedural e confere conectividade (BFS)
  ara812 grafico [arquivo]       curvas de progressão em SVG (padrão: assets/grafico.svg)
  ara812 serve [porta]           mesa do mestre em http://127.0.0.1:8120 (só local)
  ara812 --version               mostra a versão
  ara812 --help                  esta ajuda

Opções de balancear: --vida --dano-min --dano-max --aps --crit --precisao
--armadura (inimigo) e --simulacoes/--semente para o Monte Carlo.
Exemplo: ./bin/ara812 balancear --vida 1150 --dano-min 30 --dano-max 52 --aps 0.8 --armadura 45
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 812 Game Design %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "balancear":
		if err := comandoBalancear(args[1:], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
	case "masmorra":
		if err := comandoMasmorra(args[1:], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
	case "serve", "servir":
		porta := 8120
		if len(args) > 1 {
			var p int
			if _, err := fmt.Sscanf(args[1], "%d", &p); err != nil || p < 1 || p > 65535 {
				fmt.Fprintln(os.Stderr, "erro: porta inválida:", args[1])
				os.Exit(2)
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "comando desconhecido:", args[0])
		io.WriteString(os.Stderr, ajuda)
		os.Exit(2)
	}
}

func comandoBalancear(args []string, saida io.Writer) error {
	fs := flag.NewFlagSet("balancear", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	ficha := fs.String("ficha", "", "arquivo JSON com heroi/encontros/loot")
	nome := fs.String("nome", "Inimigo de teste", "nome do inimigo")
	vida := fs.Float64("vida", 1150, "vida do inimigo")
	danoMin := fs.Float64("dano-min", 30, "dano mínimo")
	danoMax := fs.Float64("dano-max", 52, "dano máximo")
	aps := fs.Float64("aps", 0.8, "ataques por segundo")
	crit := fs.Float64("crit", 0.12, "chance de crítico (0..1)")
	precisao := fs.Float64("precisao", 0.86, "precisão (0..1)")
	armadura := fs.Float64("armadura", 45, "armadura do inimigo")
	simulacoes := fs.Int("simulacoes", 10000, "lutas do Monte Carlo (0 desliga)")
	semente := fs.Uint64("semente", sementeDemo, "semente do Monte Carlo")
	if err := fs.Parse(args); err != nil {
		return err
	}

	if *ficha != "" {
		dados, err := CarregarFicha(*ficha)
		if err != nil {
			return err
		}
		fmt.Fprintf(saida, "Ficha %s · herói %s (nível %d, DPS bruto %.1f)\n",
			*ficha, dados.Heroi.Nome, dados.Heroi.Nivel, dados.Heroi.DPSBruto())
		for _, e := range dados.Encontros {
			a := AvaliarEncontro(dados.Heroi, e)
			fmt.Fprintf(saida, "  %-22s derrotar em %5.1fs · sofre %6.1f (%4.1f%% da vida) · %s\n",
				a.Encontro, a.TempoDerrotarSeg, a.DanoEsperadoSofr, a.FracaoVidaPerdida*100, a.Dificuldade)
		}
		return nil
	}

	heroi := heroiDemo()
	inimigo := Combatente{
		Nome: *nome, Nivel: 10, Vida: *vida, DanoMin: *danoMin, DanoMax: *danoMax,
		AtaquesPorSegundo: *aps, ChanceCritico: *crit, MultiplicadorCritico: 1.7,
		Precisao: *precisao, Armadura: *armadura,
	}
	if err := inimigo.validar(); err != nil {
		return err
	}
	encontro := Encontro{Nome: *nome, Inimigo: inimigo, OuroMin: 80, OuroMax: 160}
	a := AvaliarEncontro(heroi, encontro)
	fmt.Fprintf(saida, "Balanceamento: %s (nível %d) × %s\n", heroi.Nome, heroi.Nivel, *nome)
	fmt.Fprintf(saida, "  DPS efetivo da heroína %.1f · tempo para derrotar %.1fs\n", a.DPSEfetivoHeroi, a.TempoDerrotarSeg)
	fmt.Fprintf(saida, "  DPS efetivo do inimigo %.1f · dano sofrido esperado %.1f (%.1f%% da vida)\n",
		a.DPSEfetivoInimigo, a.DanoEsperadoSofr, a.FracaoVidaPerdida*100)
	fmt.Fprintf(saida, "  dificuldade: %s\n", a.Dificuldade)
	if *simulacoes > 0 {
		mc := SimularEncontros(heroi, encontro, lootDemo(), *simulacoes, *semente)
		fmt.Fprintf(saida, "  Monte Carlo: %d lutas (semente %d) · vitórias %.1f%% · rodadas médias %.2f · vida restante média %.1f\n",
			mc.Simulacoes, mc.Semente, mc.TaxaVitoria*100, mc.RodadasMedias, mc.VidaRestanteMed)
	}
	return nil
}

func comandoMasmorra(args []string, saida io.Writer) error {
	fs := flag.NewFlagSet("masmorra", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	semente := fs.Uint64("semente", sementeDemo, "semente da geração")
	largura := fs.Int("largura", 44, "largura da grade")
	altura := fs.Int("altura", 26, "altura da grade")
	if err := fs.Parse(args); err != nil {
		return err
	}
	m := GerarMasmorra(*semente, *largura, *altura, 220)
	fmt.Fprintf(saida, "Masmorra procedural · semente %d · %d×%d · %d salas · %d tiles de chão\n",
		m.Semente, m.Largura, m.Altura, len(m.Salas), m.TilesChao)
	fmt.Fprintf(saida, "Conectividade (BFS): %v · caminho entrada→saída: %d passos\n", m.Conectada, m.DistanciaMax)
	fmt.Fprint(saida, m.Texto())
	fmt.Fprintln(saida, "E = entrada · S = saída · + = porta · # = parede")
	if !m.Conectada {
		return fmt.Errorf("masmorra desconectada (não deveria acontecer: corredores ligam todas as salas)")
	}
	return nil
}
