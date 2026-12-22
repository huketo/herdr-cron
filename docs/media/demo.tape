# Render with `make demo`, which passes a temporary $DEMO to use as HOME. A Wait that
# does not match fails the render, so the demo cannot drift from the TUI unnoticed.
Output docs/media/demo.gif

Set Shell "bash"
Set FontSize 17
Set Width 1280
Set Height 680
Set Padding 20
Set CursorBlink false
Set TypingSpeed 60ms

Hide
Type `[ -d "$DEMO" ] || exit 1; export REPO=$PWD HOME=$DEMO PATH=$PWD/bin:$PATH XDG_CONFIG_HOME=$DEMO/.config XDG_DATA_HOME=$DEMO/.local/share XDG_STATE_HOME=$DEMO/.local/state XDG_CACHE_HOME=$DEMO/.cache && unset XDG_CONFIG_DIRS XDG_DATA_DIRS XDG_RUNTIME_DIR CLAUDE_CONFIG_DIR CODEX_HOME ${!HERDR_*}`
Enter
Type `mkdir -p ~/notes ~/.config/herdr-cron && cp "$REPO/docs/media/demo-jobs.yaml" ~/.config/herdr-cron/jobs.yaml && cd ~/notes && echo "Call the plumber on Monday" > todo.md`
Enter
Type `herdr-cron run-once word-count >/dev/null; herdr-cron run-once link-check >/dev/null 2>&1; (timeout 90 herdr-cron daemon --foreground >/dev/null 2>&1 &); sleep 1; clear; echo ready`
Enter
Wait+Screen /(?m)^ready/
Type "clear"
Enter
Sleep 300ms
Show

Type "herdr-cron"
Sleep 300ms
Enter
Wait+Screen /daemon running/
Wait+Screen /Link check/
Sleep 1800ms

# Why did it fail? The list, the job, the run's own output.
Down
Sleep 700ms
Enter
Wait+Screen /failure/
Sleep 1500ms
Enter
Wait+Screen /links\.txt is missing/
Sleep 2s
Escape
Sleep 400ms
Escape
Sleep 500ms

# A new job, with what its schedule means shown before it is saved.
Type "n"
Sleep 700ms
Type "Stand-up"
Tab 3
Type@15ms "0 9 * * 1-5"
Wait+Screen /repeats; next .*09:00/
Sleep 1500ms
Ctrl+S
Wait+Screen /Stand-up .*in /
Sleep 700ms
Down 2
Sleep 2200ms
