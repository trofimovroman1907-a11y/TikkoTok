#!/usr/bin/env python3
"""Turn the AI-generated stills in assets/ into vertical loop videos, covers and avatars."""
import subprocess, sys, os
from pathlib import Path
import imageio_ffmpeg

ROOT = Path(__file__).resolve().parent.parent
FF = imageio_ffmpeg.get_ffmpeg_exe()
ASSETS = ROOT / "assets"
VID = ROOT / "backend/data/uploads/seed"
COV = ROOT / "backend/data/images/seed"
AVA = ROOT / "backend/data/images/avatars"
for d in (VID, COV, AVA):
    d.mkdir(parents=True, exist_ok=True)

SLUGS = ["dance", "food", "fashion", "skate", "cat", "gaming", "fjord", "fitness", "studio", "print"]

def run(args):
    subprocess.run(args, check=True, stdout=subprocess.DEVNULL, stderr=subprocess.PIPE)

for i, slug in enumerate(SLUGS):
    src = ASSETS / f"{slug}.jpg"
    if not src.exists():
        print("missing", src); continue
    # cover 720x1280
    run([FF, "-y", "-i", str(src), "-vf",
         "scale=720:1280:force_original_aspect_ratio=increase,crop=720:1280,setsar=1",
         "-q:v", "3", str(COV / f"{slug}.jpg")])
    # avatar square crop, face-ish (upper third)
    run([FF, "-y", "-i", str(src), "-vf",
         "crop=iw*0.55:iw*0.55:iw*0.225:ih*0.06,scale=320:320,setsar=1",
         "-q:v", "3", str(AVA / f"{slug}.jpg")])
    # 7s ken-burns loop, silent
    zoom = "zoompan=z='min(zoom+0.00045,1.13)':x='iw/2-(iw/zoom/2)':y='ih/2-(ih/zoom/2)':d=175:s=720x1280:fps=25"
    vf = f"scale=1440:2560:force_original_aspect_ratio=increase,crop=1440:2560,{zoom},format=yuv420p"
    run([FF, "-y", "-loglevel", "error", "-loop", "1", "-i", str(src), "-t", "7",
         "-vf", vf, "-c:v", "libx264", "-preset", "veryfast", "-crf", "30",
         "-movflags", "+faststart", "-an", str(VID / f"{slug}.mp4")])
    print("ok", slug, round((VID / f"{slug}.mp4").stat().st_size/1024), "KB video",
          round((COV / f"{slug}.jpg").stat().st_size/1024), "KB cover")
