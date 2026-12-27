#!/bin/bash
# Installs WirePod-mac.dmg for real, sets wire-pod up, and starts it again. Only for GitHub's Macs (see build.yml):
# never run it on a Mac that has wire-pod.
# Usage: ./test.sh WirePod-mac.dmg 1.4.0
set -euo pipefail
DMG=$1; VERSION=$2; APP=/Applications/WirePod.app; BIN=$APP/Contents/MacOS/WirePod; URL=http://127.0.0.1:8080
CONF="$HOME/Library/Application Support/wire-pod"
[ "${GITHUB_ACTIONS:-}" = true ] && [ ! -e "$APP" ] && [ ! -e "$CONF" ] || { echo "Not on a clean GitHub Mac"; exit 1; }
mkdir -p shots
fail() { echo "FAILED: $1"; screencapture -x shots/failed.png || true; curl -s -m 5 $URL/api/get_debug_logs | tail -40 || true; ls ~/Library/Logs/DiagnosticReports 2>/dev/null || true; exit 1; }
until_ok() { # seconds, what, command...
  local n=$1 what=$2; shift 2
  for ((i = 0; i < n; i++)); do "$@" >/dev/null 2>&1 && { echo "ok: $what"; return; }; sleep 1; done
  fail "$what"
}
running() { pgrep -f "^$BIN" ; }
page() { curl -fsS -m 3 $URL/ | grep -q "<title>wire-pod"; }
robots() { [ "$(curl -kfsS -m 3 https://127.0.0.1:443/ok)" = ok ]; }
# nobody is there to press the buttons
no_windows() { while sleep 6; do screencapture -x "shots/$(date +%H%M%S).png" || true; pkill -x osascript || true; done; }

echo "== install"
sw_vers -productVersion; uname -m
M=$(mktemp -d); hdiutil attach -quiet -nobrowse -readonly -mountpoint "$M" "$DMG"
[ "$(readlink "$M/Applications")" = /Applications ] || fail "Applications folder in the disk image"
ditto "$M/WirePod.app" "$APP"; hdiutil detach -quiet "$M"
codesign --verify --deep --strict "$APP" || fail "signature"
plutil -lint "$APP/Contents/Info.plist"
for a in x86_64 arm64; do
  lipo "$BIN" -verify_arch $a || fail "$a"
  if otool -arch $a -L "$BIN" | tail -n +2 | grep -vE "^\s*(/usr/lib/|/System/|@executable_path/)"; then fail "needs a library that isn't in the app"; fi
done

echo "== first start"
no_windows & W=$!; trap 'kill $W 2>/dev/null || true' EXIT
open "$APP"
until_ok 120 "page" page
curl -fsS -m 5 $URL/api-wallyos/server_info; echo
v=$(curl -sS -m 30 $URL/api/get_version_info) # asks GitHub, which sometimes refuses its own machines
case $v in
  *"error communicating with github"*) echo "version: GitHub didn't answer" ;;
  *"\"installedversion\":\"$VERSION\""*) case $v in *WirePod-mac.dmg*) echo "ok: version" ;; *) fail "download address: $v" ;; esac ;;
  *) fail "version: $v" ;;
esac

echo "== set up"
curl -fsS -m 10 -H 'Content-Type: application/json' -d '{"language":"en-US"}' $URL/api/set_stt_info; echo
model() { s=$(curl -fsS -m 5 $URL/api/get_download_status); echo "$s" >> status.txt; [[ $s == *success* ]]; }
until_ok 180 "speech model" model
curl -fsS -m 10 $URL/api-chipper/use_ep; echo
until_ok 30 "robot port 443" robots
[ "$(curl -fsS -m 3 http://127.0.0.1:80/ok)" = ok ] && echo "ok: port 80" || fail "port 80"
curl -fsS -m 5 $URL/api/get_debug_logs > log.txt
grep "Text (from test)" log.txt || fail "speech test"
grep -qE "Text \(from test\): *[a-z]" log.txt || fail "speech test heard nothing"
[ -d "$CONF/vosk/models/en-US/model" ] || fail "model folder"

echo "== Bluetooth (these Macs have none, it may only say so)"
curl -sS -m 25 $URL/api-ble/init || true; echo
running >/dev/null || fail "Bluetooth stopped the app"

echo "== start again"
pkill -f "^$BIN"; until_ok 15 "stopped" bash -c "! pgrep -f '^$BIN'"
open "$APP" --args -d
until_ok 60 "robot port 443 with the saved settings" robots
until_ok 10 "page" page
open -n "$APP"; sleep 8
[ "$(running | wc -l)" -eq 1 ] || fail "two at the same time"
echo "== all good"
