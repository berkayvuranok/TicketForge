#!/usr/bin/env bash
# Automate earnable GitHub profile achievements for berkayvuranok/TicketForge.
#
# Usage:
#   gh auth login
#   ./scripts/earn-github-achievements.sh
#
# Optional:
#   CO_AUTHOR_NAME="Friend Name"
#   CO_AUTHOR_EMAIL="friend@users.noreply.github.com"

set -euo pipefail

REPO="${GITHUB_REPOSITORY:-berkayvuranok/TicketForge}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"

log()  { echo "▸ $*"; }
warn() { echo "! $*"; }
err()  { echo "✗ $*" >&2; }

require_gh() {
  command -v gh >/dev/null 2>&1 || { err "Install GitHub CLI: brew install gh"; exit 1; }
  gh auth status >/dev/null 2>&1 || { err "Run: gh auth login"; exit 1; }
}

merge_pr() {
  local branch="$1"
  local title="$2"
  local body="$3"
  local yolo="${4:-false}"
  local coauthor="${5:-}"

  cd "$ROOT"
  git fetch origin main
  git checkout "$branch"
  git pull origin "$branch" 2>/dev/null || true

  if [[ -n "$coauthor" ]]; then
    git commit --allow-empty -m "$title" -m "Co-authored-by: $coauthor" 2>/dev/null || true
    git push origin "$branch" 2>/dev/null || true
  fi

  local pr_url pr_num
  pr_url=$(gh pr create --repo "$REPO" --base main --head "$branch" --title "$title" --body "$body" 2>/dev/null || \
    gh pr list --repo "$REPO" --head "$branch" --json url -q '.[0].url')
  pr_num="${pr_url##*/}"

  if [[ "$yolo" == "true" ]]; then
    log "YOLO merge PR #$pr_num (no review)"
  else
    log "Merging PR #$pr_num"
  fi

  gh pr merge "$pr_num" --repo "$REPO" --merge --admin --delete-branch 2>/dev/null || \
    gh pr merge "$pr_num" --repo "$REPO" --merge --delete-branch

  git checkout main
  git pull origin main
}

earn_quickdraw() {
  log "Quickdraw..."
  local num
  num=$(gh issue create --repo "$REPO" \
    --title "chore: housekeeping" \
    --body "Safe to close — GitHub Quickdraw achievement." \
    | grep -oE '[0-9]+$')
  gh issue close "$num" --repo "$REPO"
  gh api "repos/${REPO}/issues/${num}/reactions" -f content=heart >/dev/null 2>&1 || true
  log "Quickdraw + heart reaction on #$num"
}

enable_discussions() {
  gh api "repos/${REPO}" -X PATCH -f has_discussions=true >/dev/null 2>&1 || \
    warn "Enable Discussions manually in repo Settings"
}

print_manual() {
  cat <<'EOF'

Manual steps (cannot automate):
  • Galaxy Brain    → 2 accepted answers at github.com/orgs/community/discussions
  • Starstruck      → 16 stars on a repo (share & ask friends)
  • Public Sponsor  → github.com/sponsors ($1+/mo)
  • Open Sourcerer  → merged PRs in 2+ public repos
  • Pair Extraordinaire → set CO_AUTHOR_* and re-run, or co-author with a friend

Not earnable: Arctic Code Vault, Mars 2020 Contributor
Badges may take up to 24h to appear.
EOF
}

main() {
  require_gh
  cd "$ROOT"
  log "User: $(gh api user -q .login) | Repo: $REPO"

  enable_discussions
  earn_quickdraw

  merge_pr "chore/github-ci-templates" \
    "chore: add GitHub Actions CI and community templates" \
    "Adds CI workflow, issue/PR templates for open-source hygiene."

  merge_pr "docs/readme-badges-license" \
    "docs: add README badges and MIT license" \
    "Adds CI/demo/license shields and LICENSE file."

  if [[ -n "${CO_AUTHOR_NAME:-}" && -n "${CO_AUTHOR_EMAIL:-}" ]]; then
    merge_pr "docs/contributing-guide" \
      "docs: add contributing guide" \
      "Adds CONTRIBUTING.md." \
      "false" \
      "${CO_AUTHOR_NAME} <${CO_AUTHOR_EMAIL}>"
  else
    merge_pr "chore/yolo-merge" \
      "chore: open source housekeeping" \
      "YOLO merge without review." \
      "true"
    warn "Pair Extraordinaire: set CO_AUTHOR_NAME + CO_AUTHOR_EMAIL and merge a co-authored PR"
  fi

  print_manual
  log "Done → https://github.com/$(gh api user -q .login)"
}

main "$@"
