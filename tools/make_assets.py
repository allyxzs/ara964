#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) a partir da saída
REAL de `./bin/ara964 demo` — acurácias, interferência e amplitude
parseadas na hora. Cena: farol aceso dentro de uma cabeça em
silhueta, feixe varrendo a noite e o diário de bordo ao lado."""
import math
import re
import subprocess
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
L, A = 820, 460
FD = "/usr/share/fonts/truetype/dejavu/"


def fonte(nome, tam):
    return ImageFont.truetype(FD + nome, tam)


SERIF_B = lambda t: fonte("DejaVuSerif-Bold.ttf", t)  # noqa: E731
SERIF_I = lambda t: fonte("DejaVuSerif.ttf", t)  # noqa: E731
MONO = lambda t: fonte("DejaVuSansMono.ttf", t)  # noqa: E731

ROTULOS = {"atencao/congruente": "atenção congruente",
           "atencao/incongruente": "atenção incongruente",
           "memoria/sequencia": "memória (sequências)"}
CORES = [(127, 176, 105), (224, 138, 46), (91, 142, 125)]


def ler_demo():
    saida = subprocess.run([str(RAIZ / "bin" / "ara964"), "demo"],
                           capture_output=True, text=True, check=True, cwd=RAIZ).stdout
    grupos = [(nome, float(ac), int(ms)) for nome, ac, ms in re.findall(
        r"grupo (\S+): acuracia=([\d.]+) tempo_mediano_ms=(\d+)", saida)]
    acuracia = re.search(r"acuracia: ([\d.]+) \((\d+)/(\d+)\)", saida)
    interferencia = int(re.search(r"interferencia_ms: (\d+)", saida).group(1))
    amplitude = int(re.search(r"amplitude_memoria: (\d+)", saida).group(1))
    if len(grupos) != 3 or not acuracia:
        sys.exit("demo inesperada")
    return grupos, acuracia.groups(), interferencia, amplitude


def cabeca(d):
    # silhueta de perfil (polígono suave aproximado à mão)
    pontos = [(198, 104), (246, 112), (278, 140), (286, 178), (300, 204),
              (288, 216), (292, 232), (282, 252), (262, 268), (268, 356),
              (196, 356), (192, 292), (148, 274), (118, 234), (112, 186),
              (128, 142), (160, 116)]
    d.polygon(pontos, fill=(36, 52, 77), outline=(84, 112, 143), width=2)


def farol(d, angulo):
    cx, cy = 205, 196
    for sinal, alfa in [(1, 66), (-1, 40)]:
        dx = sinal * 210
        dy = math.tan(math.radians(angulo)) * dx * sinal
        d.polygon([(cx, cy), (cx + dx, cy + dy - 52), (cx + dx, cy + dy + 52)],
                  fill=(242, 193, 78, alfa))
    d.polygon([(184, 292), (193, 214), (217, 214), (226, 292)],
              fill=(232, 226, 210))
    d.rectangle([187, 242, 223, 258], fill=(176, 58, 58))
    d.rectangle([191, 186, 219, 212], fill=(242, 193, 78))
    d.polygon([(187, 186), (205, 166), (223, 186)], fill=(176, 58, 58))
    d.rectangle([176, 292, 234, 302], fill=(138, 90, 43))
    d.ellipse([cx - 8, cy - 8, cx + 8, cy + 8], fill=(255, 243, 207))


def cena(dados, angulo=4, revelados=3):
    grupos, (acuracia, acertos, total), interferencia, amplitude = dados
    img = Image.new("RGB", (L, A), (16, 28, 44))
    d = ImageDraw.Draw(img, "RGBA")
    for i in range(90):  # estrelas fixas determinísticas
        x, y = (i * 137) % L, (i * 89) % A
        d.ellipse([x, y, x + 2, y + 2], fill=(233, 220, 192, 150))
    d.text((30, 18), "ARA 964 · Farol na Cabeça", font=SERIF_B(24),
           fill=(233, 220, 192))
    d.text((30, 50), "Consciência & Cognição — laboratório conceitual rotulado",
           font=SERIF_I(14), fill=(169, 184, 204))
    farol(d, angulo)
    cabeca(d)
    farol(d, angulo)  # farol por cima da silhueta, feixe atravessando
    # diário de bordo
    d.rounded_rectangle([448, 92, 792, 428], 8, fill=(247, 239, 219),
                        outline=(201, 180, 138), width=2)
    for y in range(122, 420, 26):
        d.line([(462, y), (778, y)], fill=(214, 196, 158), width=1)
    d.text((468, 104), "DIÁRIO DE BORDO (sessão fictícia)", font=SERIF_B(15),
           fill=(91, 74, 47))
    d.text((468, 134),
           f"acurácia {acuracia.replace('.', ',')} ({acertos}/{total}) · "
           f"interf. {interferencia} ms · ampl. {amplitude}",
           font=MONO(13), fill=(58, 44, 24))
    for i, (nome, ac, ms) in enumerate(grupos[:revelados]):
        y = 178 + i * 72
        d.text((468, y), ROTULOS[nome], font=SERIF_B(14), fill=(58, 44, 24))
        d.rounded_rectangle([468, y + 22, 468 + 250, y + 40], 4, fill=(232, 220, 196))
        d.rounded_rectangle([468, y + 22, 468 + 250 * ac, y + 40], 4, fill=CORES[i])
        d.text((728, y + 22), f"{ac:.3f}".replace(".", ","), font=MONO(13),
               fill=(58, 44, 24))
        d.text((468, y + 46), f"mediana {ms} ms", font=MONO(12), fill=(122, 100, 64))
    d.text((468, 398), "não mede consciência · 127.0.0.1:9640",
           font=MONO(12), fill=(87, 20, 42))
    return img


def main():
    dados = ler_demo()
    cena(dados).save(RAIZ / "assets" / "print.png")
    quadros = []
    for i in range(12):
        angulo = -13 + 28 * (i / 11)
        quadros.append(cena(dados, angulo=angulo, revelados=min(3, 1 + i // 4)))
    quadros[0].save(RAIZ / "assets" / "demo.gif", save_all=True,
                    append_images=quadros[1:], duration=420, loop=0)
    print("assets gerados: print.png e demo.gif (12 quadros)")


if __name__ == "__main__":
    main()
