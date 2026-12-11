# Deja v0.3.4 - suggestions ordered by usage

Deja v0.3.4 makes the palette show what you actually run, most-used first.

## Highlights

- Variants are ordered by recorded usage count, highest count first.
- Ties break on text match, command family, current directory, success rate,
  and recency, as before.
- The frequency term no longer saturates: previously every command with about
  19 or more runs earned an identical bonus, so a 1000-run command and a
  20-run command scored the same.
- The installer replaces the binary by rename, so macOS no longer caches the
  previous code signature and kills the updated binary on launch.

There are no configuration changes and no history-storage migrations. Existing
`deja.json` files keep working untouched.

## Updating

Run the installer below, then open a new terminal tab to load the updated shell
integration. Existing history and configuration are preserved.

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/PrashikshitSaini/Deja/main/scripts/get.sh | sh
```

The installer detects macOS or Linux and ARM64 or AMD64, verifies the archive
checksum, installs Deja under the user's XDG data path, and prints the Zsh
configuration to add. It does not edit `.zshrc` itself.

## Assets

- `deja-v0.3.4-darwin-arm64.tar.gz` - Apple Silicon macOS
- `deja-v0.3.4-darwin-amd64.tar.gz` - Intel macOS
- `deja-v0.3.4-linux-arm64.tar.gz` - ARM64 Linux
- `deja-v0.3.4-linux-amd64.tar.gz` - AMD64 Linux
- `checksums-v0.3.4.txt` - SHA-256 checksums

See the [README](https://github.com/PrashikshitSaini/Deja#readme) for setup,
configuration, privacy details, troubleshooting, and source builds.
