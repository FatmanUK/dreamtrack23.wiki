#!/bin/bash
set -euo pipefail

# make_sidebar
tup make_sidebar

# auto-push
git add .
git commit -m "Auto-commit"
git push

