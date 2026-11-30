# 0007 — `release-please` authenticates as a GitHub App, so release-PR checks run and `main` can require them

## Status

Accepted — 2026-12-01. Supersedes [ADR-0004](0004-release-pr-checks-are-never-approved.md). Amends [ADR-0005](0005-main-is-protected-by-a-ruleset.md): its prohibition on a required status check is lifted, the rest of the ruleset stands. Governs [`.github/workflows/release.yml`](../../.github/workflows/release.yml) and the `CI result` job in [`.github/workflows/ci.yml`](../../.github/workflows/ci.yml); documented for contributors in [`CONTRIBUTING.md`](../../CONTRIBUTING.md) §"How releases work".

## Context

ADR-0004 accepted a red X on every release pull request as noise. Three months on, the noise had not stayed harmless. Every release since then repeated its signature, two runs held in `action_required` and finalised as `failure` with zero jobs within a second of the merge:

| Release | `CI` run | `Commitlint` run | Finalised | Pull request merged |
| --- | --- | --- | --- | --- |
| 0.2.3 | 35357212315 | 35357212120 | 14:37:46Z | 14:37:45Z |
| 0.2.4 | 39423363307 | 39423363427 | 12:35:43Z | 12:35:42Z |
| 0.3.0 | 46479324970 | 46479324731 | 18:01:44Z | 18:01:42Z |

The single exception proves the cause. For 0.2.2 someone clicked **Approve workflows to run**, and both runs (33738696509, 33738696340) ended `success`: nothing in the release commit fails CI, it simply never gets to run.

The cost ADR-0004 did not price in is that a red X which always means "never ran" teaches everyone to read red as noise. On 2026-11-30 a real infrastructure failure, a macOS job GitHub could not place on a runner, landed on `main` next to the release pull request's red X, and the two were reported together as "CI keeps failing". And because ADR-0004 also forbade a required status check, no pull request on `main` was ever gated on CI at all: the ruleset of ADR-0005 accepts a squash whatever its checks say.

GitHub's own change made the approval state deliberate rather than incidental. Its changelog of 2026-06-11, "[Bot-created pull requests can run workflows if approved](https://github.blog/changelog/2026-06-11-bot-created-pull-requests-can-run-workflows-if-approved/)", says the approval exists because such pull requests were otherwise "accidentally merged without having gone through CI", and offers no setting to waive it for `github-actions[bot]`. The [`GITHUB_TOKEN` documentation](https://docs.github.com/en/actions/concepts/security/github_token) names the way out: "use a GitHub App installation access token or a personal access token instead of `GITHUB_TOKEN` when creating or updating the pull request." The [`release-please-action` README](https://github.com/googleapis/release-please-action) says the same for its `token` input.

## Decision

**`release-please` authenticates with an installation token of a repository-owned GitHub App, minted per run by [`actions/create-github-app-token`](https://github.com/actions/create-github-app-token).** The App is installed on this repository only and holds three repository permissions, Contents, Pull requests and Issues, all read and write; the token the workflow mints asks for exactly those three. The App's client ID is the Actions variable `RELEASE_APP_CLIENT_ID` and its private key is the Actions secret `RELEASE_APP_PRIVATE_KEY`. The `release-please` job's own `GITHUB_TOKEN` has no permissions.

A GitHub App, not a personal access token: an installation token is scoped to the one repository and expires within the hour, while a PAT acts as the maintainer across everything they can reach and expires on a calendar nobody watches. ADR-0004 had already named the App as the preferred credential for exactly this switch.

**`main` requires two status checks: `CI result` and `PR title`.** `CI result` is a job in `ci.yml` that needs every other CI job and passes only when all of them succeeded, so the ruleset names one check instead of one per matrix leg and does not change when the matrix does. `PR title` is the subject that lands on `main`, because merges are squashed. `Commit messages` is deliberately not required: squashing discards a contributor's individual commits, so blocking a merge on them would gate on something that never reaches `main`.

## Consequences

- A release pull request carries real checks, created by the App's push and run without approval. A red X there now means a real failure.
- A pull request whose CI failed, including one where GitHub could not place a job on a runner, cannot be merged until the failed job is re-run and passes. That is the intended trade: an infrastructure outage delays a merge instead of letting an untested commit land.
- The repository now holds one standing credential, the App's private key. It can only mint tokens for this repository with the three permissions above. Rotating it means generating a new key on the App's settings page, replacing `RELEASE_APP_PRIVATE_KEY`, and deleting the old key there.
- The tag and the GitHub Release are now created by the App, so a workflow listening for tag pushes or `release` events would start. None exists: `goreleaser` still runs in the same `release.yml` run, from that run's outputs.
- Order matters when adopting this. The required checks are added to the ruleset only after a release pull request has shown both checks running under the App; adding them first would block every release pull request on checks that never start, which is the deadlock ADR-0004 warned about.
