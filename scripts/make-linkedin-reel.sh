#!/bin/zsh
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUT="$ROOT/site/src/assets/ator-linkedin-reel.mp4"
TMP="$(mktemp -d /tmp/ator-reel.XXXXXX)"
trap 'rm -rf "$TMP"' EXIT

FF="$(command -v ffmpeg)"
FONT="/System/Library/Fonts/Chalkboard.ttc"
MONO="/System/Library/Fonts/Menlo.ttc"
W=1080
H=1920
FPS=30

base="color=c=0x07141c:s=${W}x${H}:r=${FPS}:d=4"
text_filter="drawbox=x=42:y=42:w=996:h=1836:color=0x39e6bd@0.55:t=4,drawbox=x=58:y=58:w=964:h=1804:color=0x6e93a5@0.45:t=2"

make_card() {
  local n="$1"; shift
  "$FF" -y -f lavfi -i "$base" -vf "$text_filter,$*" -c:v libx264 -pix_fmt yuv420p -preset medium -crf 18 "$TMP/$n.mp4" >/dev/null 2>&1
}

make_card 01 "drawtext=fontfile='$FONT':text='AToR':fontcolor=0x48e0bb:fontsize=112:x=(w-text_w)/2:y=520,drawtext=fontfile='$FONT':text='Agent to Runtime':fontcolor=0xf3f7f6:fontsize=74:x=(w-text_w)/2:y=670,drawtext=fontfile='$FONT':text='From idea to running agents.':fontcolor=0xa9c0cc:fontsize=45:x=(w-text_w)/2:y=790,drawtext=fontfile='$FONT':text='A local-first control plane for AI work.':fontcolor=0x48e0bb:fontsize=38:x=(w-text_w)/2:y=880"

make_card 02 "drawtext=fontfile='$MONO':text='\\$ pip install ator':fontcolor=0xf4d06f:fontsize=43:x=110:y=430,drawtext=fontfile='$MONO':text='\\$ ator up -f agent.yaml':fontcolor=0xf4d06f:fontsize=43:x=110:y=540,drawtext=fontfile='$MONO':text='\\$ ator pipeline run -f workflow.yaml':fontcolor=0xf4d06f:fontsize=37:x=110:y=650,drawtext=fontfile='$MONO':text='\\$ ator logs -f triage':fontcolor=0xf4d06f:fontsize=43:x=110:y=760,drawtext=fontfile='$FONT':text='One command surface. Every run inspectable.':fontcolor=0xf3f7f6:fontsize=43:x=110:y=980,drawtext=fontfile='$FONT':text='Portable definitions · explicit permissions':fontcolor=0x48e0bb:fontsize=38:x=110:y=1060"

"$FF" -y -loop 1 -i "$ROOT/site/src/assets/console-overview.png" -t 5 -vf "scale=960:-1:force_original_aspect_ratio=decrease,pad=960:675:(ow-iw)/2:(oh-ih)/2:color=0x0b1e2b,drawbox=x=58:y=260:w=964:h=730:color=0x48e0bb@0.7:t=4,drawtext=fontfile='$FONT':text='SEE THE WHOLE RUNTIME':fontcolor=0xf3f7f6:fontsize=52:x=65:y=120,drawtext=fontfile='$FONT':text='Models · agents · runs · health':fontcolor=0xa9c0cc:fontsize=34:x=65:y=185" -r "$FPS" -c:v libx264 -pix_fmt yuv420p -preset medium -crf 18 "$TMP/03.mp4" >/dev/null 2>&1

