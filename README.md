# ARA 812 — Game Design

![Demonstração do ARA 812: o d20 rola na bandeja da mesa do mestre e para no 20](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo do ARA 812: um d20 vinho com o número 20">

**Role o d20, confira o DPS — a mesa decide com números.**

Mecânicas, níveis e balanceamento de jogos numa ferramenta **100% local e
privada**: balanceamento de combate (DPS, tempo para derrotar, tabela de
dificuldade), curvas de progressão, simulação Monte Carlo determinística
com economia de loot e gerador procedural de masmorra com conectividade
verificada por BFS. Go, só biblioteca padrão, zero dependências, nada sai
da sua máquina.

![A mesa do mestre: escudo com tabelas, mapa quadriculado da masmorra, bandeja de dados e ficha do Ogromago](assets/print.png)

## O que ele faz

- **Balanceamento de combate** — DPS esperado com dano médio, ataques/s,
  precisão e fator crítico; mitigação por armadura
  `armadura/(armadura+100)` (100 de armadura corta metade, nunca chega a
  100%); tempo para derrotar (TTK) e dano sofrido esperado.
- **Tabela de dificuldade** — cada encontro é classificado pela fração da
  vida do herói que ele cobra: trivial, fácil, equilibrado, difícil,
  quase mortal ou mortal (rever números).
- **Curvas de progressão** — XP acumulado, vida e dano médio dos níveis
  1–20, com fórmulas fechadas e gráfico SVG gerado pelo próprio código.
- **Monte Carlo determinístico** — lutas por rodadas com RNG próprio
  (xorshift64*) e semente: mesma semente, mesmo resultado, em qualquer
  máquina. Inclui economia de loot (chance de drop, valor médio, ouro).
- **Masmorra procedural** — salas retangulares sem sobreposição ligadas
  por corredores em L (com laço), portas onde o corredor encosta na sala,
  e verificação de conectividade por BFS: a saída é o tile alcançável
  mais distante da entrada.

## Demonstração (valores conferidos)

`./bin/ara812 demo` roda a sessão fixa: Lia, a Ladina (nível 10, vida 850,
dano 42–68, 1,4 ataques/s, crítico 18% ×1,8, precisão 92%) contra quatro
encontros em escada de dificuldade. Saída real:

```
DPS bruto esperado: 81.0 (crítico 18% ×1.8, precisão 92%)

Tabela de dificuldade (dano sofrido esperado × vida do herói):
  Rato de esgoto       DPS efetivo   73.7 · derrotar em   2.4s · sofre   19.2 ( 2.3% da vida) · trivial · 45 XP · 5.0 ouro
  Goblin saqueador     DPS efetivo   64.8 · derrotar em   6.5s · sofre   86.1 (10.1% da vida) · fácil · 120 XP · 27.5 ouro
  Ogromago da ponte    DPS efetivo   55.9 · derrotar em  20.6s · sofre  393.2 (46.3% da vida) · equilibrado · 340 XP · 120.0 ouro
  Dragão filhote       DPS efetivo   45.0 · derrotar em  44.4s · sofre  764.4 (89.9% da vida) · quase mortal · 900 XP · 475.0 ouro

Monte Carlo × Ogromago da ponte: 10000 lutas, semente 812
  vitórias 10000 (100.0%) · rodadas médias 21.19 · vida restante média 464.1
  economia por vitória: 120.1 de ouro + 38.8 em loot
    drop Espada runada    0.021 por vitória
    drop Gema bruta       0.123 por vitória
    drop Pergaminho       0.080 por vitória
    drop Poção de cura    0.357 por vitória

Curvas de progressão: nível 10 = 7200 XP, vida 840, dano médio 100.8 · nível 20 = 26600 XP, vida 2036, dano médio 263.9

Masmorra procedural (semente 812, 44×26): 12 salas, 545 tiles de chão, conectada=true, caminho entrada→saída 49 passos
```

Repare na leitura de design: o Ogromago é "equilibrado" no papel (cobra
46,3% da vida) e o Monte Carlo confirma — a Lia sempre vence, mas sai com
464,1 de vida média. Já o Dragão filhote cobra 89,9%: é chefe de grupo ou
pedido de revisão de números, não encontro solo.

![Curvas de progressão dos níveis 1 a 20: XP acumulado, vida e dano médio](assets/grafico.svg)

## Como rodar

Requer Go 1.22+. O lançador compila na primeira chamada.

```sh
./bin/ara812 demo                 # sessão de demonstração determinística
./bin/ara812 serve                # mesa do mestre em http://127.0.0.1:8120
./bin/ara812 grafico              # regenera assets/grafico.svg
./bin/ara812 masmorra --semente 42
./bin/ara812 balancear --vida 1150 --dano-min 30 --dano-max 52 --aps 0.8 --armadura 45
./bin/ara812 balancear --ficha exemplo/ficha-exemplo.json
./bin/ara812 --help
```

`balancear` aceita ainda `--nome`, `--crit`, `--precisao`,
`--simulacoes` (0 desliga o Monte Carlo) e `--semente`. A ficha de
exemplo em `exemplo/ficha-exemplo.json` traz herói, encontros e loot no
formato que o comando lê — copie e ajuste para o seu jogo.

## Interface web — a mesa do mestre

`./bin/ara812 serve` abre, **só em 127.0.0.1:8120**, uma mesa de mestre de
RPG: escudo dobrado com a tabela de dificuldade e o resumo do Monte Carlo
colados nos painéis, mapa quadriculado da masmorra (gere outra por
semente), bandeja de dados poliédricos roláveis (d4–d100, com crítico e
falha crítica no d20), fichas dos quatro encontros e um balanceador que
consulta a API local. HTML/CSS/JS inline, sem CDN e sem fonte externa.

## API JSON (local)

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara812",...}` |
| `GET /api/demo` | herói, encontros avaliados, Monte Carlo, curvas 1–20 e masmorra |
| `GET /api/masmorra?semente=N` | grade, salas, tiles, conectividade e distância BFS |
| `POST /api/balancear` | ficha JSON do inimigo → avaliação do encontro contra a Lia |

## Testes

```sh
make test    # go vet + go test (17 testes: núcleo, demo, gráfico e servidor)
make check   # testes + grafico byte a byte + demo/masmorra/balancear
```

Os testes cobrem DPS/mitigação/TTK com valores calculados à mão, escada
de dificuldade, curvas monotônicas, Monte Carlo determinístico e
economia de loot, masmorra conectada em várias sementes, salas sem
sobreposição e as rotas HTTP (`/api/health`, `/api/demo`,
`/api/masmorra`, `/api/balancear`).

## Privacidade

Tudo roda na sua máquina: o servidor escuta apenas em `127.0.0.1`, não há
rede externa, telemetria nem dependências. Suas fichas e masmorras não
saem da mesa.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
