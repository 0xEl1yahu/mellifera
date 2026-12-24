#!/bin/bash -p
# Decides whether a proof is accepted. Run as: /bin/bash -p gate.sh POLICY POLICY_SHA256 LAWS SUBMISSION SOURCE
# LAWS holds the approved SPEC.bend and LAWS.bend; SUBMISSION holds the agent's CODE.bend and PROOF.bend.
# Exit 0 proved, 1 refused, 3 no verdict, 4 something trusted doesn't match, 124 out of time, 137 out of memory.
case $- in *p*) ;; *) echo "run with /bin/bash -p" >&2; exit 4 ;; esac
set -u
for v in $(compgen -e); do unset "$v" 2>/dev/null; done
PATH=/usr/bin:/bin; IFS=$' \t\n'; umask 077
clean() { /usr/bin/env -i PATH=/usr/bin:/bin HOME="$tmp/home" "$@"; }
sha() { clean /usr/bin/shasum -a 256 < "$1" | /usr/bin/cut -c1-64; }
field() { /usr/bin/awk -v k="$1" '$1==k{print $2}' "$tmp/policy"; }
finish() { # code, reason
  /usr/bin/printf '{"exit":%s,"why":"%s","policy":"%s","image":"%s","laws":"%s","code":"%s","proof":"%s","source":"%s","revision":"%s"}\n' \
    "$1" "$2" "$want" "${image:-}" "${laws:-}" "${code:-}" "${proof:-}" "${source:-}" "${revision:-}"
  exit "$1"
}
want=${2:-}
[ $# = 5 ] || { echo "usage: gate.sh POLICY POLICY_SHA256 LAWS SUBMISSION SOURCE" >&2; exit 4; }
tmp=$(/usr/bin/mktemp -d /private/tmp/gate.XXXXXX) || exit 4
name=gate-${tmp##*.}; docker=
trap '[ -n "$docker" ] && dk rm -f "$name" >/dev/null 2>&1; /bin/rm -rf "$tmp"' EXIT
/bin/mkdir "$tmp/home" "$tmp/in"

# Copy first and check the copy, so nothing can change between the check and the use.
take() { [ -f "$1" ] && [ ! -L "$1" ] && [ "$(/usr/bin/stat -f %z "$1")" -le 1000000 ] && /bin/cp "$1" "$2"; }
take "$1" "$tmp/policy" && [ "$(sha "$tmp/policy")" = "$want" ] || finish 4 "policy doesn't match"
image=$(field image) sums=$(field sums) docker=$(field docker) seconds=$(field seconds) revision=$(field revision)
[ "$(sha "$docker")" = "$(field docker_sha256)" ] || { docker=; finish 4 "docker program doesn't match"; }
dk() { clean "$docker" --config "$tmp/home" --host "$(field docker_host)" "$@"; }

for f in SPEC LAWS; do
  take "$3/$f.bend" "$tmp/in/$f.bend" && [ "$(sha "$tmp/in/$f.bend")" = "$(field $f.bend)" ] || finish 4 "$f.bend isn't the approved one"
done
laws=$(sha "$tmp/in/LAWS.bend")

# The exact source tree: names and contents of every file, and no links.
[ -z "$(/usr/bin/find "$5" -type l)" ] || finish 4 "source has a link"
source=$(cd "$5" && /usr/bin/find . -type f -print0 | LC_ALL=C /usr/bin/sort -z | /usr/bin/xargs -0 /usr/bin/env -i /usr/bin/shasum -a 256 | clean /usr/bin/shasum -a 256 | /usr/bin/cut -c1-64)
[ "$source" = "$(field source)" ] || finish 4 "source isn't the pinned revision"

[ "$(cd "$4" && echo $(/bin/ls -A))" = "CODE.bend PROOF.bend" ] || finish 1 "submission must be CODE.bend and PROOF.bend only"
for f in CODE PROOF; do take "$4/$f.bend" "$tmp/in/$f.bend" || finish 1 "$f.bend isn't a plain file under 1 MB"; done
code=$(sha "$tmp/in/CODE.bend") proof=$(sha "$tmp/in/PROOF.bend")
# Only these imports, whole lines only. Any other use of the word is refused, even in a comment.
allowed() { # file, modules
  [ -z "$(LC_ALL=C /usr/bin/grep -aiE 'import' "$tmp/in/$1.bend" | LC_ALL=C /usr/bin/grep -avxE "import (Base|\./($2)\.bend as [A-Z][A-Za-z]*)")" ]
}
allowed CODE SPEC && allowed PROOF 'SPEC|CODE|LAWS' || finish 1 "import not allowed"
! /usr/bin/grep -qaiE '@ *unsafe' "$tmp/in/CODE.bend" "$tmp/in/PROOF.bend" || finish 1 "@unsafe"
/usr/bin/printf 'import Base\nimport ./LAWS.bend as L\nimport ./PROOF.bend as P\n' > "$tmp/in/ENTRY.bend"
/bin/chmod -R a+rX "$tmp/in"; /bin/chmod a+x "$tmp"

[ "$(dk image inspect --format '{{.Id}}' "$image" 2>/dev/null)" = "$image" ] || finish 4 "image doesn't match"
dk run --name "$name" --pull never --platform linux/arm64 --network none --read-only --cap-drop ALL \
  --security-opt no-new-privileges --user 65534:65534 --cpus 4 --memory 4g --memory-swap 4g --pids-limit 256 \
  --tmpfs /tmp:rw,nosuid,nodev,size=1g -v "$tmp/in:/in:ro" --entrypoint /trust/inside.sh "$image" "$sums" "$seconds" >&2
rc=$?
[ "$(dk inspect --format '{{.State.OOMKilled}}' "$name")" = true ] && rc=137
case $rc in
  0) finish 0 "proved" ;;
  1) finish 1 "refused by Bend" ;;
  3) finish 3 "no verdict: unsupported or crashed" ;;
  124) finish 124 "out of time" ;;
  137) finish 137 "out of memory" ;;
  *) finish 4 "the check could not run ($rc)" ;;
esac
