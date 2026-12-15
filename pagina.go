package main

// UI-objeto: livro-caixa de balcão aberto, páginas pautadas com colunas
// de débito/crédito, fita marcadora e gaveta de dinheiro que abre ao clicar.
const paginaHTML = `<!DOCTYPE html><html lang="pt-BR"><head><meta charset="utf-8">
<title>ARA 549 — Livro-Caixa de Balcão</title><style>
*{box-sizing:border-box}body{margin:0;background:#5b4632;background-image:repeating-linear-gradient(90deg,#5b4632 0 90px,#54402d 90px 92px);font-family:Georgia,serif;color:#3d2c17;padding:22px}
.livro{max-width:1020px;margin:auto;background:#fdf6e3;border-radius:6px 14px 14px 6px;box-shadow:0 18px 40px rgba(0,0,0,.55),inset 14px 0 24px rgba(138,109,59,.35);padding:26px 34px 20px 52px;position:relative}
.livro:before{content:"";position:absolute;left:30px;top:0;bottom:0;width:2px;background:#c0392b;opacity:.55}
.fita{position:absolute;right:70px;top:0;width:26px;height:120px;background:#8e2323;clip-path:polygon(0 0,100% 0,100% 100%,50% 86%,0 100%)}
h1{margin:0;font-size:30px;letter-spacing:.5px} .sub{color:#7a5c2e;font-style:italic;margin:4px 0 14px}
table{width:100%;border-collapse:collapse;font-size:14.5px;background-image:repeating-linear-gradient(#fdf6e3 0 27px,#e8dcc0 27px 28px)}
th{border-bottom:3px double #8a6d3b;text-align:left;padding:6px 8px;font-variant:small-caps}
td{padding:4px 8px;height:28px} .num{text-align:right;font-family:"Courier New",monospace}
.cred{color:#1e6b3c}.deb{color:#a93226}.pend{opacity:.62;font-style:italic}
.total td{border-top:3px double #8a6d3b;font-weight:bold;font-size:16px}
.gaveta{max-width:1020px;margin:16px auto 0;background:linear-gradient(#7a5a36,#654a2b);border-radius:8px;box-shadow:0 12px 26px rgba(0,0,0,.5);color:#f7ead2;padding:14px 22px;cursor:pointer;transition:transform .35s}
.gaveta.aberta{transform:translateY(10px) scaleY(1.04)}
.puxador{width:180px;height:16px;border:3px solid #d9b36c;border-top:none;border-radius:0 0 90px 90px;margin:0 auto 8px}
.dinheiro{display:none;gap:10px;flex-wrap:wrap}.gaveta.aberta .dinheiro{display:flex}
.nota{background:#cfe3c0;color:#274d2a;border:1px dashed #5b8a52;padding:8px 12px;font-family:"Courier New",monospace;font-weight:bold}
.moeda{background:radial-gradient(circle at 35% 35%,#ffe9a8,#c9a227);border-radius:50%;width:52px;height:52px;display:grid;place-items:center;color:#6b5410;font-weight:bold}
form{max-width:1020px;margin:16px auto;background:#fdf6e3;border-radius:8px;padding:16px 22px;box-shadow:0 10px 24px rgba(0,0,0,.45)}
input,select{font:inherit;padding:6px;margin:3px;border:1px solid #b39b6b;background:#fffdf4;border-radius:4px}
button{font:inherit;background:#2e7d4f;color:#fff;border:none;padding:8px 18px;border-radius:4px;cursor:pointer}
.carimbo{display:inline-block;border:3px solid #2e7d4f;color:#2e7d4f;padding:2px 12px;transform:rotate(-4deg);font-weight:bold;letter-spacing:2px;border-radius:4px}
#resumo{font-size:16px;margin-top:10px}
</style></head><body>
<div class="livro"><div class="fita"></div>
<h1>Livro-Caixa <span style="font-size:16px">ARA 549 · Pequenos Negócios</span></h1>
<p class="sub">Papelaria fictícia da demo — clique na gaveta para conferir o dinheiro. Local e privado: nada sai desta máquina.</p>
<table><thead><tr><th>Data</th><th>Descrição</th><th>Cliente</th><th>Categoria</th><th class="num">Crédito</th><th class="num">Débito</th><th>Quitado</th></tr></thead>
<tbody id="linhas"></tbody></table>
<p id="resumo">carregando…</p></div>
<div class="gaveta" id="gaveta" title="Clique para abrir/fechar"><div class="puxador"></div>
<div style="text-align:center" id="gavetaTxt">GAVETA DO BALCÃO — clique para abrir</div>
<div class="dinheiro" id="dinheiro"></div></div>
<form id="form"><b>Anotar lançamento</b><br>
<input type="date" id="fData" value="2026-12-13" required>
<input id="fDesc" placeholder="Descrição" required>
<input id="fCliente" placeholder="Cliente (opcional)">
<select id="fTipo"><option value="entrada">entrada</option><option value="saida">saída</option></select>
<input id="fCat" placeholder="Categoria" value="Vendas" required>
<input id="fValor" placeholder="Valor ex.: 150,00" required>
<label><input type="checkbox" id="fQuitado" checked> quitado</label>
<button>Registrar no livro</button> <span id="msg"></span></form>
<script>
let lancamentos=[];
const fmt=c=>(c<0?'-':'')+'R$ '+(Math.abs(c)/100).toLocaleString('pt-BR',{minimumFractionDigits:2});
async function carregar(){const r=await(await fetch('/api/demo')).json();lancamentos=r.lancamentos;desenhar(r.resumo)}
function desenhar(resumo){
 document.getElementById('linhas').innerHTML=lancamentos.map(l=>
  '<tr class="'+(l.quitado?'':'pend')+'"><td>'+l.data.slice(8)+'/'+l.data.slice(5,7)+'</td><td>'+l.descricao+'</td><td>'+(l.cliente||'—')+'</td><td>'+l.categoria+'</td>'+
  '<td class="num cred">'+(l.tipo==='entrada'?fmt(l.valor_centavos):'')+'</td>'+
  '<td class="num deb">'+(l.tipo==='saida'?fmt(l.valor_centavos):'')+'</td>'+
  '<td>'+(l.quitado?'✓':'a vencer')+'</td></tr>').join('')+
  '<tr class="total"><td colspan="4">Saldo da semana</td><td class="num cred">'+fmt(resumo.entradas_centavos)+'</td><td class="num deb">'+fmt(resumo.saidas_centavos)+'</td><td>'+fmt(resumo.saldo_centavos)+'</td></tr>';
 document.getElementById('resumo').innerHTML='<span class="carimbo">CONFERIDO</span> Caixa <b>'+fmt(resumo.caixa_centavos)+'</b> · A receber <b>'+fmt(resumo.a_receber_centavos)+'</b> · A pagar <b>'+fmt(resumo.a_pagar_centavos)+'</b> · Margem <b>'+resumo.margem_pct.toFixed(1)+'%</b> · Ticket médio <b>'+fmt(resumo.ticket_medio_centavos)+'</b>';
 const caixa=resumo.caixa_centavos;let resto=Math.max(0,caixa);const pecas=[];
 for(const v of [20000,10000,5000,2000,1000,500,200]){const n=Math.floor(resto/v);if(n)pecas.push('<span class="nota">'+n+' × '+fmt(v)+'</span>');resto-=n*v}
 if(resto>0)pecas.push('<span class="moeda">'+fmt(resto)+'</span>');
 document.getElementById('dinheiro').innerHTML=pecas.join('')||'<span>caixa vazio</span>';
 document.getElementById('gavetaTxt').textContent='GAVETA DO BALCÃO — caixa de '+fmt(caixa)+' (clique para abrir/fechar)';
}
document.getElementById('gaveta').onclick=e=>e.currentTarget.classList.toggle('aberta');
document.getElementById('form').onsubmit=async e=>{e.preventDefault();
 const v=document.getElementById('fValor').value.replace(/\./g,'').replace(',','.');
 const novo={data:fData.value,descricao:fDesc.value,cliente:fCliente.value,tipo:fTipo.value,categoria:fCat.value,valor_centavos:Math.round(parseFloat(v)*100),quitado:fQuitado.checked};
 const resp=await fetch('/api/resumo',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({lancamentos:[...lancamentos,novo]})});
 const r=await resp.json();
 if(!resp.ok){msg.textContent=r.erro||'erro';return}
 lancamentos.push(novo);desenhar(r.resumo);msg.textContent='anotado ✓';};
carregar();
</script></body></html>`
