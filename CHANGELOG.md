# Changelog

## 1.0.0 — 2026-12-15

- Lançamento do ARA 812 — Game Design: mecânicas, níveis e balanceamento
  de jogos, 100% local (Go, só stdlib).
- Balanceamento de combate: DPS esperado com crítico/precisão, mitigação
  por armadura `armadura/(armadura+100)`, tempo para derrotar e tabela de
  dificuldade pela fração de vida perdida.
- Curvas de progressão 1–20 (XP quadrática, vida e dano com termo suave)
  e `grafico.svg` gerado pelo próprio código.
- Simulação Monte Carlo determinística (xorshift64* com semente):
  encontros por rodadas e economia de loot/ouro por vitória.
- Masmorra procedural em grade (salas + corredores em L + portas) com
  conectividade verificada por BFS e saída no tile mais distante.
- Interface web "mesa do mestre de RPG" em 127.0.0.1:8120: escudo com
  tabelas, mapa quadriculado interativo, bandeja de dados roláveis,
  fichas de encontro e balanceador via API JSON.
- CLI: `demo`, `balancear`, `masmorra --semente N`, `grafico`, `serve`.
