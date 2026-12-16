# ARA 964 · Consciência & Cognição

![Demonstração do ARA 964: o feixe do farol varrendo dentro da cabeça](assets/demo.gif)

![Logo do ARA 964](assets/logo.svg)

> **O que é perceber, pensar e ser consciente?** Um farol aceso dentro
> de uma cabeça em silhueta, com testes de brinquedo de atenção e
> memória, teorias comparadas lado a lado — e uma lista honesta do que
> ninguém sabe.

Família **9xx Inteligência & Pesquisa** dos agentes ARA: local, privado,
sem nuvem, sem contas, sem telemetria. Go com **só a biblioteca padrão**.

> ⚠️ **Laboratório conceitual rotulado:** testes de brinquedo sobre
> sessão fictícia. Não mede a consciência de ninguém, não diagnostica
> nada e **não afirma consciência de máquina**.

## O que ele faz

- **Atenção tipo Stroop de brinquedo**: tentativas congruentes ×
  incongruentes de uma sessão fictícia, com acurácia, tempo de reação
  mediano e a **interferência** (quanto o conflito custa, em ms).
- **Memória de trabalho de brinquedo**: sequências de tamanho crescente
  e a **amplitude** (maior sequência repetida corretamente).
- **Quatro teorias comparadas** — Espaço de Trabalho Global, Informação
  Integrada, Processamento Preditivo e Teorias de Ordem Superior — cada
  uma com a ideia, o que ela prevê e **o que ela não explica**.
- **O que não sabemos**: o problema difícil, quem mais teria
  experiência, como testar sem circularidade, e que evidência contaria
  sobre máquinas conscientes.
- **Sua própria sessão fictícia** em JSON, e gráfico SVG determinístico
  gerado pelo próprio código.

## Exemplo conferido (saída real da demo)

```console
$ ./bin/ara964 demo
ARA 964 · Consciência & Cognição — farol na cabeça
LABORATÓRIO CONCEITUAL ROTULADO: testes de brinquedo sobre sessão fictícia. Não mede consciência, não diagnostica nada e não afirma consciência de máquina.

participante: Faroleira fictícia nº 964 (fictício)
acuracia: 0.722 (13/18)
grupo atencao/congruente: acuracia=0.833 tempo_mediano_ms=505 tentativas=6
grupo atencao/incongruente: acuracia=0.667 tempo_mediano_ms=674 tentativas=6
grupo memoria/sequencia: acuracia=0.667 tempo_mediano_ms=1225 tentativas=6
interferencia_ms: 169 (incongruente − congruente; efeito tipo Stroop de brinquedo)
amplitude_memoria: 6 itens (maior sequência repetida corretamente)

teorias comparadas (nenhuma é veredito):
  - Espaço de Trabalho Global: Um conteúdo torna-se consciente quando é transmitido amplamente a muitos sistemas do cérebro de uma vez.
  - Informação Integrada: Consciência corresponde a informação integrada irredutível (Φ): o todo sabe mais que as partes separadas.
  - Processamento Preditivo: O cérebro prevê o mundo e percebe sobretudo o erro de previsão; a experiência seria a melhor hipótese corrente.
  - Teorias de Ordem Superior: Um estado mental é consciente quando outro estado o representa: pensar que se está percebendo.
```

## O farol interativo

![Print do farol dentro da cabeça em silhueta e do diário de bordo](assets/print.png)

```console
$ ./bin/ara964 serve
ARA 964 — farol em http://127.0.0.1:9640 (só nesta máquina)
```

Noite estrelada, cabeça em silhueta com o farol aceso dentro e o feixe
dourado varrendo devagar; ao lado, o diário de bordo da faroleira em
papel pautado com os números da sessão, as cartas das quatro teorias e
a lista de perguntas abertas.

![Gráfico de acurácia e tempo mediano por grupo](assets/grafico.svg)

## Como rodar

Pré-requisito: Go 1.22+. Nenhuma dependência externa.

```console
./bin/ara964 demo                       # sessão fictícia da demo
./bin/ara964 avaliar exemplo/sessao.json # sua sessão em JSON
./bin/ara964 teorias                    # quadro comparativo completo
./bin/ara964 grafico assets/grafico.svg
./bin/ara964 serve                      # http://127.0.0.1:9640
./bin/ara964 --version
```

Formato da sessão (veja `exemplo/sessao.json`):

```json
{"participante":"nome fictício","tentativas":[
  {"tipo":"atencao","condicao":"congruente","correta":true,"tempo_ms":512},
  {"tipo":"memoria","condicao":"sequencia","correta":true,"tempo_ms":1350,"tamanho":5}]}
```

Com `make`: `make test`, `make demo`, `make grafico`, `make serve`,
`make assets` (regenera print/GIF com PIL a partir da demo real) e
`make check` (vet + testes + gráfico conferido byte a byte).

## API JSON local

| Rota | Método | O que devolve |
| --- | --- | --- |
| `/api/health` | GET | `{"ok":true,"agente":"ara964","porta":9640,...}` |
| `/api/demo` | GET | resultado completo (grupos, teorias, perguntas) |
| `/api/avaliar` | POST | sessão em JSON → mesmo formato da demo |

## Testes

11 testes (`go test ./...`): demo determinística, interferência de
169 ms conferida à mão, amplitude de memória, mediana, acurácia por
grupo, entradas inválidas recusadas, teorias completas, gráfico
determinístico e as rotas do servidor (health/demo/POST/página/erros).

## Privacidade

Tudo roda em `127.0.0.1:9640`, sem rede externa, sem CDN, sem fontes
externas e sem telemetria. Nenhuma sessão sai da máquina — e nenhuma
consciência é medida no processo.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
