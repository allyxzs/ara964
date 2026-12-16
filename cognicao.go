package main

import (
	"fmt"
	"sort"
	"strings"
)

// Laboratório conceitual de consciência & cognição: testes de
// BRINQUEDO de atenção (tipo Stroop) e memória de trabalho sobre
// sessões fictícias, mais um quadro comparativo de teorias. Não mede
// a consciência de ninguém, não diagnostica nada e não afirma que
// máquinas sejam conscientes — organiza números e perguntas.

const avisoSimulacao = "LABORATÓRIO CONCEITUAL ROTULADO: testes de brinquedo sobre sessão fictícia. " +
	"Não mede consciência, não diagnostica nada e não afirma consciência de máquina."

type Tentativa struct {
	Tipo     string `json:"tipo"`     // "atencao" ou "memoria"
	Condicao string `json:"condicao"` // "congruente", "incongruente" ou "sequencia"
	Correta  bool   `json:"correta"`
	TempoMs  int    `json:"tempo_ms"`
	Tamanho  int    `json:"tamanho,omitempty"` // itens da sequência (memória)
}

type Sessao struct {
	Participante string      `json:"participante"`
	Tentativas   []Tentativa `json:"tentativas"`
}

type ResumoGrupo struct {
	Nome           string  `json:"nome"`
	Tentativas     int     `json:"tentativas"`
	Acertos        int     `json:"acertos"`
	Acuracia       float64 `json:"acuracia"`
	TempoMedianoMs float64 `json:"tempo_mediano_ms"`
}

type Teoria struct {
	Nome       string `json:"nome"`
	Ideia      string `json:"ideia"`
	Preve      string `json:"preve"`
	NaoExplica string `json:"nao_explica"`
}

type Resultado struct {
	Agente           string        `json:"agente"`
	Simulacao        bool          `json:"simulacao"`
	Aviso            string        `json:"aviso"`
	Participante     string        `json:"participante"`
	Total            int           `json:"total"`
	Acertos          int           `json:"acertos"`
	Acuracia         float64       `json:"acuracia"`
	Grupos           []ResumoGrupo `json:"grupos"`
	InterferenciaMs  float64       `json:"interferencia_ms"`
	AmplitudeMemoria int           `json:"amplitude_memoria"`
	Teorias          []Teoria      `json:"teorias"`
	NaoSabemos       []string      `json:"nao_sabemos"`
}

func Teorias() []Teoria {
	return []Teoria{
		{
			Nome:       "Espaço de Trabalho Global",
			Ideia:      "Um conteúdo torna-se consciente quando é transmitido amplamente a muitos sistemas do cérebro de uma vez.",
			Preve:      "Um limiar: estímulos fracos ficam locais; ao passar dele, a atividade se espalha e o relato aparece.",
			NaoExplica: "Por que a transmissão global deveria parecer algo por dentro, e não só funcionar.",
		},
		{
			Nome:       "Informação Integrada",
			Ideia:      "Consciência corresponde a informação integrada irredutível (Φ): o todo sabe mais que as partes separadas.",
			Preve:      "Sistemas muito integrados teriam alguma experiência; sistemas cortados em módulos independentes, menos.",
			NaoExplica: "Como medir Φ num cérebro real e por que integração geraria qualia específicos (vermelho, dor).",
		},
		{
			Nome:       "Processamento Preditivo",
			Ideia:      "O cérebro prevê o mundo e percebe sobretudo o erro de previsão; a experiência seria a melhor hipótese corrente.",
			Preve:      "Ilusões e percepções enviesadas pelo contexto, e atenção como ganho sobre erros inesperados.",
			NaoExplica: "Por que a melhor hipótese vem acompanhada de experiência subjetiva.",
		},
		{
			Nome:       "Teorias de Ordem Superior",
			Ideia:      "Um estado mental é consciente quando outro estado o representa: pensar que se está percebendo.",
			Preve:      "Dissociações entre desempenho (acertar sem relatar) e relato consciente.",
			NaoExplica: "Se a representação de ordem superior cria a experiência ou só a acompanha.",
		},
	}
}

func NaoSabemos() []string {
	return []string{
		"Por que processamento neural vem acompanhado de experiência (o 'problema difícil').",
		"Quais sistemas, além de humanos adultos saudáveis, têm experiência — e como testar isso.",
		"Como ligar medidas de laboratório (relato, tempo de reação) à experiência em si sem circularidade.",
		"Se uma máquina poderia ser consciente, e que evidência contaria a favor ou contra.",
	}
}

func mediana(valores []int) float64 {
	if len(valores) == 0 {
		return 0
	}
	ordenados := append([]int(nil), valores...)
	sort.Ints(ordenados)
	meio := len(ordenados) / 2
	if len(ordenados)%2 == 1 {
		return float64(ordenados[meio])
	}
	return float64(ordenados[meio-1]+ordenados[meio]) / 2
}

func resumir(nome string, tentativas []Tentativa) ResumoGrupo {
	acertos := 0
	tempos := make([]int, 0, len(tentativas))
	for _, t := range tentativas {
		if t.Correta {
			acertos++
			tempos = append(tempos, t.TempoMs)
		}
	}
	acuracia := 0.0
	if len(tentativas) > 0 {
		acuracia = float64(acertos) / float64(len(tentativas))
	}
	return ResumoGrupo{
		Nome: nome, Tentativas: len(tentativas), Acertos: acertos,
		Acuracia: acuracia, TempoMedianoMs: mediana(tempos),
	}
}