make_card 04 "drawtext=fontfile='$FONT':text='THE ARCHITECTURE':fontcolor=0xf3f7f6:fontsize=56:x=(w-text_w)/2:y=145,drawbox=x=105:y=430:w=350:h=170:color=0x102d3c@1:t=4,drawtext=fontfile='$FONT':text='LOCAL MODELS':fontcolor=0x48e0bb:fontsize=34:x=157:y=490,drawtext=fontfile='$FONT':text='CPU / GPU':fontcolor=0xa9c0cc:fontsize=29:x=195:y=540,drawbox=x=625:y=430:w=350:h=170:color=0x102d3c@1:t=4,drawtext=fontfile='$FONT':text='CLOUD MODELS':fontcolor=0x48e0bb:fontsize=34:x=660:y=490,drawtext=fontfile='$FONT':text='OpenAI · Claude · more':fontcolor=0xa9c0cc:fontsize=25:x=655:y=540,drawbox=x=105:y=850:w=350:h=170:color=0x102d3c@1:t=4,drawtext=fontfile='$FONT':text='MCP TOOLS':fontcolor=0x48e0bb:fontsize=34:x=175:y=910,drawtext=fontfile='$FONT':text='Jira · Gmail · GitHub':fontcolor=0xa9c0cc:fontsize=27:x=155:y=960,drawbox=x=625:y=850:w=350:h=170:color=0x102d3c@1:t=4,drawtext=fontfile='$FONT':text='WORKFLOWS':fontcolor=0x48e0bb:fontsize=34:x=680:y=910,drawtext=fontfile='$FONT':text='Parallel · dependent':fontcolor=0xa9c0cc:fontsize=27:x=690:y=960,drawline=x1=455:y1=515:x2=625:y2=515:color=0x48e0bb@0.8:t=4,drawline=x1=455:y1=935:x2=625:y2=935:color=0x48e0bb@0.8:t=4,drawline=x1=540:y1=600:x2=540:y2=850:color=0x48e0bb@0.8:t=4,drawtext=fontfile='$FONT':text='SECRET MANAGER  ·  POLICY  ·  LOGS':fontcolor=0xf4d06f:fontsize=32:x=(w-text_w)/2:y=1270"

"$FF" -y -loop 1 -i "$ROOT/site/src/assets/console-workflows.png" -t 5 -vf "scale=960:-1:force_original_aspect_ratio=decrease,pad=960:675:(ow-iw)/2:(oh-ih)/2:color=0x0b1e2b,drawbox=x=58:y=260:w=964:h=730:color=0xf4d06f@0.7:t=4,drawtext=fontfile='$FONT':text='MULTI-AGENT WORKFLOWS':fontcolor=0xf3f7f6:fontsize=50:x=65:y=120,drawtext=fontfile='$FONT':text='Plan · build · test · observe':fontcolor=0xa9c0cc:fontsize=34:x=65:y=185" -r "$FPS" -c:v libx264 -pix_fmt yuv420p -preset medium -crf 18 "$TMP/05.mp4" >/dev/null 2>&1

"$FF" -y -loop 1 -i "$ROOT/site/src/assets/console-mcp.png" -t 5 -vf "scale=960:-1:force_original_aspect_ratio=decrease,pad=960:675:(ow-iw)/2:(oh-ih)/2:color=0x0b1e2b,drawbox=x=58:y=260:w=964:h=730:color=0x48e0bb@0.7:t=4,drawtext=fontfile='$FONT':text='CONNECT THE TOOLS':fontcolor=0xf3f7f6:fontsize=52:x=65:y=120,drawtext=fontfile='$FONT':text='MCP catalog · secrets · explicit grants':fontcolor=0xa9c0cc:fontsize=32:x=65:y=185" -r "$FPS" -c:v libx264 -pix_fmt yuv420p -preset medium -crf 18 "$TMP/06.mp4" >/dev/null 2>&1

make_card 07 "drawtext=fontfile='$FONT':text='BUILD. RUN. OBSERVE.':fontcolor=0x48e0bb:fontsize=64:x=(w-text_w)/2:y=560,drawtext=fontfile='$FONT':text='Agents that stay portable.':fontcolor=0xf3f7f6:fontsize=54:x=(w-text_w)/2:y=700,drawtext=fontfile='$FONT':text='Runs that stay visible.':fontcolor=0xf3f7f6:fontsize=54:x=(w-text_w)/2:y=790,drawtext=fontfile='$FONT':text='AToR':fontcolor=0xf4d06f:fontsize=100:x=(w-text_w)/2:y=1010,drawtext=fontfile='$FONT':text='ator.buildnautomate.com':fontcolor=0xa9c0cc:fontsize=34:x=(w-text_w)/2:y=1160"

printf "file '%s/01.mp4'\nfile '%s/02.mp4'\nfile '%s/03.mp4'\nfile '%s/04.mp4'\nfile '%s/05.mp4'\nfile '%s/06.mp4'\nfile '%s/07.mp4'\n" "$TMP" "$TMP" "$TMP" "$TMP" "$TMP" "$TMP" "$TMP" > "$TMP/concat.txt"
"$FF" -y -f concat -safe 0 -i "$TMP/concat.txt" -vf "format=yuv420p" -c:v libx264 -preset medium -crf 20 -movflags +faststart "$OUT" >/dev/null 2>&1
echo "$OUT"
