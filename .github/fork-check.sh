#!/usr/bin/env bash
# What this fork keeps on top of yetone/magpie, checked after a merge of
# upstream: the sync workflow runs it before it pushes, the release before
# it builds, and so can you after resolving a merge by hand.
#
#   - the macOS ids are the fork's own, never upstream's (new upstream code
#     and tests bring them back)
#   - no vendor analytics keys, upload paths or automatic reporting code
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

# git grep, but an error fails rather than reading as no match
found() {
	local rc=0
	git grep -n "$@" || rc=$?
	[ "$rc" -le 1 ] || exit "$rc"
	[ "$rc" = 0 ]
}

fail=0
if found 'com\.yetone\.magpie' -- '*.go' 'build/' 'internal/' ':!internal/update/relaunch_fallback_test.go'; then
	echo "fork-check: upstream's bundle ids are back, use com.zhsama.magpie" >&2
	fail=1
fi
if found -E 'phc_[[:alnum:]]{20,}|[.]i[.]posthog[.]com|/api/(plugins|groups|library)/(report|like)|stats[.]InstallID|magpie[.]web|partner-counts[.]json' -- '*.go' 'internal/gui/assets/' 'site/*.js' 'site/public/*.js' ':!*_test.go' ':!site/public/docs/**' ':!site/public/search/**'; then
	echo "fork-check: vendor usage reporting is back" >&2
	fail=1
fi
[ "$fail" = 0 ]

CGO_ENABLED=0 go build -tags nogui ./...
go vet -tags nogui ./internal/groupshare/ ./internal/libshare/ ./internal/daemon/ ./internal/autostart/
go test -tags nogui -count=1 ./internal/groupshare/ ./internal/libshare/ ./internal/daemon/
go test -tags nogui -count=1 -run TestDiscoveryDoesNotReportThisInstallation ./internal/gui/
echo "fork-check: ok"
