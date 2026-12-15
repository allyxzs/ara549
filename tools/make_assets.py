#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460): livro-caixa de
balcão com a gaveta abrindo, dados reais da demo."""
from PIL import Image, ImageDraw, ImageFont
import os

ROOT = os.path.join(os.path.dirname(__file__), "..")
W, H = 820, 460

def fonte(tam, negrito=False):
    nomes = ["DejaVuSerif-Bold.ttf" if negrito else "DejaVuSerif.ttf",
             "DejaVuSans-Bold.ttf" if negrito else "DejaVuSans.ttf"]
    for base in ["/usr/share/fonts/truetype/dejavu/", "/usr/share/fonts/"]:
        for n in nomes:
            p = base + n
            if os.path.exists(p):
                return ImageFont.truetype(p, tam)
    return ImageFont.load_default()

LINHAS = [
    ("07/12", "Encomenda escola", "R$ 1.250,00", ""),
    ("07/12", "Fornecedor de papel", "", "R$ 640,00"),
    ("08/12", "Aluguel da loja", "", "R$ 1.500,00"),
    ("10/12", "Encomenda escritório", "R$ 782,00", ""),
    ("12/12", "Encomenda formatura", "R$ 960,00", ""),
    ("12/12", "Venda balcão — sábado", "R$ 412,60", ""),
]

def cena(abertura):
    """abertura: 0 (gaveta fechada) .. 1 (aberta)."""
    img = Image.new("RGB", (W, H), (91, 70, 50))
    d = ImageDraw.Draw(img)
    for x in range(0, W, 92):
        d.line([(x, 0), (x, H)], fill=(84, 64, 45), width=2)
    # livro
    d.rounded_rectangle([60, 26, 760, 336], 10, fill=(253, 246, 227), outline=(138, 109, 59), width=3)
    d.line([(104, 26), (104, 336)], fill=(192, 57, 43), width=2)
    d.polygon([(700, 26), (726, 26), (726, 130), (713, 114), (700, 130)], fill=(142, 35, 35))
    d.text((124, 40), "Livro-Caixa — ARA 549 Pequenos Negócios", font=fonte(24, True), fill=(61, 44, 23))
    d.text((124, 74), "papelaria fictícia · 07–12/12/2026", font=fonte(15), fill=(122, 92, 46))
    y = 112
    for data, desc, cred, deb in LINHAS:
        d.line([(116, y + 26), (744, y + 26)], fill=(232, 220, 192), width=1)
        d.text((124, y), data, font=fonte(15), fill=(61, 44, 23))
        d.text((190, y), desc, font=fonte(15), fill=(61, 44, 23))
        if cred:
            d.text((560, y), cred, font=fonte(15), fill=(30, 107, 60), anchor="ra")
        if deb:
            d.text((720, y), deb, font=fonte(15), fill=(169, 50, 38), anchor="ra")
        y += 30
    d.line([(116, y + 4), (744, y + 4)], fill=(138, 109, 59), width=3)
    d.text((124, y + 12), "Saldo R$ 1.915,40 · Caixa R$ 305,90 · A receber R$ 2.082,00",
           font=fonte(17, True), fill=(61, 44, 23))
    # gaveta
    gy = 352 + int(abertura * 26)
    d.rounded_rectangle([60, gy, 760, gy + 84], 8, fill=(122, 90, 54), outline=(80, 58, 32), width=3)
    d.arc([330, gy + 8, 490, gy + 52], 0, 180, fill=(217, 179, 108), width=5)
    if abertura > 0.35:
        notas = ["1 × R$ 200", "1 × R$ 100", "moedas R$ 5,90"]
        x = 110
        for n in notas:
            d.rounded_rectangle([x, gy + 44, x + 180, gy + 74], 4, fill=(207, 227, 192), outline=(91, 138, 82), width=2)
            d.text((x + 90, gy + 59), n, font=fonte(15, True), fill=(39, 77, 42), anchor="mm")
            x += 200
    else:
        d.text((410, gy + 58), "GAVETA DO BALCÃO", font=fonte(15, True), fill=(247, 234, 210), anchor="mm")
    return img

if __name__ == "__main__":
    cena(1.0).save(os.path.join(ROOT, "assets/print.png"))
    quadros = [cena(min(1.0, i / 5)) for i in range(7)] + [cena(1.0)] * 3 + \
              [cena(max(0.0, 1 - i / 3)) for i in range(1, 4)]
    quadros[0].save(os.path.join(ROOT, "assets/demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=220, loop=0)
    print("assets gerados:", len(quadros), "quadros")
