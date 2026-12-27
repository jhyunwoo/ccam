#!/bin/sh
# Records docs/demo.gif, the README's demo, with vhs 2 (charm.land/vhs/v2) and
# ffmpeg. Everything runs in a throwaway home with sample accounts and a
# stand-in for claude: your own accounts and ~/.claude are never touched, and
# the usage shown is sample data, so nothing asks the network.
set -eu
cd "$(dirname "$0")/.."
root=$PWD

home=$(mktemp -d)
trap 'rm -rf "$home"' EXIT
mkdir -p "$home/tools" "$home/code/acme" "$home/.local/state/ccam/usage"
go build -o "$home/tools/ccam" ./cmd/ccam
cp scripts/demo/claude "$home/tools/claude"
chmod +x "$home/tools/claude"
vhs=$(command -v vhs)

# usage <account> <5-hour %> <hours to its reset> <weekly %> <hours to its reset>
usage() {
	python3 - "$home/.local/state/ccam/usage/$1.json" "$2" "$3" "$4" "$5" <<'PY'
import datetime, json, sys
path, five, five_h, week, week_h = sys.argv[1:]
now = datetime.datetime.now(datetime.timezone.utc)
def window(percent, hours):
    at = now + datetime.timedelta(hours=float(hours))
    return {"percent": float(percent), "resets_at": at.isoformat(), "known": True}
limits = {"five_hour": window(five, five_h), "weekly": window(week, week_h)}
json.dump({"at": now.isoformat(), "limits": limits}, open(path, "w"))
PY
}

demo() {
	env -u CCAM_HOME -u CCAM_PROFILE -u CCAM_RELAY -u CCAM_AGENT -u CLAUDE_CONFIG_DIR \
		-u XDG_CONFIG_HOME -u XDG_DATA_HOME -u XDG_STATE_HOME -u XDG_CACHE_HOME -u XDG_RUNTIME_DIR \
		HOME="$home" PATH="$home/tools:$home/.local/bin:$PATH" "$@"
}

demo ccam add personal >/dev/null
# Fresh for 60 seconds (usage.CacheTTL), longer than the recording takes to
# reach `ccam usage`.
usage personal 72 1.7 41 78
usage work 8 4.2 19 122
demo "$vhs" scripts/demo/demo.tape --output "$root/docs/demo.gif"
