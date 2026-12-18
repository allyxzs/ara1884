package main

const pageHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1884 — Travel Journal Keeper</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,Segoe UI,Roboto,sans-serif;background:radial-gradient(1000px 600px at 80% -10%,#d6c48f33,transparent),#070b14;color:#e5e7eb}
main{max-width:1080px;margin:0 auto;padding:28px 18px 48px}
header{display:flex;justify-content:space-between;gap:16px;flex-wrap:wrap;align-items:flex-start}
h1{font-size:clamp(28px,5vw,46px);margin:4px 0}.kicker{color:#d6c48f;font-weight:800;letter-spacing:.18em}
.sub{color:#cbd5e1;max-width:640px;line-height:1.5}
.langs{display:flex;gap:6px;flex-wrap:wrap}.langs button,.btn{background:#ffffff14;color:#fff;border:1px solid #ffffff33;border-radius:999px;padding:9px 16px;cursor:pointer;font-weight:700}
.langs button.on{background:#d6c48f;color:#111827}.btn.primary{background:#d6c48f;color:#111827;border:0}
.card{background:#ffffff0d;border:1px solid #ffffff1f;border-radius:24px;padding:20px;margin-top:18px;backdrop-filter:blur(10px)}
.chip{background:#0f172acc;border:1px solid #d6c48f88;border-radius:999px;padding:7px 12px;font-size:13px;font-weight:700}
.hero{min-height:220px}
.spread{display:grid;grid-template-columns:1fr 1fr;gap:0;border-radius:18px;overflow:hidden;box-shadow:0 18px 44px #0009}
.page{background:linear-gradient(180deg,#292524,#1c1917);padding:20px;min-height:200px;background-image:repeating-linear-gradient(180deg,transparent 0 30px,#ffffff14 30px 31px)}
.page:first-child{border-right:4px solid #000}
.hero-items{display:flex;gap:14px;flex-wrap:wrap;align-content:flex-start}
.stamp{border:3px dashed #d6c48f;color:#d6c48f;border-radius:50%;width:104px;height:104px;display:flex;align-items:center;justify-content:center;text-align:center;padding:8px;font-weight:800;transform:rotate(-8deg)}
.stamp:nth-child(even){transform:rotate(7deg)}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(220px,1fr));gap:14px}
.row{text-align:left;background:#ffffff0d;border:1px solid #ffffff22;border-radius:20px;padding:16px;color:#fff;cursor:pointer;width:100%}
.row b{font-size:17px}.big{font-size:38px;font-weight:900;color:#d6c48f;line-height:1.1}
.bar{height:10px;background:#ffffff1a;border-radius:99px;overflow:hidden;margin:10px 0}.bar i{display:block;height:100%;background:linear-gradient(90deg,#d6c48f,#fff)}
.pill{border-radius:999px;padding:3px 10px;font-size:12px;font-weight:800;background:#ffffff1a}
.good{color:#4ade80}.warn{color:#facc15}.bad{color:#f87171}
textarea{width:100%;min-height:130px;background:#020617;color:#e2e8f0;border:1px solid #ffffff2a;border-radius:16px;padding:12px}
footer{color:#94a3b8;margin-top:22px}pre{white-space:pre-wrap;word-break:break-word}
</style></head><body><main>
<header><div><div class="kicker">ARA 1884</div><h1 id="title"></h1><p class="sub" id="subtitle"></p></div>
<div><div id="langLabel" style="margin-bottom:6px;color:#94a3b8"></div><div class="langs">
<button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></div></div></header>
<section class="card"><h2 id="heroLabel"></h2><div class="hero"><div class="spread"><div class="page"><div class="hero-items" id="heroItems"></div></div><div class="page"><p id="journalNote"></p></div></div></div></section>
<section class="card"><div style="display:flex;gap:10px;flex-wrap:wrap">
<button class="btn primary" id="demoBtn"></button><button class="btn" id="analyzeBtn"></button></div>
<h2 id="resultsLabel"></h2><div class="grid" id="rows"></div>
<h3 id="totalLabel"></h3><pre id="summary"></pre>
<h3 id="detailLabel"></h3><p id="detail"></p></section>
<section class="card"><h2 id="inputLabel"></h2><textarea id="input"></textarea></section>
<footer id="footer"></footer></main>
<script>
const I18N = {
en: {title:"Travel Journal Keeper",subtitle:"Dated pages, place stamps and honest totals — your trip, kept on your machine.",hero:"Journal spread — place stamps",demo:"Run demo",analyze:"Analyze sample",results:"Results",detail:"Detail",pick:"Select an item to see its detail.",total:"Summary",good:"good",warn:"attention",bad:"critical",input:"Sample input (JSON)",footer:"Local only on 127.0.0.1 — no cloud, no telemetry.",langLabel:"Language"},
pt: {title:"Travel Journal Keeper",subtitle:"Páginas datadas, carimbos de lugares e totais honestos — sua viagem, guardada na sua máquina.",hero:"Página dupla do diário — carimbos de lugares",demo:"Rodar demonstração",analyze:"Analisar exemplo",results:"Resultados",detail:"Detalhe",pick:"Selecione um item para ver o detalhe.",total:"Resumo",good:"bom",warn:"atenção",bad:"crítico",input:"Entrada de exemplo (JSON)",footer:"Só local em 127.0.0.1 — sem nuvem, sem telemetria.",langLabel:"Idioma"},
es: {title:"Travel Journal Keeper",subtitle:"Páginas fechadas, sellos de lugares y totales honestos — tu viaje, guardado en tu máquina.",hero:"Doble página del diario — sellos de lugares",demo:"Ejecutar demostración",analyze:"Analizar ejemplo",results:"Resultados",detail:"Detalle",pick:"Selecciona un elemento para ver su detalle.",total:"Resumen",good:"bueno",warn:"atención",bad:"crítico",input:"Entrada de ejemplo (JSON)",footer:"Solo local en 127.0.0.1 — sin nube, sin telemetría.",langLabel:"Idioma"}
};
const SAMPLE = {"entries": [{"date": "2026-11-02", "place": "Lisbon", "category": "lodging", "expense": 84, "rating": 5}, {"date": "2026-11-03", "place": "Lisbon", "category": "food", "expense": 46, "rating": 5}, {"date": "2026-11-05", "place": "Porto", "category": "transport", "expense": 38, "rating": 4}, {"date": "2026-11-06", "place": "Porto", "category": "culture", "expense": 22, "rating": 5}, {"date": "2026-11-09", "place": "Coimbra", "category": "food", "expense": 31, "rating": 4}, {"date": "2026-11-12", "place": "Lisbon", "category": "culture", "expense": 18, "rating": 5}]};
let lang = localStorage.getItem("ara1884-lang") || "en";
if(!I18N[lang]) lang = "en";
let data = null;
function t(k){return I18N[lang][k];}
function applyLang(){
  document.documentElement.lang = lang === "pt" ? "pt-BR" : lang;
  title.textContent = t("title"); subtitle.textContent = t("subtitle");
  heroLabel.textContent = t("hero"); demoBtn.textContent = t("demo");
  analyzeBtn.textContent = t("analyze"); resultsLabel.textContent = t("results");
  detailLabel.textContent = t("detail"); totalLabel.textContent = t("total");
  inputLabel.textContent = t("input"); footer.textContent = t("footer");
  langLabel.textContent = t("langLabel");
  document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on", b.dataset.lang===lang));
  const jn=document.getElementById("journalNote"); if(jn) jn.textContent=t("subtitle");
  render();
}
function render(){
  const hero=document.getElementById("heroItems"); hero.innerHTML="";
  const rows=document.getElementById("rows"); rows.innerHTML="";
  if(!data){ detail.textContent=t("pick"); return; }
  const max=Math.max(...data.rows.map(r=>Math.abs(r.value)),1);
  data.rows.forEach(r=>{
    const c=document.createElement("span");
    c.className = "stamp";
    c.textContent = r.label;
    if("journal"==="gates") c.innerHTML="<b>"+r.label+"</b>";
    hero.appendChild(c);
    const b=document.createElement("button"); b.className="row";
    b.innerHTML="<b>"+r.label+"</b><div class='big'>"+r.value+"</div>"+
      "<div class='bar'><i style='width:"+Math.round(Math.abs(r.value)/max*100)+"%'></i></div>"+
      "<span class='pill "+r.status+"'>"+t(r.status)+"</span><p>"+r.detail+"</p>";
    b.onclick=()=>{detail.textContent=r.label+" — "+r.detail;};
    rows.appendChild(b);
  });
  summary.textContent = data.summary;
}
async function load(url,opts){ const r=await fetch(url,opts); data=await r.json(); render(); }
demoBtn.onclick=()=>load("/api/demo");
analyzeBtn.onclick=()=>load("/api/journal",{method:"POST",headers:{"Content-Type":"application/json"},body:input.value});
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{
  lang=b.dataset.lang; localStorage.setItem("ara1884-lang",lang); applyLang();
});
input.value=JSON.stringify(SAMPLE,null,2);
applyLang(); load("/api/demo");
</script></body></html>
`
