# Design: diffwalk completion

## Decisions

1. New file `cmd/diffwalk/completion.go`, `runCompletionCLI(args []string) int`, subcommands `bash`, `zsh`, `fish`, `help`.
2. Static scripts built with Go string templates; shared metadata tables (subcommand names and flags) so bash/zsh/fish stay consistent:
   - `completionTopFlags` = `--compare --debug-diff --json --help --version`
   - `commentSubs`, `ignoreSubs`, `markSubs`
   - per-subcommand flag lists (shared for all shells): e.g. `comment list`: `--json --jsonl --count --sort --reverse --status --path --author --text --since --until --scope --base --head --compare`; etc.
3. Script structure:
   - bash: function `_diffwalk_comp` using `COMPREPLY` with `compgen -W`, registration via `complete -F _diffwalk_comp diffwalk`.
   - zsh: `#compdef diffwalk`, `_arguments` / `compadd` with `_diffwalk_words`.
   - fish: `complete -c diffwalk -n ... -a ...` lines.
4. Exit codes: unknown shell 2 with `usage:` stderr; no args 2; help 0 printing usage to stdout.
5. Tests assert each script contains `diffwalk`, subcommand names and several flags, and zsh starts with `#compdef diffwalk`, fish has `complete -c diffwalk`, bash has `complete -F`.
