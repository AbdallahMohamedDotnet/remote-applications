#!/usr/bin/env bash
set -euo pipefail
# Code Server is an optional project application. Remote owns its systemd service.
# Remote resolves this required input from the application manifest.
: "${CODE_SERVER_VERSION:?Code Server version is required}"
if [[ ! "$CODE_SERVER_VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
    echo "Code Server version must use major.minor.patch (for example 4.121.0)" >&2
    exit 1
fi
ARCH="$(dpkg --print-architecture)"
case "$ARCH" in amd64|arm64) ;; *) echo "Unsupported architecture: $ARCH" >&2; exit 1 ;; esac
# An older project image may still have the legacy socket enabled.
systemctl disable --now code-server.socket 2>/dev/null || true
systemctl disable --now code-server-proxy.service 2>/dev/null || true
systemctl stop code-server.service 2>/dev/null || true
rm -f /etc/systemd/system/code-server.socket /etc/systemd/system/code-server-proxy.service

if ! command -v code-server >/dev/null 2>&1 \
   || [ "$(code-server --version 2>/dev/null | head -1 | awk '{print $1}')" != "$CODE_SERVER_VERSION" ]; then
    deb="$(mktemp --suffix=.deb)"
    trap 'rm -f "$deb"' EXIT
    echo "Downloading Code Server ${CODE_SERVER_VERSION}"
    if ! curl -fSL --connect-timeout 20 --speed-limit 1024 --speed-time 30 -o "$deb" \
        "https://github.com/coder/code-server/releases/download/v${CODE_SERVER_VERSION}/code-server_${CODE_SERVER_VERSION}_${ARCH}.deb"; then
        echo "Code Server download stopped: the connection failed or stalled. Retry the installation to try again." >&2
        exit 1
    fi
    echo "Installing Code Server"
    apt-get -o DPkg::Lock::Timeout=300 install -y -qq "$deb"
fi

# The .deb bundles Node and does not use the workspace's /usr/bin/node. This
# check also runs when the requested Code Server package is already installed.
patch_node_runtime() (
    root="${1:?Code Server installation directory is required}"
    arch="${2:?Debian architecture is required}"
    node_binary="$root/lib/node"
    current="$("$node_binary" --version)"
    if [[ ! "$current" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
        echo "Cannot determine Code Server's bundled Node version" >&2
        exit 1
    fi

    current="${current#v}"
    # Supported runtime minimums. Digests are pinned from the respective
    # https://nodejs.org/dist/v<VERSION>/SHASUMS256.txt (linux .tar.gz archives).
    case "${current%%.*}:$arch" in
        22:amd64)
            target=22.23.4; node_arch=x64
            checksum=b8492284c76a54baf58d61668dd0e41ee0fc98adabf9503d30f05d08f55b4406 ;;
        22:arm64)
            target=22.23.4; node_arch=arm64
            checksum=f7a1e486dbc8b286847815b477d4fb5e9fb963ed4489c3e1588853d685f589f9 ;;
        24:amd64)
            target=24.22.1; node_arch=x64
            checksum=eb6728e77c576a35162c122c45ccadf224d89ff00abc8dae46cc2897c6002d7c ;;
        24:arm64)
            target=24.22.1; node_arch=arm64
            checksum=33c37be234ba8bee041961047b19160f4d7d0f164e8e246f78bdd10feff148b3 ;;
        *)
            echo "Unsupported Code Server Node $current on $arch; use a Code Server release based on Node 22 or 24" >&2
            exit 1 ;;
    esac

    if dpkg --compare-versions "$current" ge "$target"; then
        echo "Code Server bundled Node $current meets minimum $target"
        exit 0
    fi

    # Standalone Node binaries look up native modules by this ABI-specific
    # registration symbol. Require one unambiguous ABI before replacing Node.
    module_abi() {
        LC_ALL=C grep -aoE 'node_register_module_v[0-9]+' "$1" | sort -u
    }
    current_abi="$(module_abi "$node_binary" || true)"
    if [[ ! "$current_abi" =~ ^node_register_module_v[0-9]+$ ]]; then
        echo "Cannot determine Code Server's native-module ABI" >&2
        exit 1
    fi
    # Stage beside the destination so replacement is atomic. Failure leaves the
    # existing binary untouched, and Remote will report the installation as failed.
    stage="$(mktemp -d "$root/lib/.node-runtime.XXXXXX")"
    trap 'rm -rf "$stage"' EXIT
    archive="node-v${target}-linux-${node_arch}"
    echo "Updating Code Server bundled Node $current to $target"
    curl -fSL --retry 3 --connect-timeout 20 --speed-limit 1024 --speed-time 30 \
        -o "$stage/node.tar.gz" "https://nodejs.org/dist/v${target}/${archive}.tar.gz"
    if ! printf '%s  %s\n' "$checksum" "$stage/node.tar.gz" | sha256sum --check --status; then
        echo "Code Server Node archive checksum verification failed" >&2
        exit 1
    fi
    tar -xzf "$stage/node.tar.gz" -C "$stage" --strip-components=2 --no-same-owner "$archive/bin/node"
    if [ "$("$stage/node" --version)" != "v$target" ] \
        || [ "$(module_abi "$stage/node")" != "$current_abi" ]; then
        echo "Code Server Node replacement has the wrong version or native-module ABI" >&2
        exit 1
    fi
    chmod 0755 "$stage/node"
    mv -fT "$stage/node" "$node_binary"
    echo "Code Server bundled Node $("$node_binary" --version) installed"
)
patch_node_runtime /usr/lib/code-server "$ARCH"

install -d -m 0700 /root/.config/code-server
cat > /root/.config/code-server/config.yaml <<YAML
bind-addr: 0.0.0.0:8842
auth: none
cert: false
app-name: Futrx IDE - $(hostname)
YAML
chmod 0600 /root/.config/code-server/config.yaml

# Managed user settings for this container's code-server. Runtime keys an
# extension may add later (e.g. dbcode.connections) are workspace-specific and
# intentionally omitted here.
#
# Note: editor.experimentalGpuAcceleration stays "off" (upstream default). Its
# WebGPU renderer observes the editor canvas with
# ResizeObserver.observe(el, { box: ['device-pixel-content-box'] }), which
# WebKit does not implement -- observe() throws, VS Code rethrows it as
# "Could not observe device pixel dimensions", and the editor never mounts. On
# iOS/iPadOS every browser is WebKit, so turning this on breaks opening ANY
# file from a phone ("Unable to open '<file>'") while the explorer still
# renders. Settings here are server-side and shared by every client of this
# container, so there is no per-client opt-out -- desktop Chrome would have to
# cost mobile the editor entirely. Keep it off.
# Link the whole User directory: VS Code saves files with atomic rename, which
# would replace a settings.json symlink. All user settings now live durably.
export CODE_SERVER_WS_NAME="${CODE_SERVER_WS_NAME:-$(hostname)}"
/usr/local/bin/code-server-settings migrate

# Pinned extensions, best-effort: a flaky Open VSX must never fail the build.
for ext in \
    anan.jetbrains-darcula-theme \
    anwar.papyrus-pdf \
    chuckjonas.duckdb \
    dbcode.dbcode \
    golang.go \
    onlyutkarsh.mermaid-diagram-lens \
    pkief.material-icon-theme \
    repreng.csv \
    ; do
    code-server --install-extension "$ext" >/dev/null 2>&1 || true
done
