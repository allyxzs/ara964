package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

const versao = "1.0.0"

const ajuda = `ARA 964 — Consciência & Cognição (farol dentro da cabeça)
Laboratório conceitual rotulado: testes de brinquedo de atenção
(tipo Stroop) e memória de trabalho sobre sessões fictícias, mais
um quadro comparativo de teorias da consciência e do que não se
sabe. Não mede consciência, não diagnostica nada, não afirma
consciência de máquina. Tudo local, sem rede.

Uso:
  ./bin/ara964 demo                  sessão fictícia da demo
  ./bin/ara964 avaliar arquivo.json  avalia a sessão do arquivo (JSON)
  ./bin/ara964 teorias               quadro comparativo das teorias
  ./bin/ara964 grafico [arquivo]     barras SVG da demo (padrão: stdout)
  ./bin/ara964 serve [--porta N]     farol web em 127.0.0.1:9640
  ./bin/ara964 --version             versão
  ./bin/ara964 --help                esta ajuda

Formato da sessão (veja exemplo/sessao.json):
  {"participante":"nome fictício","tentativas":[
    {"tipo":"atencao","condicao":"congruente","correta":true,"tempo_ms":512},
    {"tipo":"memoria","condicao":"sequencia","correta":true,"tempo_ms":1350,"tamanho":5}]}
`

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func executar(args []string) error {
	if len(args) == 0 {
		fmt.Print(ajuda)
		return nil
	}
	switch args[0] {
	case "--version", "-version", "version":
		fmt.Println("ara964", versao)
		return nil
	case "--help", "-h", "help", "ajuda":
		fmt.Print(ajuda)
		return nil
	case "demo":
		imprimirResultado(ResultadoDemo())
		return nil
	case "teorias":
		imprimirTeorias()
		return nil
	case "avaliar":
		if len(args) < 2 {
			return fmt.Errorf("uso: avaliar arquivo.json")
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		var sessao Sessao
		if err := json.Unmarshal(dados, &sessao); err != nil {
			return fmt.Errorf("JSON inválido em %s: %w", args[1], err)
		}
		resultado, err := Avaliar(sessao)
		if err != nil {
			return err
		}
		imprimirResultado(resultado)
		return nil
	case "grafico":
		svg := GraficoSVG()
		if len(args) >= 2 {
			return os.WriteFile(args[1], []byte(svg), 0o644)
		}
		fmt.Print(svg)
		return nil
	case "serve":
		porta := portaPadrao
		for i := 1; i < len(args); i++ {
			if args[i] == "--porta" && i+1 < len(args) {
				p, err := strconv.Atoi(args[i+1])
				if err != nil {
					return fmt.Errorf("porta inválida: %s", args[i+1])
				}
				porta = p
				i++
			} else {
				return fmt.Errorf("argumento desconhecido: %s", args[i])
			}
		}
		return servir(porta)
	default:
		return fmt.Errorf("comando desconhecido: %s (tente --help)", args[0])
	}
}
