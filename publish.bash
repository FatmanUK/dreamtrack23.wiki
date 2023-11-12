#!/bin/bash
set -euo pipefail

# make_sidebar
tup
./build-release/make_sidebar . >./_Sidebar.md

# auto-push
git switch master
git add .
git commit -m "Auto-commit"
git push

