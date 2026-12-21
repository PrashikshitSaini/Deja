# Deja v0.3.5 - fast again with large histories

Deja v0.3.5 fixes a history-import bug that made the store grow with every new
shell, slowing suggestions and distorting usage counts.

## Highlights

- Plain Zsh history is no longer re-imported by every new shell. Zsh trims its
  history file as it grows, and Deja keyed imports by line number, so each trim
  produced a full set of duplicate events. One affected store had grown to
  213,000 events (46 MB) from a 1,000-line history file.
- Existing stores are repaired automatically. On that store, the repair cut it
  to 3,500 events (1 MB), and cold searches fell from about 590 ms to 15 ms.
- Usage counts reflect how often commands actually ran, so most-used ordering
  works as intended. Inflated legacy counts cannot be recovered; affected
  commands restart from their current history and live-recorded runs.
- A suggestion identical to what you typed (bare `cd` while typing `cd`) now
  sorts last, because Tab has nothing to insert.
- Recording a command runs in the background, so the prompt returns
  immediately after each command.

The repair runs on the first shell start after updating. No configuration
changes are needed.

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

- `deja-v0.3.5-darwin-arm64.tar.gz` - Apple Silicon macOS
- `deja-v0.3.5-darwin-amd64.tar.gz` - Intel macOS
- `deja-v0.3.5-linux-arm64.tar.gz` - ARM64 Linux
- `deja-v0.3.5-linux-amd64.tar.gz` - AMD64 Linux
- `checksums-v0.3.5.txt` - SHA-256 checksums

See the [README](https://github.com/PrashikshitSaini/Deja#readme) for setup,
configuration, privacy details, troubleshooting, and source builds.
