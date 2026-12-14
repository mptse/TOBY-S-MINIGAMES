#!/bin/sh
set -eu

./seed-games --bundles-dir /app/seed/bundles --assets-dir /app/seed/assets
exec ./api "$@"
