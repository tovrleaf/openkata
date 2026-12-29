# Changelog

## [Unreleased]

### Added

- Ending `Position changed.` for a user who changes their position
- Ending `Unresolved.` for a user who stops without new evidence
- Rule that a partly defeated challenge is not dropped: the receipt
  lists every angle tested
- Three eval scenarios, one for each new case

### Changed

- Description now covers closing a challenge when the user concedes,
  changes position or stops
- Settled the conflicts between rules on assumptions, closing
  questions, obvious choices and naming emotion
- A sound position gets the receipt with `Position holds.`, and the
  line after `Unresolved.` restates the open point
- Each rule is now stated once, where the agent acts on it
- The sound-position eval scenario asks for push back, as the other
  scenarios do. Its criteria are unchanged

## [1.0.0] - 2026-06-15

### Added

- Adversarial thinking partner skill
- Seven behavior rules for constructive disagreement
- Tone and anti-pattern constraints
- Exit condition with counterargument receipt
