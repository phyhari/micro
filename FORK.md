# Personal micro fork (phyhari)

## Layout

Both branches currently contain the same code: upstream `master` + #4336 (save prompt),
#4346 (multi-cursor paste, adapted to tcell v3) and PR #4174 (tcell v3, Go 1.26).

| Branch | Worktree | Command | Role |
|---|---|---|---|
| `improved` | `/var/home/zs/Projects/Micro` | `micro` | Daily-use branch |
| `micro-dev` | `/var/home/zs/Projects/micro-dev` | `micro-dev` | Experimental development branch (fast-forward `improved` to it once verified) |

Both binaries share `~/.config/micro`; settings, colorscheme, bindings and plugins apply to both.

## Build & install

```sh
# from the stable worktree (/var/home/zs/Projects/Micro)
tools/fork-install.sh      # -> ~/.local/bin/micro

# from the dev worktree (/var/home/zs/Projects/micro-dev)
tools/dev-install.sh       # -> ~/.local/bin/micro-dev
```

Homebrew's `micro` remains installed as a fallback at `/home/linuxbrew/.linuxbrew/bin/micro`.

## Sync with upstream

```sh
git fetch upstream
# merge or rebase upstream/master in micro-dev, test, then fast-forward improved to micro-dev
# rebuild with tools/dev-install.sh and tools/fork-install.sh
```
