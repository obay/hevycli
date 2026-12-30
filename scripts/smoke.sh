#!/bin/sh
# Checks the packages that "make package" left in dist/: every archive matches
# its checksum and has a dependency inventory, and the one for this machine
# holds a hevycli that starts and was built with the Go in .go-version.
# It uses an empty home directory and no API key, so it reaches no account.
set -eu

cd "$(dirname "$0")/../dist"

if command -v sha256sum >/dev/null; then
  sha256sum -c checksums.txt
else
  shasum -a 256 -c checksums.txt
fi

want_go=$(cat ../.go-version)
for archive in hevycli_*.tar.gz hevycli_*.zip; do
  sbom=$archive.sbom.json
  if ! grep -q "  $sbom\$" checksums.txt; then
    echo "smoke: checksums.txt does not have $sbom" >&2
    exit 1
  fi
  # The program's own module, a dependency, and the Go standard library.
  for want in github.com/obay/hevycli github.com/spf13/cobra "go$want_go"; do
    if ! grep -qF "$want" "$sbom"; then
      echo "smoke: $sbom does not name $want" >&2
      exit 1
    fi
  done
done

os=$(go env GOHOSTOS)
arch=$(go env GOHOSTARCH)
archive=$(ls hevycli_*_"${os}_${arch}".tar.gz)
version=${archive#hevycli_}
version=${version%_"${os}_${arch}".tar.gz}

dir=$(mktemp -d "${TMPDIR:-/tmp}/hevycli-smoke.XXXXXX")
trap 'rm -rf "$dir"' EXIT
tar -xzf "$archive" -C "$dir"

got=$("$dir/hevycli" version)
if [ "$got" != "hevycli $version" ]; then
  echo "smoke: version printed \"$got\", want \"hevycli $version\"" >&2
  exit 1
fi

got_go=$(go version "$dir/hevycli")
if [ "$got_go" != "$dir/hevycli: go$want_go" ]; then
  echo "smoke: built with \"${got_go##*: }\", want \"go$want_go\"" >&2
  exit 1
fi

# Without a key a read must stop with exit code 3, before it calls the API.
code=0
env -u HEVYCLI_API_KEY HOME="$dir" "$dir/hevycli" workout count >/dev/null 2>&1 || code=$?
if [ "$code" -ne 3 ]; then
  echo "smoke: workout count without an API key ended with exit code $code, want 3" >&2
  exit 1
fi

echo "smoke: $archive is in order"
