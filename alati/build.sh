#!/usr/bin/env bash
# Build Windows .exe (32-bitni – radi na 32- i 64-bitnom Windowsu 7–11).
# Za Windows 7 MORA se koristiti Go 1.20.x (posljednja verzija koja ga podržava).
# Upotreba: alati/build.sh [verzija]   → dist/NovcaneKazne.exe
set -euo pipefail
cd "$(dirname "$0")/.."
VERZIJA="${1:-$(tr -d '\r\n ' < VERZIJA)}"
GOVER="$(go env GOVERSION)"
case "$GOVER" in
  go1.20*) ;;
  *) echo "UPOZORENJE: $GOVER – .exe neće raditi na Windowsu 7 (potreban Go 1.20.x)" >&2 ;;
esac
if command -v i686-w64-mingw32-windres >/dev/null && command -v x86_64-w64-mingw32-windres >/dev/null; then
  alati/resursi.sh "$VERZIJA"
else
  echo "windres nije instaliran – koriste se postojeći app/*.syso" >&2
fi
mkdir -p dist
GOOS=windows GOARCH=386 CGO_ENABLED=0 go build -trimpath \
  -ldflags "-H windowsgui -s -w -X main.verzijaAplikacije=$VERZIJA" \
  -o dist/NovcaneKazne.exe ./app
ls -l dist/NovcaneKazne.exe
