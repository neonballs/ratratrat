#!/usr/bin/env python3
"""Generate the ratratrat desktop icon (assets/ratratrat.png).

Low-poly rat face in the game's palette: grey-blue fur, pink ears and snout,
red eyes, and a yellow collar band. 64x64, drawn with plain rectangles so it
reads as pixel art at any launcher size.
"""
from PIL import Image

S = 64
img = Image.new("RGB", (S, S), (20, 16, 40))
px = img.load()


def rect(x0, y0, x1, y1, c):
    for y in range(max(0, y0), min(S, y1)):
        for x in range(max(0, x0), min(S, x1)):
            px[x, y] = c


# background gradient
for y in range(S):
    t = y / (S - 1)
    c = (int(24 - 12 * t), int(18 - 10 * t), int(46 - 22 * t))
    rect(0, y, S, y + 1, c)

# ears
rect(8, 6, 24, 22, (214, 132, 140))
rect(40, 6, 56, 22, (214, 132, 140))
rect(11, 9, 21, 19, (238, 160, 168))
rect(43, 9, 53, 19, (238, 160, 168))

# head (grey-blue)
rect(10, 16, 54, 46, (128, 136, 156))
rect(12, 18, 52, 44, (150, 158, 180))

# snout
rect(22, 38, 42, 52, (214, 132, 140))
rect(22, 38, 42, 42, (238, 160, 168))

# nose tip
rect(28, 44, 36, 50, (60, 46, 58))

# eyes
rect(17, 26, 25, 34, (255, 70, 60))
rect(39, 26, 47, 34, (255, 70, 60))
rect(19, 28, 22, 31, (255, 240, 230))
rect(41, 28, 44, 31, (255, 240, 230))

# whiskers
rect(4, 44, 20, 46, (230, 230, 240))
rect(4, 49, 18, 51, (230, 230, 240))
rect(44, 44, 60, 46, (230, 230, 240))
rect(46, 49, 60, 51, (230, 230, 240))

# collar band (the player's collar colour)
rect(10, 46, 54, 53, (255, 200, 60))
rect(10, 46, 54, 48, (255, 226, 120))

img.save("assets/ratratrat.png")
print("wrote assets/ratratrat.png")
