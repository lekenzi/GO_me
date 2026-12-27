#!/usr/bin/env bash
# Publishes this folder as a PUBLIC GitHub repo with a GitHub Pages site.
# Safe to run again: later runs commit and push whatever changed.
set -euo pipefail
cd "$(dirname "$0")"

command -v gh >/dev/null || { echo "Install the GitHub CLI first: brew install gh"; exit 1; }
gh auth status >/dev/null 2>&1 || { echo "Sign in first: gh auth login"; exit 1; }
gh auth setup-git

owner=$(gh api user -q .login)
repo="$owner/GO_me"

[ -d .git ] || git init -q -b main
git add -A
git diff --cached --quiet || git commit -q -m "Go guide for Python and C++ programmers"

if git remote get-url origin >/dev/null 2>&1; then
  git push -u origin main
else
  gh repo create "$repo" --public --source . --remote origin --push \
    --description "The core of Go for people who already know Python and C++"
fi

# Serve the site from /docs on main. Skipped if Pages is already on.
gh api "repos/$repo/pages" >/dev/null 2>&1 ||
  gh api -X POST "repos/$repo/pages" -f "source[branch]=main" -f "source[path]=/docs" >/dev/null

echo "Done. The first build takes a minute or two:"
gh api "repos/$repo/pages" -q .html_url
