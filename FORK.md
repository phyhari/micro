# Personal micro fork (phyhari)

## Layout

| Branch | Worktree | Command | Contents |
|---|---|---|---|
| `improved` | `/var/home/zs/Projects/Micro` | `micro` | Upstream `master` + small patch set (#4336 save prompt, #4346 multi-cursor paste, ...) |
| `micro-dev` | `/var/home/zs/Projects/micro-dev` | `micro-dev` | PR #4174 (tcell v3, Go 1.26) + `improved` patches, with multi-cursor paste adapted to the v3 paste event stream |

Both binaries share `~/.config/micro`; settings, colorscheme, bindings and plugins apply to both.
Use `micro` for daily editing and `micro-dev` to test the tcell v3 work.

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
git rebase upstream/master improved
# for the dev branch, merge/rebase upstream/master and rebuild with tools/dev-install.sh
```
