#!/bin/sh
set -eu
if [ "$#" -lt 1 ] || [ "$#" -gt 2 ]; then echo "Usage: sh install.sh BINARY [WORKSPACE]" >&2; exit 2; fi
binary=$1
workspace=${2:-.}
[ -f "$binary" ] || { echo 'Binary must be a file.' >&2; exit 1; }
workspace=$(cd "$workspace" && pwd)
hooks="$workspace/.github/hooks"
dir="$hooks/loop-dog"
config="$hooks/loop-dog-go.json"
[ ! -e "$dir" ] && [ ! -e "$config" ] || { echo 'Loop Dog Go destination exists; remove or back it up first.' >&2; exit 1; }
mkdir -p "$dir"
cp "$binary" "$dir/loop-dog"
chmod 755 "$dir/loop-dog"
printf '{}\n' > "$dir/config.json"
cat > "$config" <<'EOF'
{
  "version": 1,
  "hooks": {
    "preToolUse": [{"type":"command","bash":"./.github/hooks/loop-dog/loop-dog","timeoutSec":10}],
    "postToolUse": [{"type":"command","bash":"./.github/hooks/loop-dog/loop-dog","timeoutSec":10}],
    "subagentStop": [{"type":"command","bash":"./.github/hooks/loop-dog/loop-dog","timeoutSec":10}]
  }
}
EOF
echo "Installed Loop Dog in $workspace. Select Copilot and verify the hook in a new session."
