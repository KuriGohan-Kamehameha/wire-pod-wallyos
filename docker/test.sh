#!/usr/bin/env bash
# Starts a wire-pod image and checks that its page answers and that settings stay after a restart and an update
# (a new container with the same volume).
#   docker/test.sh IMAGE [PLATFORM]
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
kept() {
    in_it curl -fsS -m 10 http://localhost:8080/api/get_custom_intents_json | grep -q docker-test || fail "lost a custom command after $1"
    in_it curl -fsS -m 10 http://localhost:8080/api/get_weather_api | grep -q weatherapi.com || fail "lost its settings after $1"
}

start
answers
in_it curl -fsS -m 10 http://localhost:8080/ | grep -qi '<html' || fail "has no page"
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
