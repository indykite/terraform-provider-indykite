#!/usr/bin/env bash
# Pre-commit hook: auto-bump infra image versions based on what changed on this branch.
#   - change under docker/infra/  -> bump MINOR of both ci/.version and full/.version
#   - change under tests/         -> bump PATCH of full/.version
#
# The check is scoped to "since this branch forked from its base": if docker/infra/
# or tests/ changed anywhere on the branch, the version file(s) just need to differ
# from what they were at the fork point — it doesn't matter which commit on the
# branch carried the bump. This also covers the currently staged (not yet committed)
# diff, so the hook still works the normal pre-commit way for a local `git commit`.
#
# When a required bump is missing, the hook writes the new version(s) and fails
# (the commit, or the CI check) so the bump can be staged/committed.

set -euo pipefail
# inherit_errexit needs Bash 4.4+; macOS system Bash (3.2) doesn't have it and
# this hook is 'language: system' (whatever bash is on PATH), so guard it.
shopt -s inherit_errexit 2>/dev/null || true

VERSION_FILE_FULL="docker/infra/full/.version"
VERSION_FILE_CI="docker/infra/ci/.version"

# Where this branch forked from its base. Prefers the exact base SHA a caller
# already knows (DOCKER_VERSION_BASE_SHA, e.g. set by the Renovate version-bump
# workflow from the PR's base SHA), then GITHUB_BASE_REF (set by GitHub Actions
# on pull_request runs — requires 'origin/<base>' to exist locally, see the
# GH_CHECKOUT_FETCH_MASTER repo variable), then falls back to resolving
# 'origin/master'/'master' by name for local pre-commit runs, and finally to
# HEAD (i.e. per-commit behavior) if nothing else is available.
#
# When the caller explicitly told us the base (DOCKER_VERSION_BASE_SHA or
# GITHUB_BASE_REF) but it can't be resolved, that's a fetch-depth/config bug,
# not an absent base — fail loudly instead of silently falling back to HEAD,
# which would make 'changed_since_base' compare HEAD to itself and silently
# pass regardless of what the PR actually changed.
base_ref() {
    local ref
    if [[ -n "${DOCKER_VERSION_BASE_SHA:-}" ]]; then
        if git rev-parse --verify --quiet "${DOCKER_VERSION_BASE_SHA}^{commit}" >/dev/null 2>&1; then
            git merge-base HEAD "${DOCKER_VERSION_BASE_SHA}" 2>/dev/null && return 0
        fi
        echo "❌ DOCKER_VERSION_BASE_SHA=${DOCKER_VERSION_BASE_SHA} is not present locally — fetch more history before running this check." >&2
        exit 1
    fi
    if [[ -n "${GITHUB_BASE_REF:-}" ]]; then
        if git rev-parse --verify --quiet "origin/${GITHUB_BASE_REF}" >/dev/null 2>&1; then
            git merge-base HEAD "origin/${GITHUB_BASE_REF}" 2>/dev/null && return 0
        fi
        echo "❌ origin/${GITHUB_BASE_REF} is not fetched locally — set the GH_CHECKOUT_FETCH_MASTER repo variable (or fetch-depth: 0) for this workflow." >&2
        exit 1
    fi
    for ref in origin/master master; do
        if git rev-parse --verify --quiet "${ref}" >/dev/null 2>&1; then
            git merge-base HEAD "${ref}" 2>/dev/null && return 0
        fi
    done
    git rev-parse HEAD 2>/dev/null
}

BASE="$(base_ref)"

# changed_since_base <pathspec>... — non-empty if <pathspec> differs between
# BASE and the index (the tree that's about to be committed: in CI the index
# equals HEAD since nothing is ever staged there; locally it reflects whatever
# is currently staged). Diffing BASE against the index directly, rather than
# unioning a BASE..HEAD diff with a separate staged diff, avoids counting
# changes that cancel out across commits on the branch (e.g. a Dockerfile edit
# later reverted back to the base copy).
changed_since_base() {
    git diff --name-only --cached "${BASE}" -- "$@" 2>/dev/null | sed '/^$/d'
}

if [[ ! -f "${VERSION_FILE_FULL}" ]]; then
    echo "❌ ${VERSION_FILE_FULL} not found — cannot bump version."
    exit 1
fi
if [[ ! -f "${VERSION_FILE_CI}" ]]; then
    echo "❌ ${VERSION_FILE_CI} not found — cannot bump version."
    exit 1
fi

# Exclude the .version files from the infra check, otherwise bumping a version
# file would itself look like a docker/infra change on the next commit.
CHANGED_TESTS=$(changed_since_base 'tests/')
CHANGED_INFRA=$(changed_since_base 'docker/infra/' \
    ':(exclude)docker/infra/full/.version' \
    ':(exclude)docker/infra/ci/.version')

if [[ -z "${CHANGED_TESTS}" && -z "${CHANGED_INFRA}" ]]; then
    exit 0
fi

# version_tuple <vX.Y.Z> — echoes "X Y Z", or "0 0 0" if unparsable.
version_tuple() {
    if [[ "$1" =~ ^v([0-9]+)\.([0-9]+)\.([0-9]+)$ ]]; then
        echo "${BASH_REMATCH[1]} ${BASH_REMATCH[2]} ${BASH_REMATCH[3]}"
    else
        echo "0 0 0"
    fi
}

