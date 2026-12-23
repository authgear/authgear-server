#!/bin/sh

# Check that custombuild/go.mod requires at least the versions that the root go.mod requires,
# without the deploy key that the private modules need.
# The root module never requires them, so dropping them leaves only public modules to resolve.

set -eu

# Space-separated.
private_modules="github.com/authgear/iamsmart"

tmpdir="$(mktemp -d)"
trap 'rm -rf "$tmpdir"' EXIT

cd "$(dirname "$0")/../../custombuild"

cp go.mod "$tmpdir/expected.mod"
for m in $private_modules; do
	go mod edit -droprequire="$m" "$tmpdir/expected.mod"
done

cp "$tmpdir/expected.mod" "$tmpdir/actual.mod"
cp go.sum "$tmpdir/actual.sum"
# go list -m only loads the module graph, and -mod=mod lets it raise versions in actual.mod.
go list -mod=mod -modfile="$tmpdir/actual.mod" -m all >/dev/null

if ! diff -u "$tmpdir/expected.mod" "$tmpdir/actual.mod"; then
	echo "custombuild/go.mod is outdated. Run make go-mod-tidy." >&2
	exit 1
fi
