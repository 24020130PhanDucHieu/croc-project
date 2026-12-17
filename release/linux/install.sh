#!/usr/bin/env bash
# croc-desktop: tai ban Linux moi nhat tu GitHub va chay luon.
#   curl -fsSL https://raw.githubusercontent.com/24020130PhanDucHieu/croc-project/main/release/linux/install.sh | bash
set -euo pipefail

BRANCH="${CROC_BRANCH:-main}"
BASE="https://raw.githubusercontent.com/24020130PhanDucHieu/croc-project/$BRANCH/release/linux"
DIR="${CROC_DESKTOP_DIR:-$HOME/.local/share/croc-desktop}"
BIN="$DIR/croc-desktop-linux"

say() { printf '==> %s\n' "$*"; }
fetch() { # fetch <url> <dest>
  if command -v curl >/dev/null 2>&1; then curl -fsSL "$1" -o "$2"
  elif command -v wget >/dev/null 2>&1; then wget -q "$1" -O "$2"
  else echo "Can curl hoac wget." >&2; exit 1; fi
}

mkdir -p "$DIR"
tmp="$(mktemp -d)"; trap 'rm -rf "$tmp"' EXIT

say "Tai ban moi nhat..."
fetch "$BASE/croc-desktop-linux" "$tmp/croc-desktop-linux"
if fetch "$BASE/croc-desktop-linux.sha256" "$tmp/sum" 2>/dev/null; then
  want="$(awk '{print $1}' "$tmp/sum")"
  got="$(sha256sum "$tmp/croc-desktop-linux" | awk '{print $1}')"
  [ "$want" = "$got" ] || { echo "Sai checksum (tai bi loi), thu lai." >&2; exit 1; }
  say "Checksum khop."
fi
chmod +x "$tmp/croc-desktop-linux"
mv -f "$tmp/croc-desktop-linux" "$BIN"

# thu vien chay (GTK3 + webkit2gtk)
if ldd "$BIN" 2>/dev/null | grep -q "not found"; then
  say "Thieu thu vien, dang cai (can sudo)..."
  if command -v apt-get >/dev/null 2>&1; then
    sudo apt-get update -y
    sudo apt-get install -y libgtk-3-0t64 libwebkit2gtk-4.1-0 \
      || sudo apt-get install -y libgtk-3-0 libwebkit2gtk-4.1-0
  else
    echo "Hay cai GTK3 va webkit2gtk-4.1 bang trinh quan ly goi cua ban." >&2
  fi
fi

say "Mo croc-desktop (ban cai tai $BIN)"
nohup "$BIN" "$@" >/dev/null 2>&1 &
disown || true
