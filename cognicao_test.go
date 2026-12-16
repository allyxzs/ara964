package main

import (
	"math"
	"strings"
	"testing"
)

func TestDemoDeterministica(t *testing.T) {
	a, b := ResultadoDemo(), ResultadoDemo()
	if a.Acuracia != b.Acuracia || a.InterferenciaMs != b.InterferenciaMs {
		t.Fatal("demo não é determinística")
	}
	if a.Total != 18 || len(a.Grupos) != 3 {
		t.Fatalf("demo inesperada: total=%d grupos=%d", a.Total, len(a.Grupos))
	}
	if !a.Simulacao || !strings.Contains(a.Aviso, "Não mede consciência") {
		t.Fatal("aviso de simulação ausente")
	}
}

func TestInterferenciaPositivaNaDemo(t *testing.T) {
	r := ResultadoDemo()
	if r.InterferenciaMs <= 0 {
		t.Fatalf("incongruente deveria ser mais lento: %.0f ms", r.InterferenciaMs)
	}
	// congruente mediana dos acertos: 480,495,505,512,530 -> 505
	// incongruente: 640,660,688,705 -> 674 ; diferença 169
	if math.Abs(r.InterferenciaMs-169) > 0.001 {
		t.Fatalf("interferência esperada 169, veio %.1f", r.InterferenciaMs)
	}
}

func TestAmplitudeMemoria(t *testing.T) {
	if got := ResultadoDemo().AmplitudeMemoria; got != 6 {
		t.Fatalf("amplitude esperada 6, veio %d", got)
	}
}

func TestMediana(t *testing.T) {
	if mediana(nil) != 0 || mediana([]int{5}) != 5 ||
		mediana([]int{1, 3}) != 2 || mediana([]int{9, 1, 5}) != 5 {
		t.Fatal("mediana errada")
	}
}

func TestAcuraciaPorGrupo(t *testing.T) {
	r := ResultadoDemo()
	esperado := map[string]float64{
		"atencao/congruente":   5.0 / 6,
		"atencao/incongruente": 4.0 / 6,
		"memoria/sequencia":    4.0 / 6,
	}
	for _, g := range r.Grupos {
		if math.Abs(g.Acuracia-esperado[g.Nome]) > 0.001 {
			t.Fatalf("%s: acurácia %.3f, esperado %.3f", g.Nome, g.Acuracia, esperado[g.Nome])
		}
	}
}

func TestEntradasInvalidas(t *testing.T) {
	if _, err := Avaliar(Sessao{}); err == nil {
		t.Fatal("sessão vazia deveria falhar")
	}
	ruim := Sessao{Tentativas: []Tentativa{
		{Tipo: "sonho", Condicao: "lucido", Correta: true, TempoMs: 100},
	}}
	if _, err := Avaliar(ruim); err == nil {
		t.Fatal("tipo desconhecido deveria falhar")
	}
	ruim.Tentativas[0] = Tentativa{Tipo: "memoria", Condicao: "sequencia", Correta: true, TempoMs: 100, Tamanho: 99}
	if _, err := Avaliar(ruim); err == nil {
		t.Fatal("tamanho absurdo deveria falhar")
	}
	ruim.Tentativas[0] = Tentativa{Tipo: "atencao", Condicao: "congruente", Correta: true, TempoMs: -5}
	if _, err := Avaliar(ruim); err == nil {
		t.Fatal("tempo negativo deveria falhar")
	}
}

func TestTeoriasCompletas(t *testing.T) {
	teorias := Teorias()
	if len(teorias) != 4 {
		t.Fatalf("esperava 4 teorias, veio %d", len(teorias))
	}
	for _, teoria := range teorias {
		if teoria.Ideia == "" || teoria.Preve == "" || teoria.NaoExplica == "" {
			t.Fatalf("teoria incompleta: %+v", teoria)
		}
	}
	if len(NaoSabemos()) < 3 {
		t.Fatal("lista do que não sabemos curta demais")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	a := GraficoSVG()
	if a != GraficoSVG() || !strings.HasPrefix(a, "<svg") ||
		!strings.Contains(a, "não mede consciência") {
		t.Fatal("gráfico não determinístico ou sem ressalva")
	}
}
