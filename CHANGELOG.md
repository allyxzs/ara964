# Changelog — ARA 964 · Consciência & Cognição

## 1.0.0 — 2026-12-16

- Primeira versão: laboratório conceitual local em Go (só stdlib),
  família 9xx Inteligência & Pesquisa.
- Testes de brinquedo de atenção (tipo Stroop) e memória de trabalho
  sobre sessões fictícias: acurácia, tempo de reação mediano,
  interferência congruente × incongruente e amplitude de memória.
- Quadro comparativo de teorias (Espaço de Trabalho Global,
  Informação Integrada, Processamento Preditivo, Ordem Superior) com
  o que cada uma prevê e o que não explica; lista do que não se sabe.
  Sem afirmar consciência de máquina nem medir a sua.
- CLI: `demo` determinística, `avaliar arquivo.json`, `teorias`,
  `grafico`, `serve`, `--version`/`--help`.
- Farol aceso dentro de uma cabeça em silhueta em `127.0.0.1:9640`,
  com feixe varrendo e diário de bordo dos resultados.
- API JSON local: `/api/health`, `/api/demo`, `POST /api/avaliar`.
- `assets/grafico.svg` gerado pelo próprio código e conferido byte a
  byte no CI; `demo.gif`/`print.png` com PIL a partir da demo real.
