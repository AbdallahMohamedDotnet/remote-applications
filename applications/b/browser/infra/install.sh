#!/usr/bin/env bash
set -euo pipefail

# Browser provisioning. Runs as root inside the project container after Remote
# has built /usr/local/bin/remote-browser and /usr/local/bin/browser from
# backend/container/, and before it starts the remote-browser service.
#
# Here is only what the manifest cannot express: Chromium's system libraries,
# the pinned Chrome for Testing build, the unprivileged `browser` user
# Chromium runs as with its sandbox on, and the profile it keeps.

STATE_DIR=/workspace/.browser
BROWSER_USER=browser
PACKAGES=(
  libgtk-3-0t64 libgbm1 libasound2t64 libnss3 libxshmfence1
  iproute2 fonts-liberation fonts-noto-core fonts-noto-color-emoji
)

install_packages() {
  # Reinstalls and upgrades skip apt when everything is already in place.
  local missing
  missing="$(dpkg-query -W -f='${db:Status-Status} ${Package}\n' "${PACKAGES[@]}" 2>&1 | grep -v '^installed ' || true)"
  if [ -n "$missing" ]; then
    export DEBIAN_FRONTEND=noninteractive
    # Wait for the apt/dpkg lock instead of failing when apt-daily is mid-run.
    local apt="apt-get -o DPkg::Lock::Timeout=300"
    $apt update -qq
    $apt install -y -qq "${PACKAGES[@]}"
  fi

  # Ubuntu 24.04 ships AppArmor profiles for browser binaries whose network
  # rules fail to match inside a nested LXD AppArmor namespace, denying every
  # socket a confined browser creates. Allow network through the profile's
  # local include, which survives chrome package upgrades.
  mkdir -p /etc/apparmor.d/local
  echo "  network," > /etc/apparmor.d/local/chrome
  if [ -f /etc/apparmor.d/chrome ] && command -v apparmor_parser >/dev/null 2>&1; then
    apparmor_parser -r /etc/apparmor.d/chrome 2>/dev/null || true
  fi
}

ensure_user() {
  if ! id "$BROWSER_USER" >/dev/null 2>&1; then
    useradd --system --create-home --home-dir /var/lib/browser \
      --shell /usr/sbin/nologin "$BROWSER_USER"
  fi
}

# Reuse logins from a profile left by the retired built-in Agent Browser. Only
# copied once, and only if the new profile does not exist yet.
migrate_profile() {
  local old=/workspace/.browser-gui/profile
  install -d -o "$BROWSER_USER" -g "$BROWSER_USER" -m 0700 "$STATE_DIR"
  if [ ! -e "$STATE_DIR/profile" ] && [ -d "$old" ]; then
    cp -a "$old" "$STATE_DIR/profile"
    rm -f -- "$STATE_DIR/profile"/Singleton{Lock,Cookie,Socket}
  fi
  install -d -m 0700 "$STATE_DIR/profile"
  chown -R "$BROWSER_USER:$BROWSER_USER" "$STATE_DIR"
}

install_packages
# Downloads the build pinned in backend/container/internal/chrome/chrome.json,
# from Google or the marketplace mirror, and checks its SHA-256.
/usr/local/bin/remote-browser chrome install
ensure_user
migrate_profile
