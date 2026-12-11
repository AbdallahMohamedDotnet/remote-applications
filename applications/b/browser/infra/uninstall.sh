#!/usr/bin/env bash
set -euo pipefail
# Stops Chromium and removes Chrome, the programs Remote built for Browser and
# their build marker. The profile in /workspace/.browser (saved logins) is
# left in place on purpose.
/usr/local/bin/remote-browser chrome stop 2>/dev/null || true
rm -f /usr/local/bin/remote-browser /usr/local/bin/browser /usr/local/lib/remote/browser.build
rm -rf /opt/remote-browser