# version_at_base <file> — the file's content at BASE, or "" if it didn't exist there.
version_at_base() {
    if git cat-file -e "${BASE}:$1" 2>/dev/null; then
        git show "${BASE}:$1" | tr -d '[:space:]'
    else
        echo ""
    fi
}

# version_gt <base_version> <now_version> — true if <now_version> is a
# well-formed vMAJOR.MINOR.PATCH that is numerically, strictly higher than
# <base_version>. A malformed <now_version>, an unchanged version, or a
# downgrade (e.g. v0.5.8 -> v0.5.7) all return false.
version_gt() {
    [[ "$2" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || return 1
    local bmaj bmin bpat nmaj nmin npat
    # shellcheck disable=SC2310,SC2312
    read -r bmaj bmin bpat <<<"$(version_tuple "$1" || true)"
    # shellcheck disable=SC2310,SC2312
    read -r nmaj nmin npat <<<"$(version_tuple "$2" || true)"
    if ((nmaj != bmaj)); then
        ((nmaj > bmaj))
        return
    fi
    if ((nmin != bmin)); then
        ((nmin > bmin))
        return
    fi
    ((npat > bpat))
}

# minor_bumped <base_version> <now_version> — true if now_version is
# well-formed and its major or minor component strictly grew (a patch-only
# change does not satisfy an infra-triggered minor-bump requirement).
minor_bumped() {
    [[ "$2" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || return 1
    local bmaj bmin nmaj nmin
    # shellcheck disable=SC2310,SC2312
    read -r bmaj bmin _ <<<"$(version_tuple "$1" || true)"
    # shellcheck disable=SC2310,SC2312
    read -r nmaj nmin _ <<<"$(version_tuple "$2" || true)"
    ((nmaj > bmaj)) || { ((nmaj == bmaj)) && ((nmin > bmin)); }
}

# patch_bumped <base_version> <now_version> — true if now_version is a valid,
# strictly higher version than base_version (a minor/major bump also
# satisfies a patch requirement).
patch_bumped() {
    version_gt "$1" "$2"
}

# bump_version <file> <base_version> <minor|patch> — rewrites <file>,
# incrementing from whichever of its current value or <base_version> is
# higher. Bumping from the current value alone can take multiple pushes (or
# never succeed, if its major version is lower) to catch up when this
# branch's file lags behind base, e.g. after a rebase.
bump_version() {
    local file="$1" base_version="$2" part="$3" current major minor patch
    current=$(tr -d '[:space:]' <"${file}")
    if [[ ! "${current}" =~ ^v([0-9]+)\.([0-9]+)\.([0-9]+)$ ]]; then
        echo "❌ Unexpected version format in ${file}: '${current}' (expected vMAJOR.MINOR.PATCH)"
        exit 1
    fi
    # shellcheck disable=SC2310
    if version_gt "${current}" "${base_version}" 2>/dev/null; then
        current="${base_version}"
    fi
    [[ "${current}" =~ ^v([0-9]+)\.([0-9]+)\.([0-9]+)$ ]]
    major="${BASH_REMATCH[1]}"
    minor="${BASH_REMATCH[2]}"
    patch="${BASH_REMATCH[3]}"
    if [[ "${part}" == "minor" ]]; then
        minor=$((minor + 1))
        patch=0
    else
        patch=$((patch + 1))
    fi
    printf 'v%s.%s.%s\n' "${major}" "${minor}" "${patch}" >"${file}"
}

full_base_version="$(version_at_base "${VERSION_FILE_FULL}")"
full_now_version="$(tr -d '[:space:]' <"${VERSION_FILE_FULL}")"
ci_base_version="$(version_at_base "${VERSION_FILE_CI}")"
ci_now_version="$(tr -d '[:space:]' <"${VERSION_FILE_CI}")"

bumped=0

if [[ -n "${CHANGED_INFRA}" ]]; then
    # infra change -> minor bump on BOTH files (takes precedence over a tests/ bump)
    # shellcheck disable=SC2310
    if ! minor_bumped "${full_base_version}" "${full_now_version}"; then
        bump_version "${VERSION_FILE_FULL}" "${full_base_version}" minor
        bumped=1
    fi
    # shellcheck disable=SC2310
    if ! minor_bumped "${ci_base_version}" "${ci_now_version}"; then
        bump_version "${VERSION_FILE_CI}" "${ci_base_version}" minor
        bumped=1
    fi
elif [[ -n "${CHANGED_TESTS}" ]]; then
    # tests change -> patch bump on full only
    # shellcheck disable=SC2310
    if ! patch_bumped "${full_base_version}" "${full_now_version}"; then
        bump_version "${VERSION_FILE_FULL}" "${full_base_version}" patch
        bumped=1
    fi
fi

if [[ "${bumped}" -eq 1 ]]; then
    cat <<EOF
❌ Changes detected under tests/ and/or docker/infra/ on this branch, and the
   version file(s) have not been bumped to cover them.
   The version file(s) below have been bumped by this hook:
     - ${VERSION_FILE_FULL}
     - ${VERSION_FILE_CI}
   Stage the change(s) and commit again, e.g.:
     git add ${VERSION_FILE_FULL} ${VERSION_FILE_CI}
EOF
    exit 1
fi

echo "✅ Version file(s) already cover every change on this branch."
exit 0
