#!/bin/sh
# Release the `agents` plugin: bump version, validate, commit, push, update the local install.
#
#   ./release.sh            # all three steps, patch bump  (1.1.0 -> 1.1.1)
#   ./release.sh minor      # all three steps, minor bump  (1.1.0 -> 1.2.0)
#   ./release.sh major      # all three steps, major bump  (1.1.0 -> 2.0.0)
#   ./release.sh 1.4.0      # all three steps, exact version
#
# Or one step at a time, when the machine that builds a release cannot push it
# (a sandbox without push credentials):
#
#   ./release.sh prepare [patch|minor|major|X.Y.Z]   # bump, validate, commit. No network.
#   ./release.sh publish                             # push the release commit on HEAD
#   ./release.sh install                             # update this machine's plugin install
#
# `install` updates only the machine it runs on; run it on every machine that uses the plugin.
# After it finishes, restart Claude Code to load the new version.
set -eu

cd "$(dirname "$0")"
MANIFEST=.claude-plugin/plugin.json
MARKETPLACE=normannoble
PLUGIN=agents

version() {
  python3 -c "import json;print(json.load(open('$MANIFEST'))['version'])"
}

prepare() {
  if [ -n "$(git status --porcelain)" ]; then
    echo "Working tree is not clean. Commit or stash first." >&2
    git status --short >&2
    exit 1
  fi

  current=$(version)
  bump="${1:-patch}"
  case "$bump" in
    patch|minor|major)
      new=$(python3 - "$current" "$bump" <<'EOF'
import sys
major, minor, patch = (int(x) for x in sys.argv[1].split('.'))
kind = sys.argv[2]
if kind == 'major': major, minor, patch = major + 1, 0, 0
elif kind == 'minor': minor, patch = minor + 1, 0
else: patch += 1
print(f"{major}.{minor}.{patch}")
EOF
) ;;
    *[!0-9.]*|'') echo "Not a version or bump: $bump" >&2; exit 2 ;;
    *) new="$bump" ;;
  esac

  echo "$current -> $new"
  python3 - "$MANIFEST" "$new" <<'EOF'
import json, sys
path, version = sys.argv[1], sys.argv[2]
data = json.load(open(path))
data['version'] = version
with open(path, 'w') as f:
    json.dump(data, f, indent=2)
    f.write('\n')
EOF

  if ! claude plugin validate . >/dev/null; then
    git checkout -- "$MANIFEST"
    echo "claude plugin validate failed; version left at $current." >&2
    exit 1
  fi
  git add "$MANIFEST"
  git commit -q -m "Release $PLUGIN v$new"
  echo "committed v$new ($(git rev-parse --short HEAD)); publish with: ./release.sh publish"
}

publish() {
  subject=$(git log -1 --format=%s)
  expected="Release $PLUGIN v$(version)"
  if [ "$subject" != "$expected" ]; then
    echo "HEAD is not a release commit (wanted \"$expected\", found \"$subject\")." >&2
    echo "Run ./release.sh prepare first." >&2
    exit 1
  fi
  git push
  echo "pushed v$(version)"
}

install() {
  claude plugin marketplace update "$MARKETPLACE"
  claude plugin update "$PLUGIN@$MARKETPLACE"
  echo
  echo "Installed $PLUGIN v$(version). Restart Claude Code to load it."
}

case "${1:-}" in
  prepare) shift; prepare "$@"
    echo "no push credentials here? ask for a host publish of sha $(git rev-parse --short HEAD) instead" ;;
  publish) publish ;;
  install) install ;;
  -h|--help) sed -n '2,17p' "$0" | sed 's/^# \{0,1\}//' ;;
  *) prepare "$@"; publish; install ;;
esac
