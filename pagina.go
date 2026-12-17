package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1308 — Cultural Heritage Explorer</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#4a1040,transparent),radial-gradient(820px 520px at 112% 112%,#2b0a33,transparent),#140818;color:#ffeef9;overflow-x:hidden}
.stars{position:fixed;inset:0;z-index:0;pointer-events:none;opacity:.55}
.wrap{position:relative;z-index:1;max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(244,114,182,.35);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#fbcfe8;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#ec4899,#d946ef);color:#2b071e}
h1{font-size:clamp(30px,5vw,54px);margin:20px 0 4px;background:linear-gradient(90deg,#fff,#f9a8d4,#e879f9);-webkit-background-clip:text;background-clip:text;color:transparent}
.sub{color:#e7b8d8;max-width:760px;line-height:1.55}
.grid{display:grid;grid-template-columns:minmax(300px,1.35fr) minmax(260px,1fr);gap:18px;margin-top:22px}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.06);border:1px solid rgba(244,114,182,.28);border-radius:28px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.4)}
#sky{width:100%;height:auto;display:block}
.node{cursor:pointer}.node circle{transition:r .25s}
.node.dim{opacity:.25}.edge.dim{opacity:.06}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(128px,1fr));gap:14px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(244,114,182,.25);border-radius:20px;padding:16px}
.kpi b{font-size:34px;display:block;color:#fdf2f8}.kpi span{color:#f0a6cf;font-size:12px;text-transform:uppercase;letter-spacing:.08em}
.row{display:flex;flex-wrap:wrap;gap:8px 12px;justify-content:space-between;padding:12px 14px;border-radius:16px;background:rgba(255,255,255,.05);margin-top:10px;border-left:6px solid #ec4899;line-height:1.45}
.row.grey{border-color:#6b7280}.row small{color:#e7b8d8}
.tag{display:inline-block;border:1px solid rgba(244,114,182,.5);border-radius:999px;padding:2px 10px;margin:2px 4px 2px 0;font-size:13px;color:#fbcfe8}
textarea{width:100%;min-height:150px;border-radius:16px;border:1px solid rgba(244,114,182,.35);background:#1d0a24;color:#ffeef9;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#ec4899,#d946ef);color:#2b071e;cursor:pointer;margin-top:12px}
.note{color:#d8a4c6;font-size:14px;line-height:1.55;margin-top:16px}
h2{margin:6px 0 12px}
</style></head><body>
<svg class="stars" viewBox="0 0 1200 800" preserveAspectRatio="none" aria-hidden="true">
<polyline points="80,640 260,430 430,520 620,300 820,400 1020,180" fill="none" stroke="#ec4899" stroke-width="1.4" opacity=".5"/>
<polyline points="150,140 380,240 560,120 760,260 980,90" fill="none" stroke="#d946ef" stroke-width="1.2" opacity=".4"/>
<g fill="#f9a8d4"><circle cx="80" cy="640" r="4"/><circle cx="260" cy="430" r="5"/><circle cx="430" cy="520" r="3.5"/><circle cx="620" cy="300" r="6"/><circle cx="820" cy="400" r="4"/><circle cx="1020" cy="180" r="5"/><circle cx="150" cy="140" r="3.5"/><circle cx="380" cy="240" r="4.5"/><circle cx="560" cy="120" r="3"/><circle cx="760" cy="260" r="5"/><circle cx="980" cy="90" r="4"/></g></svg>
<div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">✦ ARA 1308</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="kpis" style="margin-top:20px">
<div class="kpi"><span data-i18n="pieces"></span><b id="k-pieces">–</b></div>
<div class="kpi"><span data-i18n="connections"></span><b id="k-edges">–</b></div>
<div class="kpi"><span data-i18n="curious"></span><b id="k-curious">–</b></div>
<div class="kpi"><span data-i18n="isolated"></span><b id="k-isolated">–</b></div>
<div class="kpi"><span data-i18n="density"></span><b id="k-density">–</b></div>
<div class="kpi"><span data-i18n="components"></span><b id="k-components">–</b></div></div>
<div class="grid">
<section class="card"><h2 data-i18n="constellation"></h2><p class="note" style="margin-top:0" data-i18n="hint"></p>
<svg id="sky" viewBox="0 0 640 480" role="img"></svg>
<div id="detail"></div></section>
<section class="card"><h2 data-i18n="hublist"></h2><div id="hubs"></div>
<h2 style="margin-top:24px" data-i18n="curiouslist"></h2><div id="curious"></div>
<h2 style="margin-top:24px" data-i18n="isolatedlist"></h2><div id="isolated"></div></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="explore"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Cultural Heritage Explorer",subtitle:"Pieces of heritage as a constellation: shared material, place, period and themes draw the lines between them — hubs, lonely stars and curious pairs across centuries, all local and private.",constellation:"Constellation of pieces",hint:"Click a star to light up its neighbours. Bigger star = more connections; grey = isolated.",pieces:"Pieces",connections:"Connections",curious:"Curious pairs",isolated:"Isolated",density:"Density",components:"Components",hublist:"Hub pieces",curiouslist:"Curious pairs",isolatedlist:"Isolated pieces",none:"None — every piece is connected.",degree:"degree",weighted:"weighted",weight:"weight",yeargap:"year gap",selected:"Selected piece",period:"Period",place:"Place",material:"Material",tags:"Themes",neighbors:"Neighbours",strong_link:"strong link",distant_periods:"distant periods",distant_places:"distant places",try:"Explore your own pieces",tryhint:"Paste JSON like {\"pieces\":[{\"id\":\"a\",\"title\":\"...\",\"period\":\"16th century\",\"place\":\"Lisbon\",\"material\":\"brass\",\"tags\":[\"navigation\"]}]} — Portuguese field names (pecas/titulo/periodo/lugar/temas) also work.",explore:"Explore",ok:"Constellation updated.",err:"Invalid JSON or pieces (need at least 2, unique ids and titles).",limits:"Honest limits: connections come only from the attributes you provide, weighted by simple rules (material 3, place 3, period 2, each shared theme 2). It suggests curiosities to investigate — it does not prove historical contact and does not replace museum catalogues or heritage specialists."},
pt:{title:"Explorador de Patrimônio Cultural",subtitle:"Peças de patrimônio como uma constelação: material, lugar, período e temas compartilhados desenham as linhas entre elas — peças-centro, estrelas solitárias e pares curiosos através dos séculos, tudo local e privado.",constellation:"Constelação de peças",hint:"Clique numa estrela para acender as vizinhas. Estrela maior = mais conexões; cinza = isolada.",pieces:"Peças",connections:"Conexões",curious:"Pares curiosos",isolated:"Isoladas",density:"Densidade",components:"Componentes",hublist:"Peças-centro (hubs)",curiouslist:"Pares curiosos",isolatedlist:"Peças isoladas",none:"Nenhuma — toda peça está conectada.",degree:"grau",weighted:"ponderado",weight:"peso",yeargap:"diferença de anos",selected:"Peça selecionada",period:"Período",place:"Lugar",material:"Material",tags:"Temas",neighbors:"Vizinhas",strong_link:"conexão forte",distant_periods:"períodos distantes",distant_places:"lugares distantes",try:"Explore suas próprias peças",tryhint:"Cole JSON como {\"pecas\":[{\"id\":\"a\",\"titulo\":\"...\",\"periodo\":\"século XVI\",\"lugar\":\"Lisboa\",\"material\":\"latão\",\"temas\":[\"navegação\"]}]} — nomes em inglês (pieces/title/period/place/tags) também funcionam.",explore:"Explorar",ok:"Constelação atualizada.",err:"JSON ou peças inválidas (mínimo 2, ids únicos e títulos).",limits:"Limites honestos: as conexões vêm só dos atributos que você fornece, ponderados por regras simples (material 3, lugar 3, período 2, cada tema compartilhado 2). Sugere curiosidades para investigar — não prova contato histórico e não substitui catálogos de museus nem especialistas em patrimônio."},
es:{title:"Explorador del Patrimonio Cultural",subtitle:"Piezas de patrimonio como una constelación: el material, el lugar, el período y los temas compartidos dibujan las líneas entre ellas — piezas centrales, estrellas solitarias y pares curiosos a través de los siglos, todo local y privado.",constellation:"Constelación de piezas",hint:"Haz clic en una estrella para iluminar a sus vecinas. Estrella mayor = más conexiones; gris = aislada.",pieces:"Piezas",connections:"Conexiones",curious:"Pares curiosos",isolated:"Aisladas",density:"Densidad",components:"Componentes",hublist:"Piezas centrales (hubs)",curiouslist:"Pares curiosos",isolatedlist:"Piezas aisladas",none:"Ninguna — toda pieza está conectada.",degree:"grado",weighted:"ponderado",weight:"peso",yeargap:"diferencia de años",selected:"Pieza seleccionada",period:"Período",place:"Lugar",material:"Material",tags:"Temas",neighbors:"Vecinas",strong_link:"conexión fuerte",distant_periods:"períodos distantes",distant_places:"lugares distantes",try:"Explora tus propias piezas",tryhint:"Pega JSON como {\"pieces\":[{\"id\":\"a\",\"title\":\"...\",\"period\":\"siglo XVI\",\"place\":\"Lisboa\",\"material\":\"latón\",\"tags\":[\"navegación\"]}]} — los nombres en portugués (pecas/titulo/periodo/lugar/temas) también funcionan.",explore:"Explorar",ok:"Constelación actualizada.",err:"JSON o piezas no válidos (mínimo 2, ids únicos y títulos).",limits:"Límites honestos: las conexiones vienen solo de los atributos que aportas, ponderados por reglas simples (material 3, lugar 3, período 2, cada tema compartido 2). Sugiere curiosidades para investigar — no prueba contacto histórico y no sustituye catálogos de museos ni especialistas en patrimonio."}};
let lang=localStorage.getItem("ara1308-lang")||"en"; if(!I18N[lang])lang="en";
let data=null,selected=null;
const esc=s=>String(s).replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const d=data,t=I18N[lang];
 document.getElementById("k-pieces").textContent=d.count;
 document.getElementById("k-edges").textContent=d.edges.length;
 document.getElementById("k-curious").textContent=d.curious_pairs.length;
 document.getElementById("k-isolated").textContent=d.isolated.length;
 document.getElementById("k-density").textContent=d.density.toFixed(3);
 document.getElementById("k-components").textContent=d.components;
 const deg={}; d.hubs.forEach(h=>deg[h.id]=h.degree);
 const cx=320,cy=240,R=175,pos={};
 d.pieces.forEach((p,i)=>{const a=-Math.PI/2+2*Math.PI*i/d.pieces.length;pos[p.id]=[cx+R*Math.cos(a),cy+R*Math.sin(a)];});
 const near=new Set(); if(selected){near.add(selected);d.edges.forEach(e=>{if(e.a===selected)near.add(e.b);if(e.b===selected)near.add(e.a);});}
 let svg="";
 d.edges.forEach(e=>{const A=pos[e.a],B=pos[e.b];const dim=selected&&e.a!==selected&&e.b!==selected;
  svg+='<line class="edge'+(dim?" dim":"")+'" x1="'+A[0]+'" y1="'+A[1]+'" x2="'+B[0]+'" y2="'+B[1]+'" stroke="#ec4899" stroke-width="'+(1+e.weight/3)+'" opacity="'+Math.min(.95,.25+e.weight*.07)+'"/>';});
 d.pieces.forEach(p=>{const P=pos[p.id],r=9+deg[p.id]*2.2,dim=selected&&!near.has(p.id);
  const anchor=P[0]<cx-40?"end":(P[0]>cx+40?"start":"middle");
  const lx=anchor==="end"?P[0]-r-6:(anchor==="start"?P[0]+r+6:P[0]);
  const ly=anchor==="middle"?(P[1]<cy?P[1]-r-8:P[1]+r+18):P[1]+5;
  svg+='<g class="node'+(dim?" dim":"")+'" data-id="'+esc(p.id)+'"><circle cx="'+P[0]+'" cy="'+P[1]+'" r="'+r+'" fill="'+(deg[p.id]===0?"#6b7280":"#f472b6")+'" stroke="#ffe4f7" stroke-width="2"/><text x="'+lx+'" y="'+ly+'" text-anchor="'+anchor+'" font-size="13" fill="#fbcfe8">'+esc(p.title)+'</text></g>';});
 document.getElementById("sky").innerHTML=svg;
 document.querySelectorAll(".node").forEach(n=>n.onclick=()=>{selected=selected===n.dataset.id?null:n.dataset.id;render();});
 const sel=d.pieces.find(p=>p.id===selected);
 document.getElementById("detail").innerHTML=sel?'<div class="row"><div><strong>'+esc(sel.title)+'</strong><br><small>'+t.period+": "+esc(sel.period)+" · "+t.place+": "+esc(sel.place)+" · "+t.material+": "+esc(sel.material)+'</small><br>'+(sel.tags||[]).map(x=>'<span class="tag">'+esc(x)+'</span>').join("")+'</div><span>'+t.neighbors+": "+(near.size-1)+'</span></div>':"";
 document.getElementById("hubs").innerHTML=d.hubs.filter(h=>h.degree>0).slice(0,4).map(h=>'<div class="row"><strong>✦ '+esc(h.title)+'</strong><span>'+t.degree+" "+h.degree+" · "+t.weighted+" "+h.weighted_degree+'</span></div>').join("");
 document.getElementById("curious").innerHTML=d.curious_pairs.map(c=>'<div class="row"><div><strong>'+esc(c.title_a)+" × "+esc(c.title_b)+'</strong><br><small>'+c.reasons.map(esc).join(", ")+" · "+c.explanation.map(x=>t[x]||x).join(" + ")+'</small></div><span>'+t.weight+" "+c.weight+(c.year_gap>=0?" · "+t.yeargap+" "+c.year_gap:"")+'</span></div>').join("")||'<div class="row grey">'+t.none+'</div>';
 document.getElementById("isolated").innerHTML=d.isolated.map(p=>'<div class="row grey"><strong>'+esc(p.title)+'</strong><span>'+esc(p.place)+" · "+esc(p.period)+'</span></div>').join("")||'<div class="row">'+t.none+'</div>';}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1308-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/explore",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); selected=null; render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({pieces:[
 {id: "astrolabe", title: "Brass astrolabe", period: "16th century", place: "Lisbon", material: "brass", tags: ["navigation", "astronomy"]},
 {id: "tablet", title: "Clay star tablet", period: "1800 BCE", place: "Babylon", material: "clay", tags: ["astronomy", "writing"]},
 {id: "banner", title: "Silk festival banner", period: "17th century", place: "Kyoto", material: "silk", tags: ["ritual", "textile"]}]},null,2);
apply();
</script></body></html>`
