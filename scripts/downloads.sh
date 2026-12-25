#!/bin/sh
# Keeps a daily copy of the release download counts, which GitHub only gives
# as running totals. macOS; reads the public GitHub API, no login.
#
#   scripts/downloads.sh install    snapshot now and every day at 12:00 (launchd)
#   scripts/downloads.sh snapshot   save today's totals (again: replaces today's)
#   scripts/downloads.sh report     downloads per day and per month
#   scripts/downloads.sh uninstall  stop the daily run; the snapshots stay
#
# Snapshots: ~/Library/Application Support/ccam-downloads/YYYY-MM-DD.json,
# {"<tag>/<file>": total}. A day counts from the snapshot before it, so a
# missed day is included in the next one.
set -eu

dir="${CCAM_DOWNLOADS_DIR:-$HOME/Library/Application Support/ccam-downloads}"
label=dev.ccam.downloads
plist="$HOME/Library/LaunchAgents/$label.plist"

snapshot() {
  mkdir -p "$dir"
  tmp=$(mktemp -d "$dir/.tmp.XXXXXX")
  trap 'rm -rf "$tmp"' EXIT
  page=1
  while :; do
    curl -fsSL --retry 6 --retry-all-errors --max-time 60 -H "Accept: application/vnd.github+json" \
      "https://api.github.com/repos/jhyunwoo/ccam/releases?per_page=100&page=$page" > "$tmp/page"
    n=$(jq length "$tmp/page")
    cat "$tmp/page" >> "$tmp/all"
    [ "$n" -eq 100 ] || break
    page=$((page + 1))
  done
  jq -s 'add | map(.tag_name as $t | .assets[] | {key: "\($t)/\(.name)", value: .download_count})
    | from_entries | if length == 0 then error("no release files") else . end' "$tmp/all" > "$tmp/out"
  day=$(date +%F)
  mv "$tmp/out" "$dir/$day.json"
  echo "$day: $(jq 'add' "$dir/$day.json") downloads in total"
}

report() {
  set -- "$dir"/????-??-??.json
  [ -e "$1" ] || { echo "downloads: no snapshots in $dir" >&2; exit 1; }
  # installs: checksums.txt, which install.sh, install.ps1 and ccam update each
  # fetch once. Bots and release tests are in every column.
  jq -nr '
    def row: [.day, .all, .installs, .darwin, .linux, .windows] | @tsv;
    def total($d): {day: $d, all: (map(.all) | add), installs: (map(.installs) | add),
      darwin: (map(.darwin) | add), linux: (map(.linux) | add), windows: (map(.windows) | add)};
    [inputs | {day: (input_filename | split("/") | last | rtrimstr(".json")), n: .}] as $s
    | [range(1; $s | length) as $i | $s[$i - 1].n as $old
        | [$s[$i].n | to_entries[] | {key, value: ([.value - ($old[.key] // 0), 0] | max)}] as $d
        | def sum(f): [$d[] | select(.key | f) | .value] | add // 0;
        {day: $s[$i].day, all: sum(true), installs: sum(endswith("/checksums.txt")),
         darwin: sum(contains("_darwin_")), linux: sum(contains("_linux_")), windows: sum(contains("_windows_"))}] as $days
    | "first snapshot \($s[0].day), \($s[0].n | add) downloads before it",
      (["day", "all", "installs", "darwin", "linux", "windows"] | @tsv),
      ($days[] | row),
      "",
      ($days | group_by(.day[:7])[] | total(.[0].day[:7]) | row)
  ' "$@"
}

install_job() {
  mkdir -p "$dir" "$HOME/Library/LaunchAgents"
  # launchd may not read an external drive, so it runs a copy.
  cp "$0" "$dir/downloads.sh"
  cat > "$plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>$label</string>
  <key>ProgramArguments</key>
  <array><string>/bin/sh</string><string>$dir/downloads.sh</string><string>snapshot</string></array>
  <key>StartCalendarInterval</key>
  <dict><key>Hour</key><integer>12</integer><key>Minute</key><integer>0</integer></dict>
  <key>RunAtLoad</key><true/>
  <key>StandardOutPath</key><string>$dir/log.txt</string>
  <key>StandardErrorPath</key><string>$dir/log.txt</string>
</dict>
</plist>
EOF
  launchctl bootout "gui/$(id -u)/$label" 2>/dev/null || true
  launchctl bootstrap "gui/$(id -u)" "$plist"
  echo "downloads: daily at 12:00, into $dir"
}

case "${1:-}" in
snapshot) snapshot ;;
report) report ;;
install) install_job ;;
uninstall)
  launchctl bootout "gui/$(id -u)/$label" 2>/dev/null || true
  rm -f "$plist"
  ;;
*) echo "usage: scripts/downloads.sh install|snapshot|report|uninstall" >&2; exit 2 ;;
esac
