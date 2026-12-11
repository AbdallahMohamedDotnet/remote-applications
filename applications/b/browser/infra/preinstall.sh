#!/usr/bin/env bash
# Retires what Browser versions before 0.7 left in the project container: the
# Node service, launcher and command that ran from /opt/remote-browser. Remote
# runs this before it builds the Go programs, on every install, so each step
# tolerates its target being absent.
set -euo pipefail

rm -f /opt/remote-browser/{server,http_api,websocket,screenshot,profile-preferences,cli,open-url}.mjs \
  /opt/remote-browser/browser-up.sh

# `browser` was a link to cli.mjs. The build installs a program in its place;
# that program is never a link, so it is left alone.
if [ -L /usr/local/bin/browser ]; then
  rm -f /usr/local/bin/browser
fi
