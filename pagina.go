package main

// Trilingual page (EN default, PT, ES); same key set in all three dictionaries.
const pagina = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 1816 · Time Zone Meeting Travel</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,'Segoe UI',sans-serif;background:#070b12;color:#e8eef7;min-height:100vh}
.wrap{max-width:1080px;margin:0 auto;padding:22px 16px 40px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
h1{font-size:clamp(26px,4.5vw,42px);margin:4px 0;letter-spacing:-.5px}
.sub{color:#9fb0c3;max-width:640px;margin:2px 0 0;line-height:1.45}
.pill{display:inline-block;padding:5px 12px;border-radius:999px;border:1px solid #38bdf855;color:#38bdf8;font-size:12.5px;font-weight:600;background:#38bdf814}
.langs{display:flex;gap:6px}.langs button{background:#101826;color:#c7d3e4;border:1px solid #26344a;border-radius:999px;padding:7px 14px;cursor:pointer;font-weight:700}
.langs button.on{background:#38bdf8;color:#071018;border-color:#38bdf8}
.card{background:linear-gradient(160deg,rgba(255,255,255,.055),rgba(255,255,255,.02));border:1px solid #22314a;border-radius:20px;padding:18px;margin-top:16px;backdrop-filter:blur(6px)}
.card h2{margin:0 0 10px;font-size:18px}
.big{font-size:clamp(38px,7vw,64px);font-weight:800;color:#38bdf8;line-height:1}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(210px,1fr));gap:12px}
.stat{background:#0c1422;border:1px solid #1e2c44;border-radius:16px;padding:14px}
.stat .k{color:#8fa3bc;font-size:12.5px;text-transform:uppercase;letter-spacing:.6px}
.stat .v{font-size:28px;font-weight:800;margin-top:4px;word-break:break-word}
label{display:block;color:#9fb0c3;font-size:13px;margin:10px 0 4px}
input,textarea{width:100%;background:#0a1220;color:#e8eef7;border:1px solid #26344a;border-radius:12px;padding:10px 12px;font-size:15px}
textarea{min-height:86px;font-family:ui-monospace,monospace;font-size:13px}
button.act{background:#38bdf8;color:#071018;border:0;border-radius:999px;padding:11px 22px;font-weight:800;cursor:pointer;margin-top:14px}
button.ghost{background:transparent;color:#38bdf8;border:1px solid #38bdf866;border-radius:999px;padding:10px 18px;font-weight:700;cursor:pointer;margin-top:14px;margin-left:8px}
.bar{height:10px;background:#16223a;border-radius:999px;overflow:hidden;margin-top:8px}
.bar i{display:block;height:100%;background:linear-gradient(90deg,#38bdf8,#7dd3fc);border-radius:999px}
.row{display:flex;flex-wrap:wrap;gap:8px;align-items:center;justify-content:space-between}
.muted{color:#8fa3bc;font-size:13.5px;line-height:1.5}
ul{margin:8px 0;padding-left:20px;line-height:1.6}
footer{color:#7186a0;font-size:12.5px;margin-top:22px}
.tag{display:inline-block;padding:3px 10px;border-radius:999px;font-size:12px;font-weight:700;background:#38bdf81f;color:#38bdf8;border:1px solid #38bdf844}
.warn{color:#fbbf24}.bad{color:#f87171}
.band{display:grid;grid-template-columns:minmax(96px,150px) 1fr auto;gap:12px;align-items:center;padding:10px 0;border-bottom:1px solid #1a2942}.strip{position:relative;height:16px;background:linear-gradient(90deg,#0b1226,#274b73 30%,#7dd3fc55 50%,#274b73 72%,#0b1226);border-radius:999px}.marker{position:absolute;top:-3px;width:4px;height:22px;background:#38bdf8;border-radius:3px;box-shadow:0 0 10px #38bdf8}</style></head>
<body><div class="wrap">
<header><div><span class="pill">ARA 1816 · <span data-i18n="local"></span></span>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p></div>
<nav class="langs" aria-label="Language">
<button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<section class="card"><div class="row"><h2 data-i18n="hero"></h2><span class="pill">127.0.0.1:18160</span></div>
<div id="hero"><p class="muted" data-i18n="loading"></p></div>
<div id="verdict"></div><div id="recs"></div>
<button class="ghost" id="demoBtn" data-i18n="demoBtn"></button></section>
<section class="card"><h2 data-i18n="analyzeTitle"></h2><p class="muted" data-i18n="analyzeHint"></p>
<label data-i18n="f_baseOffset"></label><input id="f_baseOffset" type="number" step="any" value="-3">
<label data-i18n="f_hour"></label><input id="f_hour" type="number" step="any" value="10">
<label data-i18n="f_cities"></label><textarea id="f_cities">[{"name":"Sao Paulo","offset":-3},{"name":"New York","offset":-4},{"name":"Lisbon","offset":1},{"name":"Tokyo","offset":9}]</textarea>
<button class="act" id="go" data-i18n="analyze"></button>
<p class="muted" id="err"></p></section>
<section class="card"><p class="muted" data-i18n="limits"></p></section>
<footer>ARA 1816 · <span data-i18n="footer"></span></footer>
</div><script>
var I18N={"en": {"local": "Local only · 127.0.0.1", "demoBtn": "Reload demo", "analyzeTitle": "Run your own numbers", "analyzeHint": "Everything is computed on this machine; nothing leaves it.", "analyze": "Calculate", "result": "Result", "error": "Could not calculate. Check the values and try again.", "loading": "Loading demo…", "verdict": "Verdict", "recommendations": "Recommended next steps", "footer": "runs only on 127.0.0.1 · no account, no telemetry, no external network.", "subtitle": "World clock bands for the trip and the call home.", "hero": "World clock bands", "f_baseOffset": "Your UTC offset (hours)", "f_hour": "Hour at your base (0-23)", "f_cities": "Cities (JSON: name, offset)", "r_working": "Inside working hours", "r_best": "Best base hour for everyone", "r_cities": "Cities", "working": "working hours", "awake": "awake", "night": "night", "sameDay": "same day", "nextDay": "next day", "prevDay": "previous day", "v_all": "Everyone inside working hours", "v_some": "Most people reachable", "v_few": "Hard hour — someone is asleep", "rec_best": "Try the suggested best base hour for the group call.", "rec_dst": "Double-check daylight saving before confirming.", "rec_ok": "This hour works; send the invite with both times spelled out.", "title": "Time Zone Meeting Travel", "limits": "Honest limits: offsets are fixed numbers you provide — daylight saving time is not modelled, so check current offsets before booking anything that matters."}, "pt": {"local": "Só local · 127.0.0.1", "demoBtn": "Recarregar demo", "analyzeTitle": "Rode seus próprios números", "analyzeHint": "Tudo é calculado nesta máquina; nada sai daqui.", "analyze": "Calcular", "result": "Resultado", "error": "Não deu para calcular. Confira os valores e tente de novo.", "loading": "Carregando demo…", "verdict": "Veredito", "recommendations": "Próximos passos recomendados", "footer": "roda só em 127.0.0.1 · sem conta, sem telemetria, sem rede externa.", "subtitle": "Faixas de relógio mundial para a viagem e a ligação para casa.", "hero": "Faixas do relógio mundial", "f_baseOffset": "Seu fuso (UTC±h)", "f_hour": "Hora na sua base (0-23)", "f_cities": "Cidades (JSON: name, offset)", "r_working": "Em horário comercial", "r_best": "Melhor hora base para todos", "r_cities": "Cidades", "working": "horário comercial", "awake": "acordado", "night": "noite", "sameDay": "mesmo dia", "nextDay": "dia seguinte", "prevDay": "dia anterior", "v_all": "Todos em horário comercial", "v_some": "A maioria alcançável", "v_few": "Hora difícil — alguém está dormindo", "rec_best": "Tente a melhor hora base sugerida para a ligação em grupo.", "rec_dst": "Confira o horário de verão antes de confirmar.", "rec_ok": "Este horário funciona; envie o convite com os dois horários escritos.", "title": "Time Zone Meeting Travel", "limits": "Limites honestos: os fusos são números fixos que você fornece — horário de verão não é modelado, então confira os fusos atuais antes de marcar algo importante."}, "es": {"local": "Solo local · 127.0.0.1", "demoBtn": "Recargar demo", "analyzeTitle": "Ejecuta tus propios números", "analyzeHint": "Todo se calcula en esta máquina; nada sale de aquí.", "analyze": "Calcular", "result": "Resultado", "error": "No se pudo calcular. Revisa los valores e inténtalo de nuevo.", "loading": "Cargando demo…", "verdict": "Veredicto", "recommendations": "Próximos pasos recomendados", "footer": "funciona solo en 127.0.0.1 · sin cuenta, sin telemetría, sin red externa.", "subtitle": "Bandas de reloj mundial para el viaje y la llamada a casa.", "hero": "Bandas del reloj mundial", "f_baseOffset": "Tu huso (UTC±h)", "f_hour": "Hora en tu base (0-23)", "f_cities": "Ciudades (JSON: name, offset)", "r_working": "En horario laboral", "r_best": "Mejor hora base para todos", "r_cities": "Ciudades", "working": "horario laboral", "awake": "despierto", "night": "noche", "sameDay": "mismo día", "nextDay": "día siguiente", "prevDay": "día anterior", "v_all": "Todos en horario laboral", "v_some": "La mayoría localizable", "v_few": "Hora difícil — alguien duerme", "rec_best": "Prueba la mejor hora base sugerida para la llamada grupal.", "rec_dst": "Verifica el horario de verano antes de confirmar.", "rec_ok": "Esta hora funciona; envía la invitación con ambas horas escritas.", "title": "Time Zone Meeting Travel", "limits": "Límites honestos: los husos son números fijos que tú das — no se modela el horario de verano, así que verifica los husos actuales antes de agendar algo importante."}};
var LANG=localStorage.getItem('ara1816-lang')||'en'; if(!I18N[LANG])LANG='en';
var t=I18N[LANG]; var last=null;
function esc(s){return String(s).replace(/[&<>"]/g,function(c){return {'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c];});}
function fmt(v){var n=Number(v); return isFinite(n)?(Math.round(n*100)/100).toLocaleString(LANG==='pt'?'pt-BR':LANG):String(v);}
function pad(v){return (v<10?'0':'')+v;}
function stats(pairs){var h='<div class="grid" style="margin-top:14px">';pairs.forEach(function(p){h+='<div class="stat"><div class="k">'+p[0]+'</div><div class="v">'+p[1]+'</div></div>';});return h+'</div>';}

function render(r){var h='';
 r.cities.forEach(function(c){var pct=c.localHour/24*100;
  h+='<div class="band"><b>'+esc(c.name)+'</b><div class="strip"><div class="marker" style="left:'+pct+'%"></div></div><span><b>'+pad(c.localHour)+':00</b> <span class="tag">'+t[c.band]+'</span> <span class="muted">'+t[c.dayShift]+'</span></span></div>';});
 h+=stats([[t.r_working,r.workingCount+' / '+r.cities.length],[t.r_best,pad(r.bestHour)+':00 ('+r.bestWorking+' / '+r.cities.length+')'],[t.r_cities,r.cities.length]]);
 return h;}

function paint(){t=I18N[LANG];document.documentElement.lang=LANG==='pt'?'pt-BR':LANG;document.title='ARA 1816 · '+t.title;
 document.querySelectorAll('[data-i18n]').forEach(function(el){el.textContent=t[el.getAttribute('data-i18n')]||'';});
 document.querySelectorAll('.langs button').forEach(function(b){b.classList.toggle('on',b.getAttribute('data-lang')===LANG);});
 if(last)show(last);}
function show(r){last=r;document.getElementById('hero').innerHTML=render(r);
 document.getElementById('verdict').innerHTML='<p><span class="tag">'+t.verdict+': '+t['v_'+r.verdict]+'</span></p>';
 var h='<h3>'+t.recommendations+'</h3><ul>';(r.recommendations||[]).forEach(function(c){h+='<li>'+(t['rec_'+c]||c)+'</li>';});
 document.getElementById('recs').innerHTML=h+'</ul>';document.getElementById('err').textContent='';}
function loadDemo(){fetch('/api/demo').then(function(r){return r.json();}).then(show).catch(function(){document.getElementById('err').textContent=t.error;});}
document.querySelectorAll('.langs button').forEach(function(b){b.addEventListener('click',function(){LANG=b.getAttribute('data-lang');localStorage.setItem('ara1816-lang',LANG);paint();});});
document.getElementById('demoBtn').addEventListener('click',loadDemo);
document.getElementById('go').addEventListener('click',function(){
 var ids=["baseOffset", "hour", "cities"], types={"baseOffset": "number", "hour": "number", "cities": "textarea"}, body={};
 try{ids.forEach(function(id){var v=document.getElementById('f_'+id).value;
   body[id]=types[id]==='textarea'?JSON.parse(v):(types[id]==='text'?v:parseFloat(v));});}
 catch(e){document.getElementById('err').textContent=t.error;return;}
 fetch('/api/convert',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)})
  .then(function(r){if(!r.ok)throw new Error('bad');return r.json();}).then(show)
  .catch(function(){document.getElementById('err').textContent=t.error;});});
paint();loadDemo();
</script></body></html>
`
