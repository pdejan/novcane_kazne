#!/usr/bin/env bash
# Pravi app/rsrc_windows_*.syso (ikona, manifest, informacije o verziji) iz
# winres/. Go ih automatski ugrađuje u .exe pri buildu.
# Potrebno: binutils-mingw-w64 (windres) i cpp.  Upotreba: alati/resursi.sh [verzija]
set -euo pipefail
cd "$(dirname "$0")/.."
VERZIJA="${1:-$(tr -d '\r\n ' < VERZIJA)}"
# Numerički dio (1.2.3) za FILEVERSION; sufiks (-dev.abc1234) ide samo u tekst.
BROJ="${VERZIJA%%-*}"
IFS=. read -r MA MI PA <<<"$BROJ"
printf '#define VERZIJA_BROJ %d,%d,%d,0\n#define VERZIJA_TEKST "%s"\n' "$MA" "${MI:-0}" "${PA:-0}" "$VERZIJA" > winres/verzija.h
for par in 386:i686 amd64:x86_64; do
  arch="${par%%:*}"; prefiks="${par##*:}"
  (cd winres && "${prefiks}-w64-mingw32-windres" \
      --preprocessor=cpp --preprocessor-arg=-E --preprocessor-arg=-xc-header --preprocessor-arg=-DRC_INVOKED \
      -O coff -o "../app/rsrc_windows_${arch}.syso" app.rc)
done
echo "Resursi za verziju $VERZIJA → app/rsrc_windows_{386,amd64}.syso"
