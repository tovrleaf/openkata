---
status: ACCEPTED
date: 2026-12-17
authors: [niko.kivela]
---

# 0013. Add the kōbō words to the kata vocabulary

## Context

Spec 0038 builds a factory that turns an idea into a pull request. You
plan the work with an agent and approve the plan. Builders then work on
its tasks in disposable VMs, a verifier checks the result against the
spec, and a reviewer judges the code. You review and merge the pull
request.

ADR 0004 gave the project a kata vocabulary: kata, dojo kun, sensei
profiles, the dojo and the ryu. It has no words for the factory or its
parts. The factory needs names in the docs. It also needs plain names
in the settings, the code and the specs, where a reader should not
have to learn the metaphor first.

## Decision Drivers

- The docs should tell the factory's story in the project's own
  vocabulary, as ADR 0004 asks
- Settings, paths, specs and code are read by people and agents who
  may not know the vocabulary, so they need plain words
- The binary needs one short name

## Decision

We add four words to the vocabulary of ADR 0004. Each has a plain word
that is used outside the docs:

| Concept | Kata term | Plain word | Description |
|---------|-----------|------------|-------------|
| The factory | kōbō (工房, workshop) | factory, `kobo` | The tool that turns an idea into a pull request |
| One idea in the factory | keiko (稽古, practice) | work item | One idea and its branch, until it is merged |
| An agent that builds a task | uchi-deshi (内弟子, apprentice) | builder | Does one task in a VM |
| Checking against the spec | kumite (組手, sparring) | verification, verifier | Checks a built keiko against its spec |

The kata words appear only in the site docs and in this ADR. The binary
is `kobo`, the only kata word outside them. Settings and paths belong
to openkata and use plain words: `openkata.yaml` and
`~/.config/openkata/`. The README's vocabulary table gets a row for
kōbō only.

## Alternatives Considered

### Kata words everywhere

- **Pros:** One set of names, and the metaphor is used throughout
- **Cons:** A setting such as `uchi_deshi.model` or a path such as
  `~/.config/kobo/` must be translated before it can be used
- **Rejected because:** Settings and code must be clear to a reader
  who has not read the vocabulary

### Plain words everywhere

- **Pros:** Nothing to learn
- **Cons:** The factory would be the one part of the project outside
  its vocabulary
- **Rejected because:** ADR 0004 makes the vocabulary the project's
  identity, and the docs should keep it

### `kobo.yaml` and `~/.config/kobo/`

- **Pros:** The names match the binary
- **Cons:** The settings also cover evals, which are not part of the
  factory
- **Rejected because:** The settings belong to openkata, so they use
  its name

## Consequences

### Positive

- The docs tell the factory's story in the project's words
- Settings, specs and code stay plain, and the word table maps one to
  the other

### Negative

- Two names for each part, so a reader of both the docs and the code
  must know the table
- More Japanese terms for readers who do not know them

### Neutral

- `kobo` is the only kata word in a command or a path