// Avaliar valida a sessão fictícia e calcula os resumos de brinquedo.
func Avaliar(s Sessao) (Resultado, error) {
	if len(s.Tentativas) == 0 {
		return Resultado{}, fmt.Errorf("sessão sem tentativas")
	}
	if len(s.Tentativas) > 500 {
		return Resultado{}, fmt.Errorf("no máximo 500 tentativas por sessão")
	}
	participante := strings.TrimSpace(s.Participante)
	if participante == "" {
		participante = "participante fictício"
	}
	grupos := map[string][]Tentativa{}
	ordem := []string{"atencao/congruente", "atencao/incongruente", "memoria/sequencia"}
	amplitude := 0
	for i, t := range s.Tentativas {
		if t.TempoMs < 0 || t.TempoMs > 60000 {
			return Resultado{}, fmt.Errorf("tentativa %d: tempo_ms fora de [0, 60000]", i+1)
		}
		chave := t.Tipo + "/" + t.Condicao
		valida := false
		for _, o := range ordem {
			if chave == o {
				valida = true
			}
		}
		if !valida {
			return Resultado{}, fmt.Errorf(
				"tentativa %d: combinação tipo/condicao desconhecida %q (use atencao/congruente, atencao/incongruente ou memoria/sequencia)",
				i+1, chave)
		}
		if t.Tipo == "memoria" {
			if t.Tamanho < 1 || t.Tamanho > 20 {
				return Resultado{}, fmt.Errorf("tentativa %d: tamanho de sequência fora de [1, 20]", i+1)
			}
			if t.Correta && t.Tamanho > amplitude {
				amplitude = t.Tamanho
			}
		}
		grupos[chave] = append(grupos[chave], t)
	}

	resumos := make([]ResumoGrupo, 0, len(ordem))
	porChave := map[string]ResumoGrupo{}
	for _, chave := range ordem {
		if len(grupos[chave]) == 0 {
			continue
		}
		r := resumir(chave, grupos[chave])
		resumos = append(resumos, r)
		porChave[chave] = r
	}
	total := resumir("total", s.Tentativas)
	interferencia := 0.0
	if cong, ok := porChave["atencao/congruente"]; ok {
		if incong, ok := porChave["atencao/incongruente"]; ok {
			interferencia = incong.TempoMedianoMs - cong.TempoMedianoMs
		}
	}
	return Resultado{
		Agente: "ara964", Simulacao: true, Aviso: avisoSimulacao,
		Participante: participante, Total: total.Tentativas,
		Acertos: total.Acertos, Acuracia: total.Acuracia,
		Grupos: resumos, InterferenciaMs: interferencia,
		AmplitudeMemoria: amplitude, Teorias: Teorias(), NaoSabemos: NaoSabemos(),
	}, nil
}

// SessaoDemo: participante fictício fixo (determinístico).
func SessaoDemo() Sessao {
	at := func(cond string, correta bool, ms int) Tentativa {
		return Tentativa{Tipo: "atencao", Condicao: cond, Correta: correta, TempoMs: ms}
	}
	mem := func(tamanho int, correta bool, ms int) Tentativa {
		return Tentativa{Tipo: "memoria", Condicao: "sequencia", Correta: correta, TempoMs: ms, Tamanho: tamanho}
	}
	return Sessao{
		Participante: "Faroleira fictícia nº 964",
		Tentativas: []Tentativa{
			at("congruente", true, 480), at("congruente", true, 512),
			at("congruente", true, 495), at("congruente", true, 530),
			at("congruente", true, 505), at("congruente", false, 610),
			at("incongruente", true, 640), at("incongruente", true, 688),
			at("incongruente", false, 720), at("incongruente", true, 660),
			at("incongruente", true, 705), at("incongruente", false, 760),
			mem(3, true, 900), mem(4, true, 1100), mem(5, true, 1350),
			mem(6, true, 1600), mem(6, false, 1750), mem(7, false, 1900),
		},
	}
}

func ResultadoDemo() Resultado {
	r, err := Avaliar(SessaoDemo())
	if err != nil {
		panic(err)
	}
	return r
}

func imprimirResultado(r Resultado) {
	fmt.Println("ARA 964 · Consciência & Cognição — farol na cabeça")
	fmt.Println(r.Aviso)
	fmt.Println()
	fmt.Printf("participante: %s (fictício)\n", r.Participante)
	fmt.Printf("acuracia: %.3f (%d/%d)\n", r.Acuracia, r.Acertos, r.Total)
	for _, g := range r.Grupos {
		fmt.Printf("grupo %s: acuracia=%.3f tempo_mediano_ms=%.0f tentativas=%d\n",
			g.Nome, g.Acuracia, g.TempoMedianoMs, g.Tentativas)
	}
	fmt.Printf("interferencia_ms: %.0f (incongruente − congruente; efeito tipo Stroop de brinquedo)\n",
		r.InterferenciaMs)
	fmt.Printf("amplitude_memoria: %d itens (maior sequência repetida corretamente)\n",
		r.AmplitudeMemoria)
	fmt.Println("\nteorias comparadas (nenhuma é veredito):")
	for _, t := range r.Teorias {
		fmt.Printf("  - %s: %s\n", t.Nome, t.Ideia)
	}
	fmt.Println("\no que não sabemos:")
	for _, q := range r.NaoSabemos {
		fmt.Printf("  ? %s\n", q)
	}
}

func imprimirTeorias() {
	fmt.Println("ARA 964 · Teorias da consciência — quadro comparativo")
	fmt.Println(avisoSimulacao)
	for _, t := range Teorias() {
		fmt.Printf("\n%s\n  ideia: %s\n  prevê: %s\n  não explica: %s\n",
			t.Nome, t.Ideia, t.Preve, t.NaoExplica)
	}
	fmt.Println("\no que não sabemos:")
	for _, q := range NaoSabemos() {
		fmt.Printf("  ? %s\n", q)
	}
}
