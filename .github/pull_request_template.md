## What and why

<!-- One paragraph, in GLOSSARY.md's words. -->

Spec: <!-- .scratch/<feature>/spec.md, or "none: one-line fix" -->

## ADR impact

- [ ] None
- [ ] Amends ADR-____ (front matter `amends:` set)
- [ ] New ADR: docs/adr/____-….md

## Minimal diff

<!-- Which extension point (new step file, view, flag…) and why no
working module was rewritten. Paste the diff budget line from the
"Diff budget" check; if over 400, say why it cannot be split and add the
label diff-budget-override. -->

## Checks

- [ ] Tests written first; each behaviour in the spec has one
- [ ] `make lint` and `make test` pass locally
- [ ] Docs updated with the change (runbook for commands, README, GLOSSARY.md)

## Security and validation (tick what applies, or "n/a")

- [ ] Subscribe function, secrets, fetched data, HTML output, scripts or workflows touched: `security-audit` done
- [ ] New environment variable: name in `.env.example`, parity script passes
- [ ] Front matter, YAML or build-output contract changed: test pins the new behaviour
- [ ] No `draft: true` removed, no `verified:` set, no tag (Author-only)
