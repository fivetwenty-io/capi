#!/bin/sh
# Run an installed Go tool, say which version ran, and report a newer release.
# Nothing is upgraded here, and the exit status is always the tool's own.
#
# Usage: scripts/run-tool.sh <package> [tool arguments...]

package=$1
shift

tool=${package##*/}
binary=$(command -v "$tool") || {
	echo "$tool is not on PATH" >&2
	exit 127
}

# Go records the module and version in the binary. Builds from a source
# checkout record "(devel)", so ask those for their version instead.
build=$(go version -m "$binary" 2>/dev/null | awk '$1 == "mod" { print $2, $3; exit }')
module=${build%% *}
version=${build##* }
case $version in
v[0-9]*) ;;
*)
	version=$("$binary" --version 2>/dev/null </dev/null | grep -Eo '[0-9]+\.[0-9]+\.[0-9]+' | head -n 1)
	version=${version:+v$version}
	;;
esac

echo "Using $tool ${version:-(unknown version)} from $binary"

"$binary" "$@"
status=$?

latest=
if [ -n "$module" ]; then
	latest=$(cd / && go list -m -f '{{.Version}}' "$module@latest" 2>/dev/null)
fi

if [ -z "$latest" ]; then
	echo "Could not check for a newer $tool."
elif [ "$version" != "$latest" ] &&
	[ "$(printf '%s\n%s\n' "$version" "$latest" | sort -V | tail -n 1)" = "$latest" ]; then
	printf '\033[1;33m%s\033[0m\n' "$tool $latest is available; this run used ${version:-an unknown version}."
	case $binary in
	"$(go env GOPATH)"/bin/* | "$(go env GOBIN)"/*)
		echo "To upgrade, run this and then repeat the check:"
		echo "  go install $package@latest"
		;;
	*)
		echo "To upgrade, use the installer that provided $binary, then repeat the check."
		;;
	esac
fi

exit "$status"
