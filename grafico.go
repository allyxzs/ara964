package main

import (
	"fmt"
	"strings"
)

// GraficoSVG: acurácia e tempo mediano por grupo da demo, desenhados
// como o feixe do farol varrendo três setores. Determinístico.
func GraficoSVG() string {
	r := ResultadoDemo()
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="920" height="540" viewBox="0 0 920 540">` + "\n")
	b.WriteString(`<rect width="920" height="540" fill="#101c2c"/>` + "\n")
	// cabeça em silhueta à esquerda, farol aceso dentro
	b.WriteString(`<path d="M190 60 C270 82 302 156 288 228 L300 330 L190 330 L184 262 C128 248 96 204 104 148 C110 100 142 70 190 60 Z" fill="#1d2f47"/>` + "\n")
	b.WriteString(`<polygon points="178,150 430,96 430,204" fill="#f2c14e" opacity="0.20"/>` + "\n")
	b.WriteString(`<polygon points="178,150 40,116 40,184" fill="#f2c14e" opacity="0.13"/>` + "\n")
	b.WriteString(`<path d="M160 236 L170 162 L188 162 L198 236 Z" fill="#e8e2d2"/>` + "\n")
	b.WriteString(`<rect x="162" y="192" width="34" height="14" fill="#b03a3a"/>` + "\n")
	b.WriteString(`<rect x="166" y="140" width="26" height="22" fill="#f2c14e"/>` + "\n")
	b.WriteString(`<path d="M162 140 L179 122 L196 140 Z" fill="#b03a3a"/>` + "\n")
	b.WriteString(`<text x="460" y="56" font-family="Georgia,serif" font-size="25" fill="#e9dcc0" text-anchor="middle">Atenção e memória de brinquedo (sessão fictícia)</text>` + "\n")
	fmt.Fprintf(&b, `<text x="460" y="82" font-family="Georgia,serif" font-style="italic" font-size="14" fill="#a9b8cc" text-anchor="middle">acurácia geral %.3f (%d/%d) · interferência %.0f ms · amplitude %d itens</text>`+"\n",
		r.Acuracia, r.Acertos, r.Total, r.InterferenciaMs, r.AmplitudeMemoria)

	cores := []string{"#7fb069", "#e08a2e", "#5b8e7d"}
	x0, largura := 360.0, 430.0
	for i, g := range r.Grupos {
		y := 150.0 + float64(i)*112
		fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" font-family="Georgia,serif" font-size="16" fill="#e9dcc0">%s</text>`+"\n",
			x0, y, g.Nome)
		// barra de acurácia
		fmt.Fprintf(&b, `<rect x="%.0f" y="%.0f" width="%.0f" height="20" rx="4" fill="#24344d"/>`+"\n",
			x0, y+10, largura)
		fmt.Fprintf(&b, `<rect x="%.0f" y="%.0f" width="%.1f" height="20" rx="4" fill="%s"/>`+"\n",
			x0, y+10, largura*g.Acuracia, cores[i%len(cores)])
		fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" font-family="monospace" font-size="13" fill="#e9dcc0">acurácia %.3f</text>`+"\n",
			x0+largura+12, y+25, g.Acuracia)
		// barra de tempo (escala 0..2000 ms)
		fmt.Fprintf(&b, `<rect x="%.0f" y="%.0f" width="%.0f" height="14" rx="4" fill="#24344d"/>`+"\n",
			x0, y+42, largura)
		fmt.Fprintf(&b, `<rect x="%.0f" y="%.0f" width="%.1f" height="14" rx="4" fill="#a9b8cc"/>`+"\n",
			x0, y+42, largura*g.TempoMedianoMs/2000)
		fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" font-family="monospace" font-size="13" fill="#a9b8cc">mediana %.0f ms</text>`+"\n",
			x0+largura+12, y+54, g.TempoMedianoMs)
	}
	b.WriteString(`<text x="460" y="512" font-family="monospace" font-size="11" fill="#7d90ab" text-anchor="middle">laboratório conceitual rotulado · não mede consciência · 127.0.0.1:9640</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
