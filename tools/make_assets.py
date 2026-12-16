"""Gera assets/print.png e assets/demo.gif (PIL): marionete de madeira no palco."""
import math
import os
from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
FUNDO, MADEIRA, MADEIRA2, ESCURO = (243, 227, 194), (201, 138, 61), (217, 160, 91), (93, 61, 30)
VERMELHO, CREME, TEXTO = (126, 36, 48), (255, 247, 232), (61, 39, 18)


def fonte(tam, negrito=False):
    for caminho in ("/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf" if negrito
                    else "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
                    "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"):
        if os.path.exists(caminho):
            return ImageFont.truetype(caminho, tam)
    return ImageFont.load_default()


def cena(balanco=0.0):
    W, H = 1200, 760
    img = Image.new("RGB", (W, H), FUNDO)
    d = ImageDraw.Draw(img)
    # cortina e tábuas do palco
    for x in range(0, W, 68):
        d.rectangle([x, 0, x + 34, 58], fill=VERMELHO)
        d.rectangle([x + 34, 0, x + 68, 58], fill=(103, 28, 38))
    d.rectangle([0, 58, W, 66], fill=(201, 162, 75))
    for y in range(660, H, 26):
        d.line([0, y, W, y], fill=(217, 189, 133), width=3)
    d.text((64, 92), "ARA 956 — ROBÔS HUMANOIDES", font=fonte(34, True), fill=TEXTO)
    d.text((64, 134), "marionete de madeira · equilíbrio, juntas e segurança passo a passo",
           font=fonte(20), fill=(107, 74, 38))
    # marionete balançando a partir da barra de controle
    cx, topo = 400, 205
    def p(x, y):
        ang = math.radians(balanco)
        dx, dy = x - cx, y - topo
        return (cx + dx * math.cos(ang) - dy * math.sin(ang),
                topo + dx * math.sin(ang) + dy * math.cos(ang))
    d.rounded_rectangle([cx - 150, topo - 8, cx + 150, topo + 8], 7, fill=ESCURO)
    d.rounded_rectangle([cx - 10, topo - 26, cx + 10, topo + 16], 6, fill=ESCURO)
    cabeca, pescoco = p(cx, 300), p(cx, 332)
    ombro_e, ombro_d = p(cx - 42, 348), p(cx + 42, 348)
    cot_e, cot_d = p(cx - 105, 405), p(cx + 105, 405)
    mao_e, mao_d = p(cx - 128, 462), p(cx + 128, 462)
    quadril_e, quadril_d = p(cx - 26, 452), p(cx + 26, 452)
    joelho_e, joelho_d = p(cx - 38, 545), p(cx + 38, 545)
    pe_e, pe_d = p(cx - 48, 638), p(cx + 48, 638)
    for destino, origem_x in ((cabeca, cx), (mao_e, cx - 135), (mao_d, cx + 135),
                              (joelho_e, cx - 70), (joelho_d, cx + 70)):
        d.line([(origem_x, topo), destino], fill=(107, 74, 38), width=2)
    d.ellipse([cabeca[0] - 38, cabeca[1] - 38, cabeca[0] + 38, cabeca[1] + 38],
              fill=MADEIRA2, outline=(138, 98, 56), width=4)
    for olho in (-13, 13):
        ex, ey = p(cx + olho, 294)
        d.ellipse([ex - 4, ey - 4, ex + 4, ey + 4], fill=TEXTO)
    d.arc([cabeca[0] - 16, cabeca[1] + 2, cabeca[0] + 16, cabeca[1] + 24], 15, 165,
          fill=TEXTO, width=3)
    d.rounded_rectangle([p(cx - 46, 330)[0], 330, p(cx + 46, 462)[0], 462], 24,
                        fill=MADEIRA, outline=(138, 98, 56), width=4)
    for a, b in ((ombro_e, cot_e), (cot_e, mao_e), (ombro_d, cot_d), (cot_d, mao_d),
                 (quadril_e, joelho_e), (joelho_e, pe_e), (quadril_d, joelho_d), (joelho_d, pe_d)):
        d.line([a, b], fill=(181, 122, 52), width=24)
    caixa = p(cx + 150, 430)
    d.rounded_rectangle([caixa[0] - 36, caixa[1] - 30, caixa[0] + 36, caixa[1] + 30], 5,
                        fill=(169, 113, 58), outline=(107, 74, 38), width=3)
    d.line([(caixa[0] - 36, caixa[1]), (caixa[0] + 36, caixa[1])], fill=(107, 74, 38), width=3)
    for junta in (pescoco, ombro_e, ombro_d, cot_e, cot_d, mao_e, mao_d,
                  quadril_e, quadril_d, joelho_e, joelho_d, pe_e, pe_d):
        d.ellipse([junta[0] - 10, junta[1] - 10, junta[0] + 10, junta[1] + 10],
                  fill=VERMELHO, outline=CREME, width=3)
    for pe in (pe_e, pe_d):
        d.ellipse([pe[0] - 30, pe[1] + 6, pe[0] + 30, pe[1] + 24], fill=ESCURO)
    # ficha da tarefa ao lado
    d.rounded_rectangle([720, 230, 1130, 610], 14, fill=CREME, outline=(201, 168, 106), width=3)
    d.text((752, 258), "pegar caixa de 5 kg", font=fonte(25, True), fill=TEXTO)
    linhas = ["1 aproximar os pés · 13,0 cm", "2 inclinar e alcançar · 6,0 cm",
              "3 fechar as mãos · 4,5 cm", "4 levantar e recuar · 23,0 cm",
              "5 pousar na mesa · 11,0 cm", "", "veredito: SEGURO",
              "margem mínima 4,5 cm"]
    for i, linha in enumerate(linhas):
        cor = (78, 122, 46) if "SEGURO" in linha else TEXTO
        d.text((752, 312 + i * 38), linha, font=fonte(21, "SEGURO" in linha), fill=cor)
    d.text((64, H - 44), "SIMULAÇÃO ROTULADA — sem hardware real · 127.0.0.1:9560",
           font=fonte(17), fill=(107, 74, 38))
    return img


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena(1.2).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(2.2 * math.sin(i / 10 * 6.283)) for i in range(10)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=300, loop=0)
    print("assets gerados: print.png, demo.gif")


if __name__ == "__main__":
    main()
