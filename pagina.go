package main

// Página do ARA 956: marionete humanoide de madeira no palco, fios e
// barra de controle, articulações marcadas.
const PaginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 956 — Robôs Humanoides</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Georgia,'Times New Roman',serif;color:#3d2712;
background:repeating-linear-gradient(90deg,#8a6238 0 86px,#7d5730 86px 90px)}
main{max-width:1080px;margin:22px auto;padding:0 0 30px;background:#f3e3c2;
border:4px solid #5d3d1e;border-radius:14px;overflow:hidden;box-shadow:0 18px 44px rgba(0,0,0,.45)}
.cortina{height:52px;background:repeating-linear-gradient(90deg,#7e2430 0 34px,#671c26 34px 68px);
border-bottom:6px solid #c9a24b}
.miolo{padding:20px 30px 6px}
h1{margin:2px 0;font-size:32px}.sub{margin:0 0 12px;color:#6b4a26}
.selo{display:inline-block;border:1.5px dashed #8a4b1d;color:#8a4b1d;padding:4px 10px;
border-radius:999px;font-size:13px;margin-bottom:8px}
.palco{display:grid;grid-template-columns:380px 1fr;gap:22px;align-items:start}
@media(max-width:820px){.palco{grid-template-columns:1fr}}
.quadro{background:linear-gradient(#f8ecd0,#ecd9ae);border:3px solid #8a6238;border-radius:12px;
padding:8px}
@keyframes balanco{0%,100%{transform:rotate(-1.6deg)}50%{transform:rotate(1.6deg)}}
.marionete{transform-origin:190px 26px;animation:balanco 5s ease-in-out infinite}
.controles{display:flex;flex-wrap:wrap;gap:14px;align-items:end;background:#ecd9ae;
border:2px solid #c9a86a;border-radius:12px;padding:14px 16px;margin-top:16px}
label{font-size:13px;color:#6b4a26;display:block;margin-bottom:4px}
select,input{background:#fff7e8;color:#3d2712;border:2px solid #8a6238;border-radius:7px;
padding:7px 9px;font:inherit}
button{background:#7e2430;color:#fff3d6;border:0;border-radius:999px;padding:10px 20px;
font:inherit;font-weight:700;cursor:pointer}
ol.passos{margin:14px 0;padding-left:22px}
ol.passos li{margin:8px 0;background:#fff7e8;border:1.5px solid #d9bd85;border-radius:9px;
padding:9px 13px}
.margem{font-weight:700}.ok{color:#4e7a2e}.atencao{color:#b5780f}.bloqueado{color:#b03a2e}
#veredito{font-size:19px;margin:12px 0 2px}
footer{padding:12px 30px 4px;font-size:13px;color:#6b4a26}
</style></head><body><main>
<div class="cortina"></div>
<div class="miolo">
<p style="margin:0;color:#8a6238;font-size:12px;letter-spacing:.16em">ARA-956 · 127.0.0.1:9560</p>
<h1>Robôs Humanoides</h1>
<p class="sub">Robôs com corpo humanoide aprendendo tarefas reais — equilíbrio, juntas e segurança, passo a passo.</p>
<span class="selo">SIMULAÇÃO ROTULADA — planejamento de brinquedo, sem hardware real; nenhum robô é comandado</span>
<div class="palco">
<div class="quadro">
<svg viewBox="0 0 380 470" width="100%" role="img" aria-label="Marionete humanoide de madeira com fios e articulações marcadas">
<g class="marionete">
<rect x="95" y="14" width="190" height="12" rx="6" fill="#5d3d1e"/>
<rect x="182" y="4" width="16" height="34" rx="6" fill="#5d3d1e"/>
<g stroke="#6b4a26" stroke-width="1.6">
<line x1="190" y1="26" x2="190" y2="88"/><line x1="105" y1="26" x2="98" y2="238"/>
<line x1="275" y1="26" x2="282" y2="238"/><line x1="140" y1="26" x2="150" y2="330"/>
<line x1="240" y1="26" x2="230" y2="330"/></g>
<circle cx="190" cy="112" r="27" fill="#d9a05b" stroke="#8a6238" stroke-width="3"/>
<circle cx="180" cy="108" r="3.4" fill="#3d2712"/><circle cx="200" cy="108" r="3.4" fill="#3d2712"/>
<path d="M178 124q12 9 24 0" fill="none" stroke="#3d2712" stroke-width="2.6"/>
<rect x="158" y="142" width="64" height="92" rx="18" fill="#c98a3d" stroke="#8a6238" stroke-width="3"/>
<g stroke="#b57a34" stroke-width="17" stroke-linecap="round">
<line x1="160" y1="158" x2="116" y2="198"/><line x1="116" y1="198" x2="98" y2="238"/>
<line x1="220" y1="158" x2="264" y2="198"/><line x1="264" y1="198" x2="282" y2="238"/>
<line x1="172" y1="232" x2="162" y2="300"/><line x1="162" y1="300" x2="152" y2="368"/>
<line x1="208" y1="232" x2="218" y2="300"/><line x1="218" y1="300" x2="228" y2="368"/></g>
<g fill="#7e2430" stroke="#fff7e8" stroke-width="2">
<circle cx="190" cy="140" r="7"/><circle cx="160" cy="158" r="7"/><circle cx="220" cy="158" r="7"/>
<circle cx="116" cy="198" r="7"/><circle cx="264" cy="198" r="7"/>
<circle cx="98" cy="238" r="8"/><circle cx="282" cy="238" r="8"/>
<circle cx="172" cy="232" r="7"/><circle cx="208" cy="232" r="7"/>
<circle cx="162" cy="300" r="7"/><circle cx="218" cy="300" r="7"/>
<circle cx="152" cy="368" r="7"/><circle cx="228" cy="368" r="7"/></g>
<ellipse cx="146" cy="382" rx="24" ry="9" fill="#5d3d1e"/>
<ellipse cx="234" cy="382" rx="24" ry="9" fill="#5d3d1e"/>
<rect x="258" y="196" width="52" height="44" rx="4" fill="#a9713a" stroke="#6b4a26" stroke-width="2.5"/>
<path d="M258 210h52M284 196v44" stroke="#6b4a26" stroke-width="2"/>
</g>
<line x1="30" y1="394" x2="350" y2="394" stroke="#8a6238" stroke-width="4"/>
<text x="190" y="430" text-anchor="middle" font-family="Georgia,serif" font-size="14" fill="#6b4a26">pontos vermelhos = articulações vigiadas</text>
</svg></div>
<div>
<form class="controles" id="form">
<div><label for="preset">Tarefa simulada</label><select id="preset">
<option value="caixa">pegar caixa da prateleira</option>
<option value="degrau">subir um degrau</option>
<option value="porta">abrir porta pesada (arriscada)</option>
</select></div>
<div><label for="carga">Carga (kg)</label><input id="carga" type="number" value="5" min="0" max="100"></div>
<button type="submit">Puxar os fios e planejar</button>
</form>
<p id="veredito"></p>
<ol class="passos" id="passos"></ol>
</div></div></div>
<footer>Local e privado: roda só em 127.0.0.1:9560, sem rede externa. Equilíbrio aqui é geometria: se a projeção do centro de massa sai do polígono de apoio dos pés, o humanoide tomba — na simulação e na vida.</footer>
</main>
<script>
const J=(quadril,joelho,tornozelo,ombro,cotovelo)=>({quadril,joelho,tornozelo,ombro,cotovelo});
const P=(nome,duracao_s,com_x_cm,com_y_cm,apoio_largura_cm,apoio_profundidade_cm,juntas,velocidade_ms,forca_n)=>
({nome,duracao_s,com_x_cm,com_y_cm,apoio_largura_cm,apoio_profundidade_cm,juntas,velocidade_ms,forca_n});
const TAREFAS={
caixa:{nome:"pegar caixa da prateleira",passos:[
 P("aproximar e alinhar os pés",4,1,2,44,30,J(8,12,4,20,30),0.5,40),
 P("inclinar o tronco e alcançar",3,2,9,44,30,J(42,18,10,95,25),0.3,80),
 P("fechar as mãos na caixa",2,2,10.5,44,30,J(45,20,11,100,35),0.1,120),
 P("levantar e recuar um passo",5,-3,4,52,58,J(25,30,6,55,70),0.4,160),
 P("girar e pousar a caixa na mesa",6,4,6,46,34,J(15,14,5,70,55),0.35,140)]},
degrau:{nome:"subir um degrau",passos:[
 P("parar diante do degrau",2,0,3,44,30,J(10,14,5,15,25),0.3,40),
 P("levantar o joelho direito",3,-6,5,30,30,J(85,110,8,25,40),0.25,90),
 P("apoiar o pé e transferir o peso",4,-4,8,36,52,J(55,70,12,30,45),0.2,180),
 P("subir o corpo e juntar os pés",4,1,4,44,34,J(20,26,6,20,35),0.25,150)]},
porta:{nome:"abrir porta pesada",passos:[
 P("agarrar a maçaneta",2,3,8,44,30,J(12,14,5,80,20),0.2,60),
 P("puxar com o corpo para trás",3,2,-13,44,30,J(18,22,-14,60,45),0.5,290),
 P("passar pela fresta girando",4,9,6,34,40,J(20,30,9,40,60),0.7,120)]}};
async function planejar(ev){
 if(ev)ev.preventDefault();
 const t=TAREFAS[document.getElementById('preset').value];
 const corpo={nome:t.nome,massa_carga_kg:+document.getElementById('carga').value,passos:t.passos};
 const r=await fetch('/api/planejar',{method:'POST',headers:{'Content-Type':'application/json'},
  body:JSON.stringify(corpo)});
 const d=await r.json();
 if(d.erro){document.getElementById('veredito').textContent='Erro: '+d.erro;return}
 const classe=d.veredito==='seguro'?'ok':d.veredito;
 document.getElementById('veredito').innerHTML=
  'Veredito: <span class="'+classe+'">'+d.veredito+'</span> · margem mínima '+d.margem_minima_cm+' cm '+
  'em "'+d.passo_critico+'" · '+d.duracao_total_s+' s · '+d.energia_total_wh+' Wh simulados';
 document.getElementById('passos').innerHTML=d.passos.map(p=>{
  const c=p.bloqueios.length?'bloqueado':p.alertas.length?'atencao':'ok';
  const notas=[...p.bloqueios,...p.alertas].map(n=>'<br><span class="'+c+'">• '+n+'</span>').join('');
  return '<li><strong>'+p.nome+'</strong> — margem <span class="margem '+c+'">'+p.margem_equilibrio_cm+' cm</span>'+notas+'</li>';
 }).join('');
}
document.getElementById('form').addEventListener('submit',planejar);
planejar();
</script></body></html>
`
