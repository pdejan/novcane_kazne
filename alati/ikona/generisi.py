"""Generiše winres/ikona.ico (uplatnica + lupa). Pokretanje: python alati/ikona/generisi.py"""
import os
from PIL import Image, ImageDraw

def crtaj(n):
    s = 4 * n  # crta se uvećano pa smanjuje (glatke ivice)
    img = Image.new("RGBA", (s, s), (0, 0, 0, 0))
    d = ImageDraw.Draw(img)
    k = s / 256
    d.rounded_rectangle([8*k, 8*k, 248*k, 248*k], radius=52*k, fill=(22, 36, 58, 255))
    # uplatnica
    d.rounded_rectangle([40*k, 58*k, 196*k, 168*k], radius=14*k, fill=(242, 194, 58, 255))
    for y, x2 in ((86, 168), (112, 150), (138, 120)):
        d.rounded_rectangle([60*k, (y-6)*k, x2*k, (y+6)*k], radius=6*k, fill=(22, 36, 58, 255))
    # lupa
    cx, cy, r = 160*k, 160*k, 46*k
    d.ellipse([cx-r-10*k, cy-r-10*k, cx+r+10*k, cy+r+10*k], fill=(22, 36, 58, 255))
    d.ellipse([cx-r, cy-r, cx+r, cy+r], fill=(255, 255, 255, 255))
    d.ellipse([cx-r+14*k, cy-r+14*k, cx+r-14*k, cy+r-14*k], fill=(31, 95, 173, 255))
    d.line([cx+r*0.72, cy+r*0.72, 226*k, 226*k], fill=(255, 255, 255, 255), width=int(24*k))
    return img.resize((n, n), Image.LANCZOS)

koren = os.path.join(os.path.dirname(__file__), "..", "..")
velicine = [16, 20, 24, 32, 40, 48, 64, 128, 256]
slike = [crtaj(n) for n in velicine]
slike[-1].save(os.path.join(koren, "winres", "ikona.ico"), sizes=[(n, n) for n in velicine], append_images=slike[:-1])
slike[-1].save(os.path.join(koren, "winres", "ikona.png"))
print("winres/ikona.ico")
