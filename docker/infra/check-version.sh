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
shopt -s inherit_errexit

VERSION_FILE_FULL="docker/infra/full/.version"
VERSION_FILE_CI="docker/infra/ci/.version"

# Where this branch forked from its base. Prefers the exact base SHA a caller
# already knows (DOCKER_VERSION_BASE_SHA, e.g. set by the Renovate version-bump
# workflow from the PR's base SHA), then GITHUB_BASE_REF (set by GitHub Actions
# on pull_request runs — requires 'origin/<base>' to exist locally, see the
# GH_CHECKOUT_FETCH_MASTER repo variable), then falls back to resolving
# 'origin/master'/'master' by name for local pre-commit runs, and finally to
# HEAD (i.e. per-commit behavior) if nothing else is available.
base_ref() {
    local ref
    if [[ -n "${DOCKER_VERSION_BASE_SHA:-}" ]] && git rev-parse --verify --quiet "${DOCKER_VERSION_BASE_SHA}^{commit}" >/dev/null 2>&1; then
        git merge-base HEAD "${DOCKER_VERSION_BASE_SHA}" 2>/dev/null && return 0
    fi
    if [[ -n "${GITHUB_BASE_REF:-}" ]] && git rev-parse --verify --quiet "origin/${GITHUB_BASE_REF}" >/dev/null 2>&1; then
        git merge-base HEAD "origin/${GITHUB_BASE_REF}" 2>/dev/null && return 0
    fi
    for ref in origin/master master; do
        if git rev-parse --verify --quiet "${ref}" >/dev/null 2>&1; then
            git merge-base HEAD "${ref}" 2>/dev/null && return 0
        fi
    done
    git rev-parse HEAD 2>/dev/null
}

BASE="$(base_ref)"

# changed_since_base <pathspec>... — non-empty if <pathspec> differs anywhere
# between BASE and what's about to be committed now (already-committed branch
# changes plus whatever is currently staged).
changed_since_base() {
    {
        git diff --name-only "${BASE}" HEAD -- "$@" 2>/dev/null || true
        git diff --name-only --cached -- "$@" || true
    } | sed '/^$/d'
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

# minor_bumped <base_version> <now_version> — true if major or minor grew.
minor_bumped() {
    local bmaj bmin nmaj nmin
    # shellcheck disable=SC2310
    read -r bmaj bmin _ <<<"$(version_tuple "$1" || true)"
    # shellcheck disable=SC2310
    read -r nmaj nmin _ <<<"$(version_tuple "$2" || true)"
    [[ "${nmaj}" -gt "${bmaj}" ]] || { [[ "${nmaj}" -eq "${bmaj}" ]] && [[ "${nmin}" -gt "${bmin}" ]]; }
}

# patch_bumped <base_version> <now_version> — true if the version changed at all
# (a minor/major bump also satisfies a patch requirement).
patch_bumped() {
    [[ "$1" != "$2" ]]
}

# bump_version <file> <minor|patch> — rewrites <file> with the bumped version.
bump_version() {
    local file="$1" part="$2" current major minor patch
    current=$(tr -d '[:space:]' <"${file}")
    if [[ ! "${current}" =~ ^v([0-9]+)\.([0-9]+)\.([0-9]+)$ ]]; then
        echo "❌ Unexpected version format in ${file}: '${current}' (expected vMAJOR.MINOR.PATCH)"
        exit 1
    fi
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
        bump_version "${VERSION_FILE_FULL}" minor
        bumped=1
    fi
    # shellcheck disable=SC2310
    if ! minor_bumped "${ci_base_version}" "${ci_now_version}"; then
        bump_version "${VERSION_FILE_CI}" minor
        bumped=1
    fi
elif [[ -n "${CHANGED_TESTS}" ]]; then
    # tests change -> patch bump on full only
    # shellcheck disable=SC2310
    if ! patch_bumped "${full_base_version}" "${full_now_version}"; then
        bump_version "${VERSION_FILE_FULL}" patch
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
