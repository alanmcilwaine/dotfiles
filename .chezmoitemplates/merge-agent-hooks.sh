#!/usr/bin/env bash
# Add the shared agent hook to a harness's hook configuration.
# The harness and other tools also write this file, so only the entries for
# ~/.agents/hooks and the learn command are managed here and everything else passes through unchanged.
set -euo pipefail

current="$(cat)"
[[ -n "$current" ]] || current='{}'

jq '
  def ensure_hook(event; cmd):
    .hooks[event] = (
      (.hooks[event] // [])
      | if any(.[]; any(.hooks[]?; .command == cmd)) then .
        else . + [{hooks: [{type: "command", command: cmd}]}]
        end
    );
  def ensure_startup_line(cmd):
    .hooks.SessionStart = (
      (.hooks.SessionStart // [])
      | if any(.[]; any(.hooks[]?; .command == cmd)) then .
        else . + [{matcher: "startup", hooks: [{type: "command", command: cmd, timeout: 5}]}]
        end
    );
  def remove_hook(event; cmd):
    if .hooks[event] then
      .hooks[event] |= map(select(any(.hooks[]?; .command == cmd) | not))
      | if .hooks[event] == [] then del(.hooks[event]) else . end
    else . end;
  ensure_hook("SessionStart"; "\"$HOME/.agents/hooks/session-start\"")
{{- if hasPrefix "dot_claude/" .chezmoi.sourceFile }}
  | ensure_startup_line("\"$HOME/.local/bin/learn\" hook")
{{- end }}
  | remove_hook("Stop"; "\"$HOME/.agents/hooks/stop-gate\"")
' <<<"$current"
