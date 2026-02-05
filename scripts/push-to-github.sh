#!/usr/bin/env bash
# Create GitHub repo and push (requires gh CLI and auth).
# Usage: ./scripts/push-to-github.sh [owner/repo]
# Example: ./scripts/push-to-github.sh myuser/roadkit

set -e
REPO="${1:-roadkit}"
cd "$(git rev-parse --show-toplevel)"

if ! command -v gh &>/dev/null; then
  echo "Install GitHub CLI: sudo snap install gh  # or: sudo apt install gh"
  echo "Then: gh auth login"
  exit 1
fi

if ! gh auth status &>/dev/null; then
  echo "Run: gh auth login"
  exit 1
fi

if git remote get-url origin &>/dev/null; then
  echo "Remote origin already set. Pushing..."
  git push -u origin 001-github-roadmap-sync
else
  echo "Creating repo $REPO and pushing..."
  gh repo create "$REPO" --public --source=. --remote=origin --push
fi

echo "Done. Repo: $(git remote get-url origin)"
