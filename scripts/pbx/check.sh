#!/bin/sh
set -eu
cd "$(dirname "$0")/../.."
mkdir -p .local
run=$(mktemp -d "$PWD/.local/sip.XXXXXX")
echo "$run" >.local/latest-sip
mkdir "$run/clips"
if command -v ffmpeg >/dev/null; then encoder=ffmpeg;else encoder=$(.local/media/bin/python -c 'import imageio_ffmpeg as f; print(f.get_ffmpeg_exe())');fi
for lang in en hi ta; do
 "$encoder" -loglevel error -i "internal/desk/preview/$lang.mp3" -ac 1 -ar 8000 -acodec pcm_s16le "$run/clips/$lang.wav"
done
docker build -q -t relay-m11-pbx scripts/pbx
box=$(docker run --rm -d --network none --cap-drop ALL --security-opt no-new-privileges relay-m11-pbx)
trap 'docker logs "$box" >"$run/log" 2>&1 || true; docker stop -t 2 "$box" >/dev/null || true' EXIT
docker cp "$run/clips/." "$box:/clips"
for i in $(seq 1 40);do
 if docker exec "$box" asterisk -rx 'core waitfullybooted' 2>/dev/null | grep -qi 'fully booted';then break;fi
 sleep 1
done
docker exec "$box" asterisk -rx 'pjsip show endpoints' | grep receiver
for lang in en hi ta;do
mkdir -p "$run/$lang/outgoing"
RELAY_SIP_LANGUAGE="$lang" RELAY_ISOLATED_SPOOL="$run/$lang" ./scripts/local go test -v -count=1 -run '^TestIsolatedPBX$' ./internal/recovery
set -- "$run/$lang"/outgoing/*.call
test "$#" = 1
docker exec -i "$box" sh -c 'cat >/var/spool/asterisk/request && mv /var/spool/asterisk/request /var/spool/asterisk/outgoing/relay.call' <"$1"
sleep 16
docker cp "$box:/proof/received.wav" "$run/$lang/received.wav"
python3 scripts/pbx/verify.py "$run/$lang"
docker exec "$box" mv /proof/received.wav "/proof/$lang.wav"
done
