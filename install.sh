#!/usr/bin/env bash
# Installs deps-cleaner on macOS and Linux.
#   curl -fsSL https://raw.githubusercontent.com/bhumit070/deps-cleaner/main/install.sh | bash
set -euo pipefail

repo="bhumit070/deps-cleaner"
installDir="$HOME/.deps-cleaner"
binaryPath="$installDir/deps-cleaner"

fail() {
	echo "error: $*" >&2
	exit 1
}

# --- platform -----------------------------------------------------------------
os="$(uname -s)"
arch="$(uname -m)"

case "$os" in
Darwin)
	os="darwin"
	# Under Rosetta uname reports x86_64; prefer the native arm64 build.
	if [ "$(sysctl -n hw.optional.arm64 2>/dev/null || echo 0)" = "1" ]; then
		arch="arm64"
	fi
	;;
Linux) os="linux" ;;
*) fail "unsupported OS: $os (on Windows use install.ps1)" ;;
esac

case "$arch" in
x86_64 | amd64) arch="amd64" ;;
arm64 | aarch64) arch="arm64" ;;
*) fail "unsupported architecture: $arch" ;;
esac

asset="deps-cleaner-$os-$arch"
downloadUrl="https://github.com/$repo/releases/latest/download/$asset"

# --- shell profile ------------------------------------------------------------
shellName="$(basename "${SHELL:-}")"
pathLine="export PATH=\"\$PATH:$installDir\""

case "$shellName" in
zsh) profile="${ZDOTDIR:-$HOME}/.zshrc" ;;
bash)
	# macOS terminals start login shells, which read .bash_profile, not .bashrc.
	if [ "$os" = "darwin" ]; then profile="$HOME/.bash_profile"; else profile="$HOME/.bashrc"; fi
	;;
fish)
	profile="${XDG_CONFIG_HOME:-$HOME/.config}/fish/config.fish"
	pathLine="fish_add_path -g \"$installDir\""
	;;
*) profile="$HOME/.profile" ;;
esac

# --- already installed? -------------------------------------------------------
if [ -x "$binaryPath" ] && [ -f "$profile" ] && grep -qF ".deps-cleaner" "$profile"; then
	echo "deps-cleaner is already installed at $binaryPath."
	echo "To reinstall or upgrade, remove $installDir and run this script again."
	exit 0
fi

# --- download -----------------------------------------------------------------
command -v curl >/dev/null 2>&1 || fail "curl is required"

echo "Downloading $asset..."
mkdir -p "$installDir"
tmpFile="$(mktemp "$installDir/.download.XXXXXX")"
trap 'rm -f "$tmpFile"' EXIT

curl -# -fL "$downloadUrl" -o "$tmpFile" || fail "download failed: $downloadUrl (no $asset build in the latest release?)"
chmod +x "$tmpFile"
mv -f "$tmpFile" "$binaryPath"
trap - EXIT

# --- PATH ---------------------------------------------------------------------
if ! { [ -f "$profile" ] && grep -qF ".deps-cleaner" "$profile"; }; then
	mkdir -p "$(dirname "$profile")"
	printf '\n# deps-cleaner\n%s\n' "$pathLine" >>"$profile"
	echo "Added $installDir to PATH in $profile"
fi

echo "Installation completed: $("$binaryPath" --version)"

# When piped from curl, stdin is this script, so ask on the terminal instead.
if (: </dev/tty) 2>/dev/null; then
	printf 'Reload shell now? [y/N] ' >/dev/tty
	answer=""
	read -r answer </dev/tty || true
	if [[ "$answer" =~ ^[Yy]$ ]]; then
		exec "$SHELL" -l </dev/tty
	fi
fi

echo "Open a new terminal (or run: exec \"\$SHELL\" -l) to start using deps-cleaner."
