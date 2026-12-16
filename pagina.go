package main

// Farol aceso dentro de uma cabeça em silhueta: noite azul-marinho,
// estrelas fixas, feixe dourado varrendo em rotação lenta, diário de
// bordo em papel pautado e cartas das teorias. Tudo inline, sem CDN.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 964 — Farol da Consciência &amp; Cognição</title>
<style>
  *{box-sizing:border-box}
  body{margin:0;font-family:Georgia,'Times New Roman',serif;color:#e9dcc0;
    background:#101c2c;background-image:radial-gradient(circle,#e9dcc0 1px,transparent 1.4px),
    radial-gradient(circle,#8fa5bf 1px,transparent 1.3px);
    background-size:130px 130px,83px 83px;background-position:0 0,37px 51px}
  .noite{max-width:1020px;margin:26px auto;padding:0 16px 42px}
  .cabeca{text-align:center}
  .cabeca h1{margin:0;font-size:30px;letter-spacing:2px;text-transform:uppercase}
  .cabeca p{margin:6px 0 0;font-style:italic;color:#a9b8cc}
  .cena{display:flex;gap:22px;margin-top:24px;align-items:stretch;flex-wrap:wrap}
  .silhueta{flex:0 0 400px;max-width:100%;background:rgba(16,28,44,.72);
    border:1px solid #2c425f;border-radius:14px;padding:10px}
  .silhueta svg{width:100%;height:auto;display:block}
  .feixe{transform-origin:178px 150px;animation:varrer 14s ease-in-out infinite alternate}
  @keyframes varrer{from{transform:rotate(-13deg)}to{transform:rotate(15deg)}}
  .diario{flex:1;min-width:300px;color:#3a2c18;background:#f7efdb;border-radius:6px;
    padding:20px 24px;box-shadow:0 16px 40px rgba(0,0,0,.5);
    background-image:repeating-linear-gradient(180deg,transparent 0 25px,rgba(138,98,56,.14) 25px 26px)}
  .diario h2{margin:0 0 4px;font-size:18px;letter-spacing:1px;text-transform:uppercase;color:#5b4a2f}
  .diario .sub{font-style:italic;color:#7a6440;font-size:13.5px;margin-bottom:12px}
  .numeros{display:flex;gap:12px;flex-wrap:wrap;margin:12px 0}
  .numero{background:#fff8e6;border:1px solid #c9b48a;border-radius:8px;padding:10px 14px;text-align:center}
  .numero b{display:block;font-size:24px;color:#8a5a12}
  .numero span{font-size:11.5px;letter-spacing:1px;text-transform:uppercase;color:#7a6440}
  table{border-collapse:collapse;font-family:ui-monospace,monospace;font-size:13px;width:100%}
  th,td{padding:4px 8px;text-align:right}
  th:first-child,td:first-child{text-align:left}
  button{background:#b03a3a;color:#fdf6ea;border:2px solid #7d1f14;border-radius:20px;
    font-family:Georgia,serif;font-size:15px;padding:8px 22px;cursor:pointer;letter-spacing:1px}
  button:hover{background:#c44a44}
  .aviso{font-family:ui-monospace,monospace;font-size:12.5px;color:#57142a;background:#fbeef0;
    border:1px dashed #b03a5b;border-radius:4px;padding:9px 13px;margin-top:16px}
  .teorias{display:grid;grid-template-columns:repeat(auto-fit,minmax(220px,1fr));gap:16px;margin-top:22px}
  .teoria{background:#1d2f47;border:1px solid #2c425f;border-top:4px solid #f2c14e;
    border-radius:8px;padding:16px 18px}
  .teoria h3{margin:0 0 8px;font-size:16px;color:#f2c14e}
  .teoria p{margin:6px 0;font-size:13.5px;line-height:1.5;color:#d8e2ef}
  .teoria p b{color:#a9b8cc;font-weight:normal;font-variant:small-caps;letter-spacing:1px}
  .perguntas{margin-top:22px;background:rgba(16,28,44,.72);border:1px dashed #54708f;
    border-radius:8px;padding:16px 22px}
  .perguntas h2{margin:0 0 8px;font-size:17px;letter-spacing:1px;text-transform:uppercase;color:#f2c14e}
  .perguntas li{margin:5px 0;color:#d8e2ef;line-height:1.5}
  footer{margin-top:24px;text-align:center;color:#a9b8cc;font-style:italic;font-size:13px}
</style>
</head>
<body>
<div class="noite">
  <div class="cabeca">
    <h1>ARA 964 · Consciência &amp; Cognição</h1>
    <p>o que é perceber, pensar e ser consciente — um farol aceso dentro da cabeça</p>
  </div>
  <div class="cena">
    <div class="silhueta" aria-label="Cabeça em silhueta com um farol aceso dentro">
      <svg viewBox="0 0 400 400" role="img">
        <polygon class="feixe" points="178,150 398,92 398,208" fill="#f2c14e" opacity="0.28"/>
        <polygon class="feixe" points="178,150 8,112 8,188" fill="#f2c14e" opacity="0.16"/>
        <path d="M205 42 C292 66 330 148 314 230 L328 356 L205 356 L198 282 C134 266 98 216 108 152 C116 96 152 58 205 42 Z" fill="#24344d" stroke="#54708f" stroke-width="2"/>
        <path d="M158 262 L170 172 L188 172 L200 262 Z" fill="#e8e2d2"/>
        <rect x="161" y="206" width="36" height="15" fill="#b03a3a"/>
        <rect x="165" y="148" width="28" height="24" fill="#f2c14e"/>
        <path d="M160 148 L179 128 L198 148 Z" fill="#b03a3a"/>
        <rect x="150" y="262" width="58" height="10" fill="#8a5a2b"/>
        <circle cx="179" cy="160" r="7" fill="#fff3cf"/>
      </svg>
    </div>
    <section class="diario">
      <h2>Diário de bordo da faroleira</h2>
      <div class="sub" id="participante">carregando a sessão fictícia…</div>
      <div class="numeros" id="numeros"></div>
      <div id="tabela"></div>
      <p style="margin-top:16px"><button id="rodar" type="button">Reacender o farol (rodar a demo)</button></p>
      <p class="aviso" id="aviso"></p>
    </section>
  </div>
  <div class="teorias" id="teorias"></div>
  <section class="perguntas">
    <h2>O que não sabemos</h2>
    <ul id="perguntas"></ul>
  </section>
  <footer>local e privado · 127.0.0.1:9640 · nada sai desta máquina</footer>
</div>
<script>
function desenhar(r){
  document.getElementById('participante').textContent =
    r.participante + ' · atenção tipo Stroop + memória de trabalho (brinquedo)';
  document.getElementById('numeros').innerHTML =
    '<div class="numero"><b>' + r.acuracia.toFixed(3).replace('.',',') + '</b><span>acurácia ' + r.acertos + '/' + r.total + '</span></div>' +
    '<div class="numero"><b>' + Math.round(r.interferencia_ms) + ' ms</b><span>interferência</span></div>' +
    '<div class="numero"><b>' + r.amplitude_memoria + '</b><span>amplitude de memória</span></div>';
  let html = '<table><tr><th>grupo</th><th>acurácia</th><th>mediana</th><th>n</th></tr>';
  r.grupos.forEach(g=>{
    html += '<tr><td>' + g.nome + '</td><td>' + g.acuracia.toFixed(3).replace('.',',') +
      '</td><td>' + Math.round(g.tempo_mediano_ms) + ' ms</td><td>' + g.tentativas + '</td></tr>';
  });
  document.getElementById('tabela').innerHTML = html + '</table>';
  document.getElementById('aviso').textContent = r.aviso;
  document.getElementById('teorias').innerHTML = r.teorias.map(t=>
    '<article class="teoria"><h3>' + t.nome + '</h3><p>' + t.ideia + '</p>' +
    '<p><b>prevê</b> ' + t.preve + '</p><p><b>não explica</b> ' + t.nao_explica + '</p></article>').join('');
  document.getElementById('perguntas').innerHTML =
    r.nao_sabemos.map(q=>'<li>' + q + '</li>').join('');
}
async function carregar(){ desenhar(await (await fetch('/api/demo')).json()); }
document.getElementById('rodar').addEventListener('click', carregar);
carregar();
</script>
</body>
</html>
`
