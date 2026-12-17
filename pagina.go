package main

const i18nJSON = `{"en": {"title": "ARA 1244 · Purchasing Simulator", "subtitle": "Tests purchasing scenarios and costs — inflation, negotiated discounts, volume change and supplier switching — before you commit, locally.", "heroTitle": "What if…?", "heroText": "Move the sliders for a quick custom scenario, or edit the JSON for several at once. Break-even shows when a switch starts paying off.", "cheapest": "Cheapest scenario", "spread": "Spread (most − least)", "months": "months", "inputTitle": "Simulate scenarios", "inputHelp": "Sliders build one custom scenario; the JSON below can hold many. Nothing leaves this machine.", "inflationLabel": "Inflation (%)", "discountLabel": "Discount (%)", "volumeLabel": "Volume change (%)", "jsonLabel": "Scenarios (JSON)", "runBtn": "Simulate", "demoBtn": "Run demo", "sampleNote": "Sample data is fictional and deterministic (2026-12-17).", "resultTitle": "Scenario costs", "emptyResult": "Run the demo or simulate your scenarios.", "error": "Could not simulate", "scenario": "Scenario", "monthly": "Monthly", "total": "Total", "vsStatusQuo": "vs status quo", "breakEven": "Break-even month", "privacy": "Local & private — no external network", "disclaimer": "Estimates only, not financial advice. Real costs depend on taxes, contract terms, quality, lead times and market moves — verify before committing."}, "pt": {"title": "ARA 1244 · Simulador de Compras", "subtitle": "Testa cenários e custos de compras — inflação, descontos negociados, mudança de volume e troca de fornecedor — antes de se comprometer, localmente.", "heroTitle": "E se…?", "heroText": "Mova os controles para um cenário rápido, ou edite o JSON para vários de uma vez. O ponto de equilíbrio mostra quando a troca começa a compensar.", "cheapest": "Cenário mais barato", "spread": "Diferença (maior − menor)", "months": "meses", "inputTitle": "Simule cenários", "inputHelp": "Os controles montam um cenário; o JSON abaixo pode ter vários. Nada sai desta máquina.", "inflationLabel": "Inflação (%)", "discountLabel": "Desconto (%)", "volumeLabel": "Mudança de volume (%)", "jsonLabel": "Cenários (JSON)", "runBtn": "Simular", "demoBtn": "Rodar demo", "sampleNote": "Dados de exemplo fictícios e determinísticos (2026-12-17).", "resultTitle": "Custos dos cenários", "emptyResult": "Rode a demo ou simule seus cenários.", "error": "Não foi possível simular", "scenario": "Cenário", "monthly": "Mensal", "total": "Total", "vsStatusQuo": "vs cenário atual", "breakEven": "Mês de equilíbrio", "privacy": "Local e privado — sem rede externa", "disclaimer": "Apenas estimativas, não é aconselhamento financeiro. Custos reais dependem de impostos, contratos, qualidade, prazos e mercado — verifique antes de se comprometer."}, "es": {"title": "ARA 1244 · Simulador de Compras", "subtitle": "Prueba escenarios y costes de compras — inflación, descuentos negociados, cambio de volumen y cambio de proveedor — antes de comprometerte, localmente.", "heroTitle": "¿Y si…?", "heroText": "Mueve los controles para un escenario rápido, o edita el JSON para varios a la vez. El punto de equilibrio muestra cuándo el cambio empieza a compensar.", "cheapest": "Escenario más barato", "spread": "Diferencia (mayor − menor)", "months": "meses", "inputTitle": "Simula escenarios", "inputHelp": "Los controles crean un escenario; el JSON siguiente puede contener varios. Nada sale de esta máquina.", "inflationLabel": "Inflación (%)", "discountLabel": "Descuento (%)", "volumeLabel": "Cambio de volumen (%)", "jsonLabel": "Escenarios (JSON)", "runBtn": "Simular", "demoBtn": "Ejecutar demo", "sampleNote": "Datos de ejemplo ficticios y deterministas (2026-12-17).", "resultTitle": "Costes de los escenarios", "emptyResult": "Ejecuta la demo o simula tus escenarios.", "error": "No se pudo simular", "scenario": "Escenario", "monthly": "Mensual", "total": "Total", "vsStatusQuo": "vs escenario actual", "breakEven": "Mes de equilibrio", "privacy": "Local y privado — sin red externa", "disclaimer": "Solo estimaciones, no es asesoramiento financiero. Los costes reales dependen de impuestos, contratos, calidad, plazos y mercado: verifica antes de comprometerte."}}`

