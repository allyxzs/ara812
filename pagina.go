package main

// paginaHTML: a MESA DE MESTRE DE RPG — escudo do mestre dobrado ao
// fundo com tabelas coladas, mapa quadriculado desenhado à mão no
// centro (a masmorra da demo, vinda da API), dados poliédricos
// roláveis à direita e fichas de personagem embaixo. Sem CDN, sem
// fonte externa: papel, tinta e couro em CSS puro.

const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 812 — Game Design · Mesa do Mestre</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; font-family: Georgia, "Times New Roman", serif; color:#2e2013;
    background: radial-gradient(ellipse at 50% 0%, #5a3d22 0%, #3c2812 55%, #2a1a0a 100%); min-height:100vh; }
  .mesa { max-width:1180px; margin:0 auto; padding:18px 16px 40px; }
  /* escudo do mestre: três painéis dobrados */
  .escudo { display:grid; grid-template-columns:1fr 1.6fr 1fr; gap:0; filter:drop-shadow(0 10px 14px rgba(0,0,0,.55)); }
  .painel { background:linear-gradient(160deg,#6e1423,#4d0d18 70%); color:#f3e2c2; padding:16px 18px;
    border:3px solid #2c0810; }
  .painel.esq { transform:perspective(700px) rotateY(14deg); transform-origin:right center; border-radius:10px 2px 2px 10px; }
  .painel.dir { transform:perspective(700px) rotateY(-14deg); transform-origin:left center; border-radius:2px 10px 10px 2px; }
  .painel.centro { border-radius:4px; text-align:center; }
  .painel h1 { margin:2px 0 2px; font-size:30px; letter-spacing:2px; font-variant:small-caps; }
  .painel .slogan { font-style:italic; color:#e8c98f; margin:0 0 8px; }
  .painel h3 { margin:0 0 6px; font-size:13px; letter-spacing:2px; text-transform:uppercase; color:#e8c98f;
    border-bottom:1px solid #a97b3f; padding-bottom:4px; }
  .painel table { width:100%; border-collapse:collapse; font-size:12.5px; }
  .painel td { padding:2.5px 2px; border-bottom:1px dotted rgba(232,201,143,.35); }
  .painel td:last-child { text-align:right; font-weight:bold; }
  .d20mini { font-size:34px; line-height:1; }
  /* mapa quadriculado */
  .mapa-wrap { margin-top:22px; background:#f3e9d2; border-radius:3px; padding:14px 16px 10px;
    box-shadow:0 12px 24px rgba(0,0,0,.5); transform:rotate(-.4deg);
    background-image:linear-gradient(#e2d3ac 1px,transparent 1px),linear-gradient(90deg,#e2d3ac 1px,transparent 1px);
    background-size:22px 22px; }
  .mapa-wrap h2 { margin:0 0 2px; font-size:19px; font-variant:small-caps; letter-spacing:1px; }
  .mapa-wrap p { margin:0 0 10px; font-size:13px; color:#6b543a; font-style:italic; }
  #mapa { display:grid; gap:0; width:fit-content; margin:0 auto; border:2px solid #3b2a18; }
  #mapa div { width:19px; height:19px; font-size:12px; text-align:center; line-height:19px; }
  .parede { background:#4a3823; } .chao { background:#efe3c4; } .porta { background:#c89b5a; }
  .entrada { background:#2e6b46; color:#fff; font-weight:bold; } .saida { background:#8a3324; color:#fff; font-weight:bold; }
  .controles { display:flex; gap:8px; justify-content:center; align-items:center; margin:12px 0 6px; flex-wrap:wrap; }
  label { font-size:13px; } input[type=number]{ width:90px; padding:5px 7px; font-family:inherit;
    border:1.5px solid #8a6d3f; border-radius:3px; background:#fffaf0; }
  button { font-family:inherit; cursor:pointer; border:2px solid #2c0810; border-radius:4px;
    background:linear-gradient(#8a1f33,#5e1220); color:#f3e2c2; padding:6px 14px; font-size:14px; }
  button:hover { background:linear-gradient(#a02740,#6e1423); }
  /* dados */
  .dados { margin-top:22px; display:flex; gap:14px; align-items:stretch; flex-wrap:wrap; }
  .bandeja { flex:1 1 420px; background:linear-gradient(150deg,#274b35,#17301f); border:6px solid #4a2f16;
    border-radius:12px; padding:14px; box-shadow:inset 0 0 30px rgba(0,0,0,.6),0 10px 20px rgba(0,0,0,.45); }
  .bandeja h2 { color:#e8c98f; margin:0 0 10px; font-size:17px; letter-spacing:2px; text-transform:uppercase; }
  .fileira-dados { display:flex; gap:10px; flex-wrap:wrap; }
  .dado { width:62px; height:62px; border-radius:12px; border:2px solid rgba(255,255,255,.35);
    color:#fff; font-size:17px; font-weight:bold; display:flex; flex-direction:column; align-items:center; justify-content:center;
    text-shadow:0 1px 2px rgba(0,0,0,.6); transition:transform .15s; }
  .dado small { font-size:10px; font-weight:normal; opacity:.85; }
  .dado:active { transform:scale(.92) rotate(-6deg); }
  .d4{background:#7a4a9e}.d6{background:#b03a2e}.d8{background:#1f6f8b}.d10{background:#c07a1a}
  .d12{background:#2e7d52}.d20{background:#5e1220}.d100{background:#3a3f8f}
  #rolagem { color:#f3e9d2; font-size:15px; margin-top:12px; min-height:22px; }
  #historico { color:#b9d2c0; font-size:12.5px; margin-top:4px; }
  /* fichas */
  .fichas { display:grid; grid-template-columns:repeat(auto-fit,minmax(240px,1fr)); gap:16px; margin-top:22px; }
  .ficha { background:#fdf6e0; border:1.5px solid #b39b62; border-radius:2px; padding:12px 14px;
    box-shadow:0 8px 16px rgba(0,0,0,.4); position:relative; }
  .ficha:nth-child(odd){ transform:rotate(-.7deg);} .ficha:nth-child(even){ transform:rotate(.6deg);}
  .ficha::before { content:""; position:absolute; top:-9px; left:50%; width:16px; height:16px; margin-left:-8px;
    border-radius:50%; background:radial-gradient(circle at 35% 35%,#e8c98f,#8a6d3f); box-shadow:0 2px 3px rgba(0,0,0,.5); }
  .ficha h3 { margin:4px 0 2px; font-size:17px; font-variant:small-caps; }
  .ficha .nivel { color:#8a3324; font-size:12.5px; letter-spacing:1px; text-transform:uppercase; }
  .atributos { display:grid; grid-template-columns:1fr 1fr; gap:3px 12px; font-size:13px; margin-top:8px; }
  .atributos b { float:right; }
  .veredito { margin-top:10px; padding:6px 8px; background:#f3e9d2; border-left:4px solid #8a3324; font-size:13px; }
  /* balanceador */
  .balanceador { margin-top:22px; background:#f3e9d2; border-radius:3px; padding:16px 18px;
    box-shadow:0 12px 24px rgba(0,0,0,.5); transform:rotate(.3deg); }
  .balanceador h2 { margin:0 0 4px; font-variant:small-caps; letter-spacing:1px; }
  .balanceador p { margin:0 0 12px; font-size:13.5px; color:#6b543a; }
  .grade-campos { display:grid; grid-template-columns:repeat(auto-fit,minmax(150px,1fr)); gap:10px; }
  .campo label { display:block; font-size:12px; text-transform:uppercase; letter-spacing:1px; color:#6b543a; margin-bottom:3px; }
  .campo input { width:100%; }
  #resultado { margin-top:14px; font-size:15px; background:#fdf6e0; border:1.5px dashed #8a6d3f; padding:10px 12px; display:none; }
  footer { text-align:center; color:#c9a86a; font-size:12.5px; margin-top:26px; font-style:italic; }
  @media (max-width:760px){ .escudo{grid-template-columns:1fr;} .painel.esq,.painel.dir{transform:none;} #mapa div{width:13px;height:13px;line-height:13px;font-size:9px;} }
</style>
</head>
<body>
<div class="mesa">
  <div class="escudo">
    <div class="painel esq">
      <h3>Tabela do mestre · dificuldade</h3>
      <table id="tab-dificuldade"><tr><td>carregando…</td></tr></table>
    </div>
    <div class="painel centro">
      <div class="d20mini">⬠</div>
      <h1>ARA 812 · Game Design</h1>
      <p class="slogan">Role o d20, confira o DPS — a mesa decide com números.</p>
      <div id="resumo-heroi">carregando a ficha da demo…</div>
    </div>
    <div class="painel dir">
      <h3>Monte Carlo · Ogromago</h3>
      <table id="tab-montecarlo"><tr><td>carregando…</td></tr></table>
    </div>
  </div>

  <section class="mapa-wrap">
    <h2>Mapa da masmorra <span id="mapa-info"></span></h2>
    <p>Desenhado à mão no papel quadriculado — mas gerado por algoritmo, com conectividade conferida por BFS. E = entrada, S = saída, + = porta.</p>
    <div id="mapa"></div>
    <div class="controles">
      <label>Semente <input type="number" id="semente" value="812" min="0"></label>
      <button id="btn-masmorra">Gerar outra masmorra</button>
      <button id="btn-aleatoria">Semente ao acaso</button>
    </div>
  </section>

  <div class="dados">
    <section class="bandeja">
      <h2>Bandeja de dados — clique para rolar</h2>
      <div class="fileira-dados" id="fileira-dados"></div>
      <div id="rolagem">Nenhuma rolagem ainda. O destino aguarda.</div>
      <div id="historico"></div>
    </section>
  </div>

  <section class="fichas" id="fichas"></section>

  <section class="balanceador">
    <h2>Balanceador de encontro</h2>
    <p>Ajuste a ficha do inimigo e veja, pela API local, quanto tempo a Lia leva para derrotá-lo e quanto da vida dela o encontro cobra.</p>
    <div class="grade-campos">
      <div class="campo"><label>Vida do inimigo</label><input type="number" id="b-vida" value="1150"></div>
      <div class="campo"><label>Dano mínimo</label><input type="number" id="b-dmin" value="30"></div>
      <div class="campo"><label>Dano máximo</label><input type="number" id="b-dmax" value="52"></div>
      <div class="campo"><label>Ataques/s</label><input type="number" id="b-aps" value="0.8" step="0.1"></div>
      <div class="campo"><label>Armadura</label><input type="number" id="b-arm" value="45"></div>
      <div class="campo"><label>Precisão (%)</label><input type="number" id="b-prec" value="86"></div>
    </div>
    <div class="controles" style="justify-content:flex-start">
      <button id="btn-balancear">Balancear encontro</button>
    </div>
    <div id="resultado"></div>
  </section>

  <footer>ARA 812 · ferramenta local e privada — nenhum dado sai desta máquina (127.0.0.1:8120).</footer>
</div>
<script>
const $ = id => document.getElementById(id);
const fmt = (n, casas=1) => n.toLocaleString("pt-BR",{minimumFractionDigits:casas,maximumFractionDigits:casas});

async function carregarDemo(){
  const r = await fetch("/api/demo"); const d = await r.json();
  $("resumo-heroi").innerHTML = "<b>"+d.heroi.nome+"</b> · nível "+d.heroi.nivel+" · vida "+d.heroi.vida+
    "<br>DPS bruto esperado: <b>"+fmt(d.dps_bruto_heroi)+"</b>";
  $("tab-dificuldade").innerHTML = d.encontros.map(e =>
    "<tr><td>"+e.encontro+"</td><td>"+fmt(e.tempo_derrotar_seg)+"s · "+e.dificuldade+"</td></tr>").join("");
  const mc = d.monte_carlo_ogromago;
  $("tab-montecarlo").innerHTML =
    "<tr><td>lutas simuladas</td><td>"+mc.simulacoes.toLocaleString("pt-BR")+"</td></tr>"+
    "<tr><td>vitórias</td><td>"+fmt(mc.taxa_vitoria*100)+"%</td></tr>"+
    "<tr><td>rodadas médias</td><td>"+fmt(mc.rodadas_medias,2)+"</td></tr>"+
    "<tr><td>vida restante média</td><td>"+fmt(mc.vida_restante_media)+"</td></tr>"+
    "<tr><td>ouro/vitória</td><td>"+fmt(mc.ouro_medio_por_vitoria)+"</td></tr>"+
    "<tr><td>loot/vitória</td><td>"+fmt(mc.valor_loot_medio_por_vitoria)+"</td></tr>";
  $("fichas").innerHTML = d.encontros.map(e =>
    '<article class="ficha"><h3>'+e.encontro+'</h3><div class="nivel">encontro · '+e.dificuldade+'</div>'+
    '<div class="atributos"><span>DPS da Lia <b>'+fmt(e.dps_efetivo_heroi)+'</b></span>'+
    '<span>derrotar em <b>'+fmt(e.tempo_derrotar_seg)+'s</b></span>'+
    '<span>DPS do inimigo <b>'+fmt(e.dps_efetivo_inimigo)+'</b></span>'+
    '<span>dano sofrido <b>'+fmt(e.dano_esperado_sofrido)+'</b></span>'+
    '<span>vida perdida <b>'+fmt(e.fracao_vida_perdida*100)+'%</b></span>'+
    '<span>recompensa <b>'+e.xp+' XP</b></span></div>'+
    '<div class="veredito">Veredito do mestre: encontro <b>'+e.dificuldade+'</b> para a Lia nível 10.</div></article>').join("");
  desenharMasmorra(d.masmorra);
}
function desenharMasmorra(m){
  $("mapa-info").textContent = "· semente "+m.semente+" · "+m.salas.length+" salas · "+
    m.tiles_chao+" tiles · conectada: "+(m.conectada?"sim":"NÃO")+" · entrada→saída "+m.distancia_max_bfs+" passos";
  const mapa = $("mapa");
  mapa.style.gridTemplateColumns = "repeat("+m.largura+", auto)";
  let html = "";
  m.grade.forEach((linha,y)=>{ [...linha].forEach((c,x)=>{
    let classe = c==="#"?"parede":c==="+"?"porta":"chao", texto = c==="+"?"+":"";
    if(x===m.entrada_x&&y===m.entrada_y){classe="entrada";texto="E";}
    if(x===m.saida_x&&y===m.saida_y){classe="saida";texto="S";}
    html += '<div class="'+classe+'">'+texto+"</div>";
  });});
  mapa.innerHTML = html;
}
$("btn-masmorra").onclick = async ()=>{
  const s = $("semente").value || "812";
  const r = await fetch("/api/masmorra?semente="+encodeURIComponent(s));
  desenharMasmorra(await r.json());
};
$("btn-aleatoria").onclick = ()=>{ $("semente").value = Math.floor(Math.random()*100000); $("btn-masmorra").click(); };

const historico = [];
[4,6,8,10,12,20,100].forEach(lados=>{
  const b = document.createElement("button");
  b.className = "dado d"+lados;
  b.innerHTML = "d"+lados+"<small>rolar</small>";
  b.onclick = ()=>{
    const v = 1+Math.floor(Math.random()*lados);
    let extra = "";
    if(lados===20&&v===20) extra=" — CRÍTICO! A mesa inteira levanta.";
    if(lados===20&&v===1) extra=" — falha crítica… o mestre sorri.";
    $("rolagem").innerHTML = "d"+lados+" rolou <b>"+v+"</b>"+extra;
    historico.unshift("d"+lados+"="+v);
    $("historico").textContent = "últimas rolagens: "+historico.slice(0,10).join(" · ");
  };
  $("fileira-dados").appendChild(b);
});

$("btn-balancear").onclick = async ()=>{
  const corpo = { nome:"Inimigo do balanceador",
    vida:+$("b-vida").value, dano_min:+$("b-dmin").value, dano_max:+$("b-dmax").value,
    ataques_por_segundo:+$("b-aps").value, armadura:+$("b-arm").value,
    precisao:+$("b-prec").value/100, chance_critico:0.1, multiplicador_critico:1.6, nivel:10 };
  const r = await fetch("/api/balancear",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(corpo)});
  const d = await r.json();
  const caixa = $("resultado"); caixa.style.display="block";
  if(!r.ok){ caixa.textContent = "Erro: "+(d.erro||r.status); return; }
  caixa.innerHTML = "DPS efetivo da Lia: <b>"+fmt(d.dps_efetivo_heroi)+"</b> · derrotar em <b>"+fmt(d.tempo_derrotar_seg)+
    "s</b> · dano sofrido esperado <b>"+fmt(d.dano_esperado_sofrido)+"</b> ("+fmt(d.fracao_vida_perdida*100)+
    "% da vida) · dificuldade: <b>"+d.dificuldade+"</b>";
};
carregarDemo();
</script>
</body>
</html>
`
