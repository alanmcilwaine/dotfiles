# Shared helpers for agent hooks. Source this file; do not run it.
#
# A project overlay is a personal, uncommitted layer for one repository. It
# lives in the private dotfiles checkout, under the repository's origin URL:
#   ~/.local/share/dt-alan-labs/agents/projects/<host>/<owner>/<repo>/AGENTS.md   instructions
#   ~/.local/share/dt-alan-labs/agents/projects/<host>/<owner>/<repo>/checks.sh   gate run when the agent stops
#   ~/.local/share/dt-alan-labs/agents/projects/<host>/<owner>/<repo>/state.sh    optional, state the checks depend on
# A project with no overlay skips both.

readonly PRIVATE_ROOT="$HOME/.local/share/dt-alan-labs"
readonly STATE_DIR="${TMPDIR:-/tmp}/agents-stop-gate"

require_command() {
    command -v "$1" >/dev/null || {
        echo "agent hook: required command not found: $1" >&2
        exit 1
    }
}

# Read one field from the hook's JSON input.
hook_field() {
    local input="$1" field="$2"
    jq -r --arg field "$field" '.[$field] // empty' <<<"$input"
}

# Identify the project by its full origin URL, as <host>/<owner>/<repo>, so
# every worktree and clone shares one overlay and an unrelated repository with
# the same name never matches. Fails when the directory has no origin remote.
project_key() {
    local dir="$1" url
    url="$(git -C "$dir" remote get-url origin 2>/dev/null)" || return 1
    url="${url%.git}"
    url="${url#*://}"
    url="${url#*@}"
    echo "${url/://}"
}

# Print the overlay directory for a project. Fails when there is none.
overlay_dir() {
    local key overlay
    key="$(project_key "$1")" || return 1
    overlay="$PRIVATE_ROOT/agents/projects/$key"
    [[ -d "$overlay" ]] || return 1
    echo "$overlay"
}

# Hash the commit, the uncommitted changes and the untracked files, so the
# checks run once for each distinct state of the working tree. A repository
# with no commit yet is identified by its untracked files alone.
#
# Checks can also depend on state outside the working tree, such as whether
# the branch is pushed. An overlay names that state by printing it from
# state.sh, and it joins the hash.
#
# Everything runs from the top of the working tree. The agent may stop inside
# a subdirectory, where git lists untracked files relative to that directory
# and git hash-object reads them relative to the top.
working_tree_fingerprint() {
    local top overlay="${2:-}"
    top="$(git -C "$1" rev-parse --show-toplevel)"
    {
        git -C "$top" rev-parse --verify HEAD
        git -C "$top" diff HEAD
        git -C "$top" ls-files --others --exclude-standard
        (cd "$top" && git ls-files --others --exclude-standard | git hash-object --stdin-paths)
        if [[ -n "$overlay" && -e "$overlay/state.sh" ]]; then
            (cd "$top" && bash "$overlay/state.sh") || echo "state.sh failed"
        fi
    } 2>/dev/null | shasum -a 256 | cut -d ' ' -f 1
}
