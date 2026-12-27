#!/usr/bin/env bash
# Starts a wire-pod image and checks that its page answers and that settings stay after a restart and an update
# (a new container with the same volume).
#   docker/test.sh IMAGE [PLATFORM]          START_ONLY=1: only that it starts and has a page
set -euo pipefail
image=$1
platform=${2:-}
name=wire-pod-test-$$
trap 'docker rm -f "$name" >/dev/null 2>&1; docker volume rm "$name" >/dev/null 2>&1' EXIT

start() { docker run -d --name "$name" ${platform:+--platform "$platform"} -v "$name:/data" "$image" >/dev/null; }
in_it() { docker exec "$name" "$@"; }
fail() { echo "$image: $1"; docker logs "$name" 2>&1 | tail -40; exit 1; }
answers() {
    for _ in $(seq 1 120); do
        if in_it curl -fsS -m 5 http://localhost:8080/ok >/dev/null 2>&1; then return 0; fi
        sleep 1
    done
    fail "doesn't answer"
}
# reads the whole page before looking in it: "curl | grep -q" fails when grep stops reading first
has() { local page; page=$(in_it curl -fsS -m 20 "http://localhost:8080/$1") && [[ $page == *"$2"* ]]; }
kept() {
    has api/get_custom_intents_json docker-test || fail "lost a custom command after $1"
    has api/get_weather_api weatherapi.com || fail "lost its settings after $1"
}

start
answers
has "" '<html' || fail "has no page"
if [ -n "${START_ONLY:-}" ]; then echo "$image: starts and answers"; exit 0; fi
post() { in_it curl -fsS -m 10 -H 'Content-Type: application/json' -d "$2" "http://localhost:8080/api/$1" >/dev/null || fail "$1 failed"; }
post add_custom_intent '{"name":"docker-test","description":"test","utterances":["docker test"],"intent":"intent_system_sleep"}'
post set_weather_api '{"provider":"weatherapi.com","key":"docker-key"}'
kept "saving"
docker restart "$name" >/dev/null
answers
kept "a restart"
docker rm -f "$name" >/dev/null
start
answers
kept "an update"
echo "$image: starts, answers and keeps its settings"
