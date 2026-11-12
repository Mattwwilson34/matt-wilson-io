#!/bin/sh
# Renders resume/resume.html to static/resume.pdf with headless Chrome.
set -eu
cd "$(dirname "$0")/.."
CHROME="${CHROME:-/Applications/Google Chrome.app/Contents/MacOS/Google Chrome}"
"$CHROME" --headless=new --no-pdf-header-footer \
  --print-to-pdf=static/resume.pdf "file://$PWD/resume/resume.html"
