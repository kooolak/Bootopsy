#!/bin/bash
# Saves the emulator's screen. usage: shot.sh NAME out.png
W=${WORK:-$(cd "$(dirname "$0")/.." && pwd)/work}/vm-$1; echo "screendump $W/s.ppm" | socat - unix-connect:"$W/mon" >/dev/null; sleep 1; convert "$W/s.ppm" "$2"
