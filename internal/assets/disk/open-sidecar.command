#!/bin/sh
# Desktop builds open their own window; CLI builds open the browser.
cd "$(dirname "$0")" || exit 1
exec ./sidecar
