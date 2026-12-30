#!/bin/sh
# Fails when GitHub finds an error in CODEOWNERS at the given commit, such as an
# owner that does not exist or has no write access:
#
#   sh scripts/codeowners.sh "$(git rev-parse HEAD)"
#
# Only GitHub knows who has access, so the commit has to be pushed. It needs a
# gh that is signed in, or a token in GH_TOKEN that can read the repository.
set -eu

ref=$1
errors=$(gh api "repos/{owner}/{repo}/codeowners/errors?ref=$ref" --jq \
  '.errors[] | "\(.path):\(.line): \(.kind): \(.source | rtrimstr("\n"))"')
if [ -n "$errors" ]; then
  echo "$errors"
  exit 1
fi
echo "codeowners: GitHub finds no errors at $ref"
