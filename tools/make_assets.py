#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) do ARA 812.

Cena: a mesa do mestre de RPG — escudo dobrado com tabelas, mapa
quadriculado da masmorra (semente 812, dados reais da demo), bandeja
de dados poliédricos e ficha da Lia. O GIF anima o d20 rolando na
bandeja até parar no 20. Só PIL, determinístico.
"""
import math
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
LARG, ALT = 820, 460

FONTES = [
    "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf",
    "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf",
]
FONTES_REG = [
    "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
    "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
]


def fonte(tamanho, negrito=True):
    for caminho in FONTES if negrito else FONTES_REG:
        if os.path.exists(caminho):
            return ImageFont.truetype(caminho, tamanho)
    return ImageFont.load_default()


# Masmorra da demo (semente 812) resumida para o mapa da cena:
# salas como retângulos (x, y, larg, alt) em grade 44x26 + corredores.
SALAS = [(1, 1, 7, 5), (9, 1, 7, 5), (25, 1, 7, 5), (35, 1, 7, 5),
         (17, 5, 8, 5), (1, 10, 7, 5), (10, 12, 7, 5), (26, 12, 7, 5),
         (35, 17, 7, 5), (17, 18, 8, 5), (1, 19, 7, 5), (10, 20, 7, 4)]
CORREDORES = [((4, 3), (12, 3)), ((12, 3), (21, 7)), ((21, 7), (28, 3)),
              ((28, 3), (38, 3)), ((4, 12), (13, 14)), ((13, 14), (29, 14)),
              ((21, 20), (38, 19)), ((4, 21), (13, 22)), ((13, 22), (21, 20)),
              ((21, 7), (21, 20))]


def desenhar_mapa(d, ox, oy, celula=9):
    d.rectangle([ox - 6, oy - 6, ox + 44 * celula + 6, oy + 26 * celula + 6],
                fill=(243, 233, 210), outline=(59, 42, 24), width=2)
    for gx in range(0, 45, 2):
        d.line([ox + gx * celula, oy, ox + gx * celula, oy + 26 * celula],
               fill=(226, 211, 172))
    for gy in range(0, 27, 2):
        d.line([ox, oy + gy * celula, ox + 44 * celula, oy + gy * celula],
               fill=(226, 211, 172))
    for (x1, y1), (x2, y2) in CORREDORES:
        d.line([ox + x1 * celula, oy + y1 * celula, ox + x2 * celula, oy + y1 * celula],
               fill=(200, 170, 120), width=celula - 2)
        d.line([ox + x2 * celula, oy + y1 * celula, ox + x2 * celula, oy + y2 * celula],
               fill=(200, 170, 120), width=celula - 2)
    for (x, y, l, a) in SALAS:
        d.rectangle([ox + x * celula, oy + y * celula,
                     ox + (x + l) * celula, oy + (y + a) * celula],
                    fill=(239, 227, 196), outline=(74, 56, 35), width=2)
    # entrada (E) e saída (S) como na demo
    ex, ey = ox + 29 * celula, oy + 14 * celula
    d.ellipse([ex - 8, ey - 8, ex + 8, ey + 8], fill=(46, 107, 70))
    d.text((ex, ey), "E", font=fonte(11), fill=(255, 255, 255), anchor="mm")
    sx, sy = ox + 4 * celula, oy + 3 * celula
    d.ellipse([sx - 8, sy - 8, sx + 8, sy + 8], fill=(138, 51, 36))
    d.text((sx, sy), "S", font=fonte(11), fill=(255, 255, 255), anchor="mm")


def desenhar_dado(d, cx, cy, raio, cor, rotulo, valor, giro=0):
    pontos = []
    for i in range(6):
        ang = math.radians(60 * i + giro)
        pontos.append((cx + raio * math.cos(ang), cy + raio * math.sin(ang)))
    d.polygon(pontos, fill=cor, outline=(255, 255, 255), width=2)
    interno = [(cx + raio * 0.55 * math.cos(math.radians(60 * i + 30 + giro)),
                cy + raio * 0.55 * math.sin(math.radians(60 * i + 30 + giro)))
               for i in range(3)]
    d.polygon(interno, outline=(255, 255, 255), width=1)
    d.text((cx, cy - 4), str(valor), font=fonte(int(raio * 0.72)),
           fill=(255, 255, 255), anchor="mm")
    d.text((cx, cy + raio + 11), rotulo, font=fonte(11),
           fill=(243, 233, 210), anchor="mm")


def cena(quadro=0, total=12):
    img = Image.new("RGB", (LARG, ALT), (42, 26, 10))
    d = ImageDraw.Draw(img)
    # tampo da mesa
    for i in range(ALT):
        tom = 58 - i // 18
        d.line([0, i, LARG, i], fill=(tom + 18, tom - 4, tom - 28))
    # escudo do mestre (três painéis)
    for (x0, x1, cor) in [(24, 196, (94, 18, 32)), (196, 624, (110, 20, 35)),
                          (624, 796, (94, 18, 32))]:
        d.rounded_rectangle([x0, 16, x1, 118], radius=8, fill=cor,
                            outline=(44, 8, 16), width=3)
    d.text((110, 30), "DIFICULDADE", font=fonte(12), fill=(232, 201, 143), anchor="mm")
    for i, linha in enumerate(["Rato · 2,4s trivial", "Goblin · 6,5s fácil",
                               "Ogromago · 20,6s", "Dragão · quase mortal"]):
        d.text((36, 50 + i * 17), linha, font=fonte(12, False), fill=(243, 226, 194))
    d.text((410, 38), "ARA 812 · GAME DESIGN", font=fonte(25), fill=(243, 226, 194), anchor="mm")
    d.text((410, 66), "Role o d20, confira o DPS — a mesa decide com números.",
           font=fonte(13, False), fill=(232, 201, 143), anchor="mm")
    d.text((410, 94), "Lia, a Ladina · nível 10 · DPS bruto 81,0",
           font=fonte(14), fill=(255, 255, 255), anchor="mm")
    d.text((710, 30), "MONTE CARLO", font=fonte(12), fill=(232, 201, 143), anchor="mm")
    for i, linha in enumerate(["10.000 lutas · semente 812", "vitórias 100,0%",
                               "rodadas médias 21,19", "ouro/vitória 120,1"]):
        d.text((634, 50 + i * 17), linha, font=fonte(11, False), fill=(243, 226, 194))

    # mapa quadriculado
    desenhar_mapa(d, 30, 140, celula=9)
    d.text((30, 140 + 26 * 9 + 16),
           "Masmorra semente 812 · 12 salas · 545 tiles · conectada · E→S 49 passos",
           font=fonte(12, False), fill=(232, 201, 143))

    # bandeja de dados
    d.rounded_rectangle([468, 140, 796, 322], radius=14, fill=(23, 48, 31),
                        outline=(74, 47, 22), width=6)
    d.text((632, 158), "BANDEJA DE DADOS", font=fonte(13), fill=(232, 201, 143), anchor="mm")
    dados = [("d4", 3, (122, 74, 158)), ("d6", 5, (176, 58, 46)),
             ("d8", 7, (31, 111, 139)), ("d10", 9, (192, 122, 26)),
             ("d12", 11, (46, 125, 82))]
    for i, (rotulo, valor, cor) in enumerate(dados):
        desenhar_dado(d, 516 + i * 58, 212, 24, cor, rotulo, valor)
    # d20 animado: rola e para no 20
    if total > 1:
        progresso = quadro / (total - 1)
    else:
        progresso = 1
    valores = [4, 17, 9, 13, 2, 18, 7, 15, 11, 19, 20, 20]
    valor = valores[min(quadro, len(valores) - 1)]
    cx = 540 + int(150 * min(progresso * 1.15, 1))
    salto = abs(math.sin(progresso * math.pi * 3)) * 26 * (1 - progresso)
    cy = 284 - int(salto)
    giro = int(quadro * 37) % 360 if quadro < total - 2 else 0
    desenhar_dado(d, cx, cy, 30, (94, 18, 32), "d20", valor, giro=giro)
    if quadro >= total - 2:
        d.text((632, 344), "CRÍTICO! A mesa inteira levanta.",
               font=fonte(14), fill=(255, 220, 130), anchor="mm")

    # ficha embaixo da bandeja
    d.rounded_rectangle([468, 356, 796, 438], radius=4, fill=(253, 246, 224),
                        outline=(179, 155, 98), width=2)
    d.text((484, 366), "FICHA · OGROMAGO DA PONTE", font=fonte(13), fill=(59, 42, 24))
    d.text((484, 390), "derrotar em 20,6s · sofre 393,2 (46,3% da vida)",
           font=fonte(12, False), fill=(90, 70, 45))
    d.text((484, 410), "dificuldade: equilibrado · 340 XP · 120,0 de ouro",
           font=fonte(12, False), fill=(90, 70, 45))
    return img


def main():
    assets = os.path.join(RAIZ, "assets")
    os.makedirs(assets, exist_ok=True)
    cena(11, 12).save(os.path.join(assets, "print.png"))
    quadros = [cena(i, 12) for i in range(12)]
    quadros[0].save(os.path.join(assets, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    print("assets/print.png e assets/demo.gif gerados (820x460, 12 quadros)")


if __name__ == "__main__":
    main()