const paginaHTML = `<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 1244 · Purchasing Simulator</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;background:#20140c;color:#fdf3e7;min-height:100vh}
body::before{content:"";position:fixed;inset:0;background:radial-gradient(700px 420px at 15% -5%,rgba(224,168,120,.34),transparent 60%),radial-gradient(650px 420px at 95% 10%,rgba(245,201,155,.20),transparent 60%);pointer-events:none}
.wrap{position:relative;max-width:1180px;margin:0 auto;padding:22px 18px 44px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.brand{display:flex;gap:14px;align-items:center;min-width:min(100%,420px)}
.logo{width:58px;height:58px;border-radius:18px;background:linear-gradient(135deg,#e0a878,#f5c99b);display:grid;place-items:center;font-weight:900;color:#101018;font-size:20px;box-shadow:0 10px 30px rgba(224,168,120,.34)}
h1{font-size:clamp(24px,4vw,40px);margin:0;line-height:1.05}.sub{opacity:.82;margin:6px 0 0;max-width:720px}
.langs{display:flex;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);padding:5px;border-radius:999px;backdrop-filter:blur(12px)}
.langs button{border:0;border-radius:999px;padding:8px 14px;background:transparent;color:inherit;cursor:pointer;font-weight:800}
.langs button.on{background:linear-gradient(135deg,#e0a878,#f5c99b);color:#101018}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,320px),1fr));gap:16px;margin-top:20px}
.card{background:rgba(224,168,120,.10);border:1px solid rgba(255,255,255,.14);border-radius:24px;padding:20px;backdrop-filter:blur(14px);box-shadow:0 18px 44px rgba(0,0,0,.28)}
.card h2{margin:0 0 10px;font-size:18px}.big{font-size:clamp(38px,6vw,64px);font-weight:900;line-height:1;color:#e0a878}
.pill{display:inline-block;padding:5px 11px;border-radius:999px;background:rgba(255,255,255,.1);border:1px solid rgba(255,255,255,.16);font-size:13px;margin:3px 4px 3px 0}
textarea{width:100%;min-height:230px;border-radius:16px;border:1px solid rgba(255,255,255,.18);background:rgba(0,0,0,.28);color:inherit;padding:12px;font-family:ui-monospace,Menlo,monospace;font-size:13px}
label{font-weight:700;display:block;margin:12px 0 6px}input[type=range]{width:100%;accent-color:#e0a878}
input[type=number],select{width:100%;padding:10px;border-radius:12px;border:1px solid rgba(255,255,255,.18);background:rgba(0,0,0,.28);color:inherit}
.btns{display:flex;flex-wrap:wrap;gap:10px;margin-top:16px}
.btn{border:0;border-radius:999px;padding:12px 20px;font-weight:900;cursor:pointer;background:linear-gradient(135deg,#e0a878,#f5c99b);color:#101018}
.btn.ghost{background:rgba(255,255,255,.1);color:inherit;border:1px solid rgba(255,255,255,.2)}
.bar{height:14px;border-radius:999px;background:rgba(255,255,255,.1);overflow:hidden;margin:7px 0 14px}.bar i{display:block;height:100%;background:linear-gradient(90deg,#e0a878,#f5c99b);border-radius:999px}
.row{display:flex;flex-wrap:wrap;justify-content:space-between;gap:8px}.muted{opacity:.78}.finding{border-left:4px solid #e0a878;padding:9px 12px;background:rgba(255,255,255,.06);border-radius:0 14px 14px 0;margin:9px 0}
table{width:100%;border-collapse:collapse;font-size:14px}td,th{padding:8px;border-bottom:1px solid rgba(255,255,255,.12);text-align:left;overflow-wrap:anywhere}
pre{white-space:pre-wrap;overflow-wrap:anywhere;background:rgba(0,0,0,.3);padding:14px;border-radius:16px;max-height:420px;overflow:auto}
footer{margin-top:20px;opacity:.8;font-size:14px}.steps{display:flex;flex-wrap:wrap;gap:8px;align-items:center}.step{padding:10px 13px;border-radius:16px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.15);font-weight:800}.arrow{color:#e0a878;font-weight:900}
@media(max-width:560px){.wrap{padding:16px 12px 34px}.card{padding:16px;border-radius:20px}}
</style></head>
<body><div class="wrap sim-copper">
<header><div class="brand"><div class="logo">1244</div><div><h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p></div></div>
<nav class="langs" aria-label="Language / Idioma"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<section class="card" style="margin-top:20px"><h2 data-i18n="heroTitle"></h2><p class="muted" data-i18n="heroText"></p><div id="heroStats"></div></section>
<div class="grid">
<section class="card"><h2 data-i18n="inputTitle"></h2><p class="muted" data-i18n="inputHelp"></p>
<label data-i18n="inflationLabel"></label><input type="range" id="inflation" min="0" max="20" value="4"><label data-i18n="discountLabel"></label><input type="range" id="discount" min="0" max="30" value="8"><label data-i18n="volumeLabel"></label><input type="range" id="volume" min="-20" max="40" value="0"><div class="row"><span class="pill" id="sliderVal"></span></div>
<label data-i18n="jsonLabel"></label><textarea id="input" spellcheck="false"></textarea>
<div class="btns"><button class="btn" id="run" data-i18n="runBtn"></button><button class="btn ghost" id="demo" data-i18n="demoBtn"></button></div>
<p class="muted" data-i18n="sampleNote"></p></section>
<section class="card"><h2 data-i18n="resultTitle"></h2><div id="result"><p class="muted" data-i18n="emptyResult"></p></div></section>
</div>
<footer><span data-i18n="disclaimer"></span><br><span class="pill">127.0.0.1:12440</span><span class="pill" data-i18n="privacy"></span></footer>
</div>
<script>
var I18N={
 "en": {
  "title": "ARA 1244 · Purchasing Simulator",
  "subtitle": "Tests purchasing scenarios and costs — inflation, negotiated discounts, volume change and supplier switching — before you commit, locally.",
  "heroTitle": "What if…?",
  "heroText": "Move the sliders for a quick custom scenario, or edit the JSON for several at once. Break-even shows when a switch starts paying off.",
  "cheapest": "Cheapest scenario",
  "spread": "Spread (most − least)",
  "months": "months",
  "inputTitle": "Simulate scenarios",
  "inputHelp": "Sliders build one custom scenario; the JSON below can hold many. Nothing leaves this machine.",
  "inflationLabel": "Inflation (%)",
  "discountLabel": "Discount (%)",
  "volumeLabel": "Volume change (%)",
  "jsonLabel": "Scenarios (JSON)",
  "runBtn": "Simulate",
  "demoBtn": "Run demo",
  "sampleNote": "Sample data is fictional and deterministic (2026-12-17).",
  "resultTitle": "Scenario costs",
  "emptyResult": "Run the demo or simulate your scenarios.",
  "error": "Could not simulate",
  "scenario": "Scenario",
  "monthly": "Monthly",
  "total": "Total",
  "vsStatusQuo": "vs status quo",
  "breakEven": "Break-even month",
  "privacy": "Local & private — no external network",
  "disclaimer": "Estimates only, not financial advice. Real costs depend on taxes, contract terms, quality, lead times and market moves — verify before committing."
 },
 "pt": {
  "title": "ARA 1244 · Simulador de Compras",
  "subtitle": "Testa cenários e custos de compras — inflação, descontos negociados, mudança de volume e troca de fornecedor — antes de se comprometer, localmente.",
  "heroTitle": "E se…?",
  "heroText": "Mova os controles para um cenário rápido, ou edite o JSON para vários de uma vez. O ponto de equilíbrio mostra quando a troca começa a compensar.",
  "cheapest": "Cenário mais barato",
  "spread": "Diferença (maior − menor)",
  "months": "meses",
  "inputTitle": "Simule cenários",
  "inputHelp": "Os controles montam um cenário; o JSON abaixo pode ter vários. Nada sai desta máquina.",
  "inflationLabel": "Inflação (%)",
  "discountLabel": "Desconto (%)",
  "volumeLabel": "Mudança de volume (%)",
  "jsonLabel": "Cenários (JSON)",
  "runBtn": "Simular",
  "demoBtn": "Rodar demo",
  "sampleNote": "Dados de exemplo fictícios e determinísticos (2026-12-17).",
  "resultTitle": "Custos dos cenários",
  "emptyResult": "Rode a demo ou simule seus cenários.",
  "error": "Não foi possível simular",
  "scenario": "Cenário",
  "monthly": "Mensal",
  "total": "Total",
  "vsStatusQuo": "vs cenário atual",
  "breakEven": "Mês de equilíbrio",
  "privacy": "Local e privado — sem rede externa",
  "disclaimer": "Apenas estimativas, não é aconselhamento financeiro. Custos reais dependem de impostos, contratos, qualidade, prazos e mercado — verifique antes de se comprometer."
 },
 "es": {
  "title": "ARA 1244 · Simulador de Compras",
  "subtitle": "Prueba escenarios y costes de compras — inflación, descuentos negociados, cambio de volumen y cambio de proveedor — antes de comprometerte, localmente.",
  "heroTitle": "¿Y si…?",
  "heroText": "Mueve los controles para un escenario rápido, o edita el JSON para varios a la vez. El punto de equilibrio muestra cuándo el cambio empieza a compensar.",
  "cheapest": "Escenario más barato",
  "spread": "Diferencia (mayor − menor)",
  "months": "meses",
  "inputTitle": "Simula escenarios",
  "inputHelp": "Los controles crean un escenario; el JSON siguiente puede contener varios. Nada sale de esta máquina.",
  "inflationLabel": "Inflación (%)",
  "discountLabel": "Descuento (%)",
  "volumeLabel": "Cambio de volumen (%)",
  "jsonLabel": "Escenarios (JSON)",
  "runBtn": "Simular",
  "demoBtn": "Ejecutar demo",
  "sampleNote": "Datos de ejemplo ficticios y deterministas (2026-12-17).",
  "resultTitle": "Costes de los escenarios",
  "emptyResult": "Ejecuta la demo o simula tus escenarios.",
  "error": "No se pudo simular",
  "scenario": "Escenario",
  "monthly": "Mensual",
  "total": "Total",
  "vsStatusQuo": "vs escenario actual",
  "breakEven": "Mes de equilibrio",
  "privacy": "Local y privado — sin red externa",
  "disclaimer": "Solo estimaciones, no es asesoramiento financiero. Los costes reales dependen de impuestos, contratos, calidad, plazos y mercado: verifica antes de comprometerte."
 }
};
var SAMPLE={
 "baseMonthlySpend": 20000,
 "months": 12,
 "scenarios": [
  {
   "name": "status_quo",
   "inflationPct": 0,
   "discountPct": 0,
   "volumeChangePct": 0,
   "switchingCost": 0
  },
  {
   "name": "negotiated_discount",
   "inflationPct": 4,
   "discountPct": 8,
   "volumeChangePct": 0,
   "switchingCost": 0
  },
  {
   "name": "growth",
   "inflationPct": 4,
   "discountPct": 3,
   "volumeChangePct": 15,
   "switchingCost": 0
  },
  {
   "name": "new_supplier",
   "inflationPct": 2,
   "discountPct": 12,
   "volumeChangePct": 5,
   "switchingCost": 6000
  }
 ]
};
var lang=localStorage.getItem("ara1244-lang")||"en";
if(!I18N[lang])lang="en";
function t(k){return (I18N[lang]&&I18N[lang][k])||I18N.en[k]||k;}
function esc(s){return String(s).replace(/&/g,"&amp;").replace(/</g,"&lt;");}
function applyLang(next){lang=I18N[next]?next:"en";localStorage.setItem("ara1244-lang",lang);document.documentElement.lang=lang==="pt"?"pt-BR":lang;document.title=t("title");
 document.querySelectorAll("[data-i18n]").forEach(function(el){el.textContent=t(el.getAttribute("data-i18n"));});
 document.querySelectorAll("[data-lang]").forEach(function(b){b.classList.toggle("on",b.getAttribute("data-lang")===lang);});
 if(window.__last)render(window.__last);}
document.querySelectorAll("[data-lang]").forEach(function(b){b.addEventListener("click",function(){applyLang(b.getAttribute("data-lang"));});});
document.getElementById("input").value=JSON.stringify(SAMPLE,null,1);
function payload(){var p=JSON.parse(document.getElementById("input").value);if(p.scenarios&&p.scenarios.length>1){p.scenarios.push({name:"custom_slider",inflationPct:Number(document.getElementById("inflation").value),discountPct:Number(document.getElementById("discount").value),volumeChangePct:Number(document.getElementById("volume").value),switchingCost:0});} return p;}
function showError(e){document.getElementById("result").innerHTML='<div class="finding">'+esc(t("error"))+": "+esc(e.message||e)+"</div>";}
function runDemo(){fetch("/api/demo").then(function(r){return r.json();}).then(function(d){window.__last=d;render(d);}).catch(showError);}
function runMain(){var p;try{p=payload();}catch(e){showError(e);return;}
 fetch("/api/simulate",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(p)}).then(function(r){return r.json();}).then(function(d){if(d.error)throw new Error(d.error);window.__last=d;render(d);}).catch(showError);}
document.getElementById("demo").addEventListener("click",runDemo);
document.getElementById("run").addEventListener("click",runMain);

function sliderText(){document.getElementById("sliderVal").textContent=t("inflationLabel")+" "+document.getElementById("inflation").value+" · "+t("discountLabel")+" "+document.getElementById("discount").value+" · "+t("volumeLabel")+" "+document.getElementById("volume").value;}
["inflation","discount","volume"].forEach(function(id){document.getElementById(id).addEventListener("input",sliderText);});
function render(d){sliderText();
 document.getElementById("heroStats").innerHTML='<span class="pill">'+esc(t("cheapest"))+': '+esc(d.cheapest)+'</span><span class="pill">'+esc(t("spread"))+': '+d.spread+'</span><span class="pill">'+d.months+' '+esc(t("months"))+'</span>';
 var max=Math.max.apply(null,d.results.map(function(r){return r.total;}));
 var h=d.results.map(function(r){return '<div class="row"><span>'+esc(r.name)+'</span><b>'+r.total+'</b></div><div class="bar"><i style="width:'+Math.round(r.total/max*100)+'%"></i></div>';}).join("");
 h+='<table><tr><th>'+esc(t("scenario"))+'</th><th>'+esc(t("monthly"))+'</th><th>'+esc(t("total"))+'</th><th>'+esc(t("vsStatusQuo"))+'</th><th>'+esc(t("breakEven"))+'</th></tr>'
  +d.results.map(function(r){return '<tr><td>'+esc(r.name)+'</td><td>'+r.monthly+'</td><td>'+r.total+'</td><td>'+r.vsStatusQuoPct+'%</td><td>'+(r.breakEvenMonth||"—")+'</td></tr>';}).join("")+'</table>';
 document.getElementById("result").innerHTML=h;
}

applyLang(lang);runDemo();
</script></body></html>
`
