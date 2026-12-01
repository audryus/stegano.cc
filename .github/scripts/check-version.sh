#!/bin/sh
# Checks that .lazyver.yaml holds a version that can be released:
#   - it looks like vMAJOR.MINOR.PATCH
#   - no tag with that name exists on origin
#   - it is higher than the latest v* tag on origin
#   - it is higher than the base branch's version, when BASE_REF is set (PRs)
#
# A failure almost always means the lazyver hooks were not installed when the
# commits were made: run `make version`, then commit with a conventional
# message (feat:, fix:, ...) so the hook bumps the version.
set -eu

file=.lazyver.yaml
hint="Run 'make version' (installs the lazyver git hooks) and make a conventional commit (feat:, fix:, ...) so the version is bumped."

fail() {
	echo "::error file=$file::$1"
	echo "$1" >&2
	exit 1
}

# newer A B succeeds when version A is strictly higher than version B
newer() {
	[ "$1" != "$2" ] && [ "$(printf '%s\n%s\n' "$1" "$2" | sort -V | tail -n 1)" = "$1" ]
}

version=$(sed -n 's/^version: *//p' "$file" | tr -d "\"' ")
echo "$version" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+$' || fail "$file has an invalid version: '$version'."

if git ls-remote --exit-code --tags origin "refs/tags/$version" >/dev/null 2>&1; then
	fail "Tag $version already exists. $hint"
fi

latest=$(git ls-remote --tags --refs origin 'v*' | sed 's#.*refs/tags/##' |
	grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | sort -V | tail -n 1 || true)
if [ -n "$latest" ] && ! newer "$version" "$latest"; then
	fail "$version is not higher than the latest tag $latest. $hint"
fi

if [ -n "${BASE_REF:-}" ]; then
	base=$(git show "origin/$BASE_REF:$file" 2>/dev/null | sed -n 's/^version: *//p' | tr -d "\"' " || true)
	if [ -n "$base" ] && ! newer "$version" "$base"; then
		fail "$version is not higher than $BASE_REF ($base). $hint"
	fi
fi

echo "Version $version is new (latest tag: ${latest:-none}${base:+, $BASE_REF: $base})."
if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
	echo "Merging this will release **$version** (latest tag: ${latest:-none})." >>"$GITHUB_STEP_SUMMARY"
fi
