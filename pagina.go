package main

// Trilingual page for ARA 1052 (EN default, PT, ES).
const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1052 — Waste Atlas</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;background:radial-gradient(900px 520px at 10% -10%,#0c4a5e,transparent),radial-gradient(820px 520px at 112% 112%,#1e1b4b,transparent),#04121c;color:#e8f7fd}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.15);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#e8f7fd;font-weight:700;cursor:pointer}
.pill button.on{background:#35d3f4;color:#101408}
h1{font-size:clamp(32px,5.4vw,56px);margin:20px 0 4px;letter-spacing:-.02em}
h1 .acc{color:#35d3f4}
.sub{color:#9fc6d8;max-width:760px;line-height:1.55}
.card{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.13);border-radius:26px;padding:22px;backdrop-filter:blur(14px);margin-top:18px;box-shadow:0 18px 50px rgba(0,0,0,.35)}
.chips{display:flex;flex-wrap:wrap;gap:8px;margin:10px 0}
.chip{border:1px solid rgba(255,255,255,.2);background:rgba(255,255,255,.05);color:#e8f7fd;border-radius:999px;padding:9px 15px;font-weight:650;cursor:pointer}
.chip.on{background:#35d3f4;color:#101408;border-color:#35d3f4}
.big{font-size:clamp(34px,5vw,54px);font-weight:850;letter-spacing:-.02em}
.bar{height:12px;border-radius:99px;background:rgba(255,255,255,.14);overflow:hidden;margin-top:8px}
.bar i{display:block;height:100%;background:linear-gradient(90deg,#818cf8,#35d3f4);border-radius:99px;transition:width .35s}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(215px,1fr));gap:14px}
.mini{border-radius:20px;padding:17px;background:rgba(255,255,255,.055);border:1px solid rgba(255,255,255,.11)}
.mini b{font-size:30px;display:block;margin-top:6px}
.note{color:#9fc6d8;font-size:14px;line-height:1.55;margin-top:16px}
textarea{width:100%;min-height:118px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:rgba(0,0,0,.35);color:#e8f7fd;padding:14px;font-family:ui-monospace,monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:#35d3f4;color:#101408;cursor:pointer;margin-top:12px}
ul{line-height:1.65;padding-left:20px}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(160px,1fr));gap:14px;margin-top:16px}
.kpi{border-radius:20px;padding:16px;background:rgba(255,255,255,.055);border:1px solid rgba(255,255,255,.11)}
.kpi b{font-size:34px;display:block;color:#35d3f4}

.mapwrap{display:grid;grid-template-columns:minmax(0,1.7fr) minmax(220px,1fr);gap:16px}
@media(max-width:760px){.mapwrap{grid-template-columns:1fr}}
.map{position:relative;min-height:380px;border-radius:22px;overflow:hidden;border:1px solid rgba(255,255,255,.14);
background:linear-gradient(rgba(53,211,244,.09) 1px,transparent 1px),linear-gradient(90deg,rgba(53,211,244,.09) 1px,transparent 1px),rgba(0,0,0,.3);background-size:44px 44px}
.pin{position:absolute;transform:translate(-50%,-50%);width:38px;height:38px;border-radius:50%;border:3px solid #fff;
background:#35d3f4;color:#04121c;font-weight:850;cursor:pointer;box-shadow:0 0 18px rgba(53,211,244,.65)}
.pin.hazardous{background:#ff5a5a}.pin.compost{background:#4ade80}.pin.reuse{background:#818cf8}
.pin.dim{opacity:.18}.pin.sel{outline:3px solid #fff}
.you{position:absolute;transform:translate(-50%,-50%);border:2px dashed #fff;border-radius:999px;padding:4px 10px;font-size:12px;font-weight:800;background:rgba(0,0,0,.45)}

</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1052</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1><span data-i18n="title"></span> <span class="acc">·</span></h1><p class="sub" data-i18n="subtitle"></p>
<section class="card"><h2 data-i18n="hero"></h2>
<div class="chips" id="filters"></div>
<div class="mapwrap"><div class="map" id="map"></div>
<div class="mini"><span data-i18n="detail"></span><div class="big" id="dname" style="font-size:30px">–</div>
<p class="note" id="dmeta"></p><div class="bar"><i id="dfill"></i></div><p class="note" id="dcap"></p></div></div>
<div class="kpis" id="kpis"></div></section>
<section class="card"><h2 data-i18n="nearest"></h2><div class="grid" id="nearest"></div></section>
<section class="card"><h2 data-i18n="points"></h2><div class="grid" id="rows"></div></section>
<section class="card"><h2 data-i18n="tryit"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="analyze"></button><p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p></div>
<script>
const I18N={"en":{"title":"Waste Atlas","subtitle":"A schematic dark map of where waste goes: collection points by neighborhood, with distance from you, free capacity and the nearest point of each type — private and offline.","hero":"Collection map","all":"All types","detail":"Point detail","distance":"km away","capacity":"capacity used","free":"t free","nearest":"Nearest of each type","points":"All points, nearest first","tryit":"Map your points","tryhint":"Paste JSON like the example ({\"origin\":{\"x_km\":0,\"y_km\":0},\"points\":[...]}) and map locally.","analyze":"Map it","ok":"Map updated.","err":"Invalid JSON or points.","limits":"Honest limits: a schematic map built from coordinates and capacities you provide — not a street map, no live traffic and no official registry. Distances are straight-line. Confirm opening hours and accepted materials with the operator before going.","type_recycling":"Recycling","type_compost":"Composting","type_hazardous":"Hazardous","type_reuse":"Reuse / donation","status_ok":"has room","status_busy":"busy","status_full":"full","k_points":"points","k_mean":"mean km","k_free":"t free capacity","k_full":"full points","you":"you"},"pt":{"title":"Atlas de Resíduos","subtitle":"Mapa esquemático escuro de para onde vai o resíduo: pontos de coleta por bairro, com distância até você, capacidade livre e o ponto mais próximo de cada tipo — privado e offline.","hero":"Mapa de coleta","all":"Todos os tipos","detail":"Detalhe do ponto","distance":"km de distância","capacity":"da capacidade usada","free":"t livres","nearest":"Mais próximo de cada tipo","points":"Todos os pontos, do mais perto ao mais longe","tryit":"Mapeie seus pontos","tryhint":"Cole JSON como o exemplo ({\"origin\":{\"x_km\":0,\"y_km\":0},\"points\":[...]}) e mapeie localmente.","analyze":"Mapear","ok":"Mapa atualizado.","err":"JSON ou pontos inválidos.","limits":"Limites honestos: mapa esquemático a partir de coordenadas e capacidades que você fornece — não é mapa de ruas, sem trânsito ao vivo e sem cadastro oficial. Distâncias em linha reta. Confirme horários e materiais aceitos com o operador antes de ir.","type_recycling":"Reciclagem","type_compost":"Compostagem","type_hazardous":"Perigosos","type_reuse":"Reuso / doação","status_ok":"tem vaga","status_busy":"movimentado","status_full":"lotado","k_points":"pontos","k_mean":"km em média","k_free":"t de capacidade livre","k_full":"pontos lotados","you":"você"},"es":{"title":"Atlas de Residuos","subtitle":"Mapa esquemático oscuro de adónde va el residuo: puntos de recolección por barrio, con distancia desde ti, capacidad libre y el punto más cercano de cada tipo — privado y sin conexión.","hero":"Mapa de recolección","all":"Todos los tipos","detail":"Detalle del punto","distance":"km de distancia","capacity":"de la capacidad usada","free":"t libres","nearest":"Más cercano de cada tipo","points":"Todos los puntos, del más cercano al más lejano","tryit":"Mapea tus puntos","tryhint":"Pega JSON como el ejemplo ({\"origin\":{\"x_km\":0,\"y_km\":0},\"points\":[...]}) y mapea localmente.","analyze":"Mapear","ok":"Mapa actualizado.","err":"JSON o puntos no válidos.","limits":"Límites honestos: mapa esquemático a partir de coordenadas y capacidades que aportas — no es un mapa de calles, sin tráfico en vivo y sin registro oficial. Distancias en línea recta. Confirma horarios y materiales aceptados con el operador antes de ir.","type_recycling":"Reciclaje","type_compost":"Compostaje","type_hazardous":"Peligrosos","type_reuse":"Reutilización / donación","status_ok":"tiene espacio","status_busy":"concurrido","status_full":"lleno","k_points":"puntos","k_mean":"km en promedio","k_free":"t de capacidad libre","k_full":"puntos llenos","you":"tú"}};
let lang=localStorage.getItem("ara1052-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function t(){return I18N[lang];}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=t()[e.dataset.i18n]||e.dataset.i18n);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1052-lang",lang);apply();});

let filter="all", sel=0;
function render(){const T=t();const types=["all","recycling","compost","hazardous","reuse"];
 document.getElementById("filters").innerHTML=types.map(x=>'<button class="chip'+(x===filter?" on":"")+'" data-f="'+x+'">'+(x==="all"?T.all:T["type_"+x])+'</button>').join("");
 document.querySelectorAll("[data-f]").forEach(b=>b.onclick=()=>{filter=b.dataset.f;render();});
 const pts=data.points;const xs=pts.map(p=>p.x_km).concat([data.origin.x_km]),ys=pts.map(p=>p.y_km).concat([data.origin.y_km]);
 const minx=Math.min(...xs)-0.6,maxx=Math.max(...xs)+0.6,miny=Math.min(...ys)-0.6,maxy=Math.max(...ys)+0.6;
 const px=v=>((v-minx)/(maxx-minx)*100).toFixed(1)+"%", py=v=>((1-(v-miny)/(maxy-miny))*100).toFixed(1)+"%";
 document.getElementById("map").innerHTML='<div class="you" style="left:'+px(data.origin.x_km)+';top:'+py(data.origin.y_km)+'">'+T.you+'</div>'+
  pts.map((p,i)=>'<button class="pin '+p.type+(filter!=="all"&&p.type!==filter?" dim":"")+(i===sel?" sel":"")+'" data-i="'+i+'" title="'+p.name+'" style="left:'+px(p.x_km)+';top:'+py(p.y_km)+'">'+(i+1)+'</button>').join("");
 document.querySelectorAll("[data-i]").forEach(b=>b.onclick=()=>{sel=+b.dataset.i;render();});
 const p=pts[sel];
 document.getElementById("dname").textContent=p.name;
 document.getElementById("dmeta").textContent=p.neighborhood+" · "+T["type_"+p.type]+" · "+p.distance_km.toFixed(2)+" "+T.distance+" · "+T["status_"+p.status];
 document.getElementById("dfill").style.width=Math.min(100,p.fill_pct)+"%";
 document.getElementById("dcap").textContent=p.fill_pct.toFixed(0)+"% "+T.capacity+" · "+p.free_t.toFixed(1)+" "+T.free;
 document.getElementById("kpis").innerHTML=
  '<div class="kpi"><b>'+data.count+'</b>'+T.k_points+'</div>'+
  '<div class="kpi"><b>'+data.mean_distance_km.toFixed(2)+'</b>'+T.k_mean+'</div>'+
  '<div class="kpi"><b>'+data.total_free_t.toFixed(1)+'</b>'+T.k_free+'</div>'+
  '<div class="kpi"><b>'+data.full_count+'</b>'+T.k_full+'</div>';
 document.getElementById("nearest").innerHTML=Object.keys(data.nearest_by_type).sort().map(k=>{const n=data.nearest_by_type[k];
  return '<div class="mini"><span class="note">'+T["type_"+k]+'</span><b style="font-size:22px">'+n.name+'</b><span class="note">'+n.distance_km.toFixed(2)+' '+T.distance+'</span></div>';}).join("");
 document.getElementById("rows").innerHTML=pts.map((p,i)=>'<div class="mini"><strong>'+(i+1)+'. '+p.name+'</strong><br><span class="note">'+p.neighborhood+' · '+T["type_"+p.type]+'</span><b style="font-size:24px">'+p.distance_km.toFixed(2)+' km</b><div class="bar"><i style="width:'+Math.min(100,p.fill_pct)+'%"></i></div><span class="note">'+p.fill_pct.toFixed(0)+'% · '+T["status_"+p.status]+'</span></div>').join("");}
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/atlas",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); sel=0; render(); document.getElementById("msg").textContent=t().ok;}
 catch(e){document.getElementById("msg").textContent=t().err;}};
document.getElementById("input").value=JSON.stringify({origin:{x_km:0,y_km:0},points:[{name:"Central Recycling",neighborhood:"Downtown",type:"recycling",x_km:1.2,y_km:0.8,capacity_t:40,used_t:25}]},null,2);

fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
apply();
</script></body></html>
`
