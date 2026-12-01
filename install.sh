#!/usr/bin/env bash
# Installs or updates the aidlc-agent-crew agents and skills for the current user.
set -euo pipefail

REPO="https://github.com/sayeed1999/aidlc-agent-crew.git"
tmp=""

install_into() { # usage: install_into <agents|skills> <destination>
  local src="$tmp/kit/$1" dest="$2" list="$2/.aidlc-installed" item name
  [ -d "$src" ] || { echo "missing $1/ in repo, stopping" >&2; exit 1; }
  mkdir -p "$dest"
  # remove the previous install, so renamed or deleted files don't linger
  if [ -f "$list" ]; then
    while IFS= read -r name; do
      if [ -n "$name" ]; then rm -rf "${dest:?}/$name"; fi
    done < "$list"
  fi
  : > "$list"
  for item in "$src"/*; do
    name="${item##*/}"
    rm -rf "${dest:?}/$name"
    cp -R "$item" "$dest/$name"
    echo "$name" >> "$list"
  done
  echo "installed $1 -> $dest"
}

# OpenCode needs <name>.md files and rejects the "tools: A, B" line, so convert them.
make_opencode_agents() {
  local out="$tmp/kit/opencode-agents" file name mode
  mkdir -p "$out"
  for file in "$tmp/kit/agents"/*.agent.md; do
    name="${file##*/}"
    name="${name%.agent.md}"
    mode="all"
    if [ "$name" = "orchestrator" ]; then mode="primary"; fi
    awk -v mode="$mode" '
      { sub(/\r$/, "") }
      /^---$/ && fence < 2 {
        fence++
        print
        if (fence == 1) print "mode: " mode
        if (fence == 2 && skills != "")
          print "\nBefore any work, load these skills with the skill tool: " skills "."
        next
      }
      fence == 1 {
        if ($0 ~ /^description:/) print
        if ($0 ~ /^skills:/) { skills = $0; sub(/^skills: *\[/, "", skills); sub(/\] *$/, "", skills) }
        next
      }
      { print }
    ' "$file" > "$out/$name.md"
  done
}

main() {
  command -v git >/dev/null || { echo "git is required" >&2; exit 1; }
  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT
  git clone --quiet --depth 1 "$REPO" "$tmp/kit"

  make_opencode_agents
  local opencode="${XDG_CONFIG_HOME:-$HOME/.config}/opencode"

  # OpenCode reads skills from ~/.agents/skills and ~/.claude/skills
  install_into skills "$HOME/.agents/skills"
  install_into skills "$HOME/.claude/skills"
  install_into skills "$HOME/.cursor/skills"
  install_into skills "$HOME/.copilot/skills"   # VS Code Copilot

  install_into agents "$HOME/.agents/agents"
  install_into agents "$HOME/.claude/agents"
  install_into agents "$HOME/.cursor/agents"
  install_into agents "$HOME/.copilot/agents"   # VS Code Copilot
  install_into opencode-agents "$opencode/agents"

  echo "Done. Restart your editor or CLI session."
}

# called last, so a partly downloaded script does nothing
main "$@"
