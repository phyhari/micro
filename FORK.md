# Personal micro fork (phyhari)

- `master` tracks `upstream/master` (micro-editor/micro).
- `improved` is the working branch: upstream `master` plus a small patch set.

Current patch set:

- #4346 — paste terminal paste events (bracketed paste) at every cursor.
- #4336 — keep save confirmation choices visible in narrow terminals / long paths.

## Build & install

```sh
tools/fork-install.sh
```

Installs to `~/.local/bin/micro`, which precedes Homebrew in `PATH`.
The brew-installed `micro` remains available at `/home/linuxbrew/.linuxbrew/bin/micro` as a fallback.

## Sync with upstream

```sh
git fetch upstream
git rebase upstream/master improved
tools/fork-install.sh
```
