#!/bin/bash
# Shots of frames before and after, compared by pixels (docs/development.md, Р-52, Carrel's task 149).
#
#   bash internal/browser/pixpair.sh <frame>...
#
# Each frame is shot at 1351, 820 and 460 px from HEAD and from the working
# tree, one frame per run of the browser; pixdiff.py then names the shots
# that differ and leaves with 1 when any does. Nothing printed between
# «shots» and «pixdiff done» means the frames look the same. Run from the
# module root, with no other browser test beside it. The shots of HEAD are
# kept in $TEMP/pix_b and reused until it is removed: remove it after a
# commit. A shot that does not come out stops the run (the review of
# 20.12.2026: the retries used to swallow the exit code).
set -u
BD="$TEMP/pix_b"; AD="$TEMP/pix_a"; mkdir -p "$BD" "$AD"; rm -f "$AD"/*
B="$(cygpath -w "$BD")"; A="$(cygpath -w "$AD")"

shoot() { # dir, label, rev
  local dir="$1" label="$2" rev="$3" try ok=""
  for try in 1 2 3; do
    if [ "$rev" = "HEAD" ]; then
      TC_FRAME_SHOTS="$label" TC_FRAME_SHOTS_REV=HEAD TC_FRAME_SHOTS_DIR="$dir" \
        timeout 200 go test ./internal/browser -run '^TestMockupFrameShots$' -timeout 190s && ok=1 && break
    else
      TC_FRAME_SHOTS="$label" TC_FRAME_SHOTS_DIR="$dir" \
        timeout 200 go test ./internal/browser -run '^TestMockupFrameShots$' -timeout 190s && ok=1 && break
    fi
  done
  if [ -z "$ok" ]; then
    echo "NO SHOT $label" >&2
    exit 1
  fi
}

for f in "$@"; do for w in 1351 820 460; do
  sh="$f@$w"
  if [ ! -f "$BD/$sh.png" ]; then shoot "$B" "$sh" HEAD; fi
  shoot "$A" "$sh" work
done; done
echo "shots: $(ls "$AD" | wc -l)"
python internal/browser/pixdiff.py "$B" "$A"
rc=$?
echo "pixdiff done"
exit $rc
