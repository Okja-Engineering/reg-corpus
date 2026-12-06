# Contributing

How a change to this repository is made and lands. [GOVERNANCE.md](GOVERNANCE.md) says who decides.

## How a change lands

Every change goes through a pull request into `main`, which merges once a listed decider has acked its current head ([GOVERNANCE.md § Approval](GOVERNANCE.md#approval)); not enforced until the repository's ruleset requires it.

## Which change needs what

| Rung | Use it when | Artifacts |
|---|---|---|
| Pull request only | nothing has to be agreed first: a typo, docs, a dependency bump, a refactor that keeps behaviour, tests alone | a pull request |
| Issue, then pull request | one pull request, and the intent fits in an issue: a bug fix, a small change with no real alternatives | an issue saying what and how it will be checked, then a pull request with the evidence |
| Work folder | more than one pull request, a change people will notice, or a design with real alternatives | `docs/work/NNNN-slug/`: intent, then spec, then plan; a tracking issue; the pull requests |
| RFC | a change to a contract others depend on, to this process, or one that needs input beyond the maintainers | `docs/rfcs/NNNN-slug.md`, in its own pull request ([docs/rfcs/README.md](docs/rfcs/README.md)) |
| ADR | a decision someone will later ask "why" about; any rung can produce one | `docs/adr/NNNN-slug.md` ([docs/adr/README.md](docs/adr/README.md)) |

Pick the lowest rung that fits; when unsure, go one up. Not enforced.

## Work folders

A work folder, `docs/work/NNNN-slug/`, numbered from `0001`, holds a change's `intent.md`, then `spec.md`, then `plan.md`, each copied from [docs/templates/](docs/templates/). Each of these documents, and each RFC and ADR, opens with a status line naming a decider listed in [GOVERNANCE.md § Deciders](GOVERNANCE.md#deciders), such as `**Status:** draft. **Decider:** NAME.`: a work folder's documents and an RFC start `draft`, an ADR `proposed`, and only a listed decider changes the status. Not enforced.

## Commits

Subjects take the form `type(scope): subject`, with the types `feat`, `fix`, `docs`, `refactor`, `test` and `chore`, at most 72 characters and no trailing period, as the upstream AI-native SDLC process sets out. Commits and pull requests carry no tool credit. Not enforced.

## Tests

Write the failing test first and see it fail for the reason you expect, then make it pass; not enforced. Suites are `tests/test_*.sh`, and `tests/run-all.sh` runs them.

## What is enforced

| Enforcer | What it stops | When |
|---|---|---|
| `bin/check agents` | a `CLAUDE.md` other than the line `@AGENTS.md`; an `AGENTS.md` over 80 lines | when `bin/check` runs |
| `tests/run-all.sh` | a suite that fails; no suite found; a suite git tracks that did not run | when it runs |

## What is not enforced

Everything else in this file and in [GOVERNANCE.md](GOVERNANCE.md). The repository has no CI and no git hooks yet, so `bin/check` and `tests/run-all.sh` run only when you run them.
