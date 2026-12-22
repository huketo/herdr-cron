# herdr-cron

*English · [한국어](README.ko.md)*

A scheduler for automated work: `herdr-cron` runs shell commands and coding-agent prompts on a schedule, inside [Herdr](https://herdr.dev) panes. One Go binary, a JSON-first CLI a coding agent drives, and a mouse-driven TUI a human reads. Linux, macOS, Windows; pure Go, no cgo, no server, no database.

![The herdr-cron TUI: a failed job is opened down to its output, then a new weekday job is added](docs/media/demo.gif)

It is built for jobs nobody is watching. An agent job runs in a Herdr pane, with no client attached, and every run that failed, was skipped or got stuck on an approval dialog leaves a record. "Why did this not run at 03:00" has an answer.

It is not a workflow engine. A job is one command or one prompt, with no DAGs, steps or dependencies. [`docs/spec/01-overview.md`](docs/spec/01-overview.md) explains why, and compares it with existing schedulers.

## Install

**As a Herdr plugin.** Needs Herdr 0.8.2 or newer and Go, because the plugin is built from source. It starts the scheduler with every Herdr server. The second command puts the binary on `PATH`:

```sh
herdr plugin install huketo/herdr-cron
herdr plugin action invoke huketo.herdr-cron.install-cli
```

**With Go.** Everything except agent jobs works without Herdr:

```sh
go install github.com/huketo/herdr-cron/cmd/herdr-cron@latest
```

**From an archive.** The [Releases page](https://github.com/huketo/herdr-cron/releases) has archives for Linux, macOS and Windows on amd64 and arm64, with a `checksums.txt` to verify them.

**For your coding agent.** This links the binary into a directory on `PATH` and installs the bundled [Agent Skill](skills/herdr-cron/SKILL.md), which teaches an agent when and how to schedule work:

```sh
herdr-cron install-cli --with-skill
```

## Quick start

Check what a schedule means before you use it:

```sh
herdr-cron validate --schedule "17 3 * * 1-5" --timezone Asia/Seoul --next 5
```

Add a shell job, and run it once to see that it works:

```sh
herdr-cron job add --id build-smoke --schedule 30m --command 'go build ./... && go test ./...' --cwd ~/src/app
herdr-cron run-once build-smoke
```

Add an agent job by giving a prompt instead of a command:

```sh
herdr-cron job add --id nightly-deps --schedule "17 3 * * 1-5" --prompt 'Audit the dependencies in this repo.' --cwd ~/src/app
```

Start the scheduler. The Herdr plugin does this for you:

```sh
herdr-cron daemon --detach
```

Then open the TUI to see what will run and what happened:

```sh
herdr-cron
```

The other commands print JSON, except `run logs`, which prints the log itself. `herdr-cron schema` describes them all, and `--help` works on each.

## Before you leave it running

Agent runs cost money, so the defaults limit what an unattended job can spend:

- A job is disabled after three failed, timed-out or blocked runs in a row. `herdr-cron job resume` turns it back on.
- An agent job runs at most 24 times a day. Shell jobs have no limit.
- A failed run is not retried, and a job does not start while its previous run is still going.
- Trust a directory before you schedule an agent in it: start the agent there once by hand. Otherwise it stops at its trust dialog and the run ends as `blocked`.

The [safety defaults](docs/guide.md#safety-defaults) section has the full list and the settings that change them.

## Documentation

- [Guide](docs/guide.md): [one-time jobs](docs/guide.md#schedule-one-occurrence), [ways to run the scheduler](docs/guide.md#how-it-runs-your-jobs), [`jobs.yaml`](docs/guide.md#job-definitions), [JSON and exit codes](docs/guide.md#for-agents), [commands](docs/guide.md#command-reference), [the TUI](docs/guide.md#the-tui)
- [Troubleshooting](skills/herdr-cron/references/troubleshooting.md)
- [Specification](docs/spec/README.md), [design decisions](docs/adr/) and [research](docs/research/)
- [Contributing](CONTRIBUTING.md) and the [glossary](CONTEXT.md)

## Limitations

- **Only Linux is verified by running.** Tests run on macOS and Windows in CI, but service registration, mouse input, agent startup and suspend behaviour there come from documentation, not from use.
- **Agent kinds other than `claude` have never been started unattended**, so their startup dialogs are unknown.
- **Mouse input inside a Herdr pane is untested.** If it conflicts with Herdr's own, press `m` and use the keyboard.
- **Not built yet:** retries (`max_attempts` above 1 has no effect), worktree isolation (`agent.worktree` is ignored), and the TUI's `/` filter.

## Licence

MIT. See [LICENSE](LICENSE).
