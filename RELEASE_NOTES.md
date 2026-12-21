# Deja v0.3.6 - better matches first

Deja v0.3.6 ranks suggestions by how well they match what you typed before
how often they ran.

## Highlights

- Typed words that start a word or a folder name now rank first. Typing
  `cd Op` lists `.../Ops` ahead of a more-used path that only contains "op"
  inside `openrouter`.
- Usage count still orders suggestions that match equally well.
- Typing only the command name, such as `cd`, still lists variants by usage.

There are no configuration changes and no history-storage migrations.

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

- `deja-v0.3.6-darwin-arm64.tar.gz` - Apple Silicon macOS
- `deja-v0.3.6-darwin-amd64.tar.gz` - Intel macOS
- `deja-v0.3.6-linux-arm64.tar.gz` - ARM64 Linux
- `deja-v0.3.6-linux-amd64.tar.gz` - AMD64 Linux
- `checksums-v0.3.6.txt` - SHA-256 checksums

See the [README](https://github.com/PrashikshitSaini/Deja#readme) for setup,
configuration, privacy details, troubleshooting, and source builds.
