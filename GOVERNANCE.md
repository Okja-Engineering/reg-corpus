# Governance

Who decides what in this repository. [CONTRIBUTING.md](CONTRIBUTING.md) says how a change lands.

## Roles

- **Deciders**, listed in [§ Deciders](#deciders), make the reserved decisions.
- **Contributors** propose changes through pull requests.
- **Agents** draft changes and may review them. They take no reserved decision and carry no tool credit; not enforced.

## Reserved decisions

Only a listed decider makes these:

- accepting a work folder's intent, spec or plan, an RFC or an ADR, or changing its status line or `**Decider:**` field;
- approving a pull request into `main`;
- changing [§ Deciders](#deciders).

Who made a decision is not enforced.

## Approval

A decider approves a pull request by commenting `Ack at <head SHA>` on its current head, and a new push needs a new ack. Whoever merges quotes that comment on the pull request first. With two or more deciders listed, a ruleset can also require a decider's review; with one, it cannot, since GitHub refuses self-approval. Approval is not enforced until the repository's ruleset requires it.

## Deciders

- Matthew Van Dusen
