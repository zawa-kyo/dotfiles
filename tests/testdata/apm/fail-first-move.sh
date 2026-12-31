#!/bin/sh

if [ "$1" = "$FAIL_SOURCE" ] && [ "$2" = "$FAIL_DEST" ] && [ ! -e "$FAIL_ONCE" ]; then
  : >"$FAIL_ONCE"
  exit 1
fi
exec "$REAL_MV" "$@"
