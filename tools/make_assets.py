#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, deterministic)."""
import os
from PIL import Image, ImageDraw, ImageFont
ROOT=os.path.join(os.path.dirname(os.path.abspath(__file__)),"..")
ACC=tuple(int("#22d3ee"[i:i+2],16) for i in (1,3,5))
def font(s,bold=False):
    for p in ["/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"]:
        if os.path.exists(p): return ImageFont.truetype(p,s)
    return ImageFont.load_default()
def frame(w,h,phase=0):
    im=Image.new("RGB",(w,h),(7,11,20)); d=ImageDraw.Draw(im,"RGBA")
    for i in range(h): d.line([(0,i),(w,i)],fill=(7+i*10//h,11+i*14//h,20+i*22//h))
    d.rounded_rectangle([36,30,w-36,int(h*.52)],radius=30,fill=(255,255,255,18),outline=ACC+(220,),width=3)
    motif="notebook"
    if motif=="map":
        for x,y in [(0.2,0.3),(0.55,0.42),(0.8,0.25)]: d.ellipse([w*x-14,h*y-14,w*x+14,h*y+14],fill=ACC+(255,)); d.polygon([(w*x-12,h*y+8),(w*x+12,h*y+8),(w*x,h*y+34)],fill=ACC+(255,))
        d.line([(w*.2,h*.3),(w*.55,h*.42),(w*.8,h*.25)],fill=(74,222,128,200),width=5)
    elif motif=="notebook":
        for i in range(6): y=70+i*34; d.line([(70,y),(w-70,y)],fill=(103,232,249,120),width=2)
        for i in range(7): d.ellipse([48,58+i*36,68,78+i*36],outline=ACC+(255,),width=4)
    elif motif=="checklist":
        for c in range(3):
            x=60+c*(w-120)//3
            for r in range(4):
                y=64+r*44; d.rounded_rectangle([x,y,x+26,y+26],radius=6,outline=ACC+(255,),width=3)
                if (r+c+phase)%3: d.line([(x+5,y+14),(x+11,y+21),(x+22,y+5)],fill=ACC+(255,),width=4)
    elif motif=="flask":
        for c in range(4):
            x=90+c*(w-180)//3; d.polygon([(x-16,70),(x+16,70),(x+44,190),(x-44,190)],outline=ACC+(255,),width=4)
            d.rectangle([x-34,140-phase*2,x+34,186],fill=ACC+(150,))
    else:
        d.rectangle([50,int(h*.44),w-50,int(h*.47)],fill=ACC+(255,))
        for c in range(6):
            x=80+c*(w-160)//5; d.rounded_rectangle([x,80+(c%2)*26,x+54,150+(c%2)*26],radius=12,fill=(255,255,255,28),outline=ACC+(220,),width=3)
    d.text((58,int(h*.55)),"ARA 1696",font=font(30,True),fill=ACC)
    d.text((58,int(h*.62)),"Laboratory Notebook Keeper",font=font(40,True),fill=(255,255,255))
    d.text((58,int(h*.72)),"Bound lab notebook spread · EN / PT / ES · 127.0.0.1:16960",font=font(24),fill=(203,213,225))
    for c in range(3):
        x=58+c*((w-140)//3); d.rounded_rectangle([x,int(h*.8),x+(w-180)//3,int(h*.94)],radius=20,fill=(255,255,255,16),outline=(255,255,255,60))
        d.text((x+20,int(h*.835)),["99" if 1696==1699 else "OK","EN·PT·ES","LOCAL"][c],font=font(30,True),fill=ACC)
    return im
os.makedirs(os.path.join(ROOT,"assets"),exist_ok=True)
frame(1200,750).save(os.path.join(ROOT,"assets","print.png"))
frames=[frame(640,400,p) for p in range(12)]
frames[0].save(os.path.join(ROOT,"assets","demo.gif"),save_all=True,append_images=frames[1:],duration=140,loop=0)
print("assets ok")
