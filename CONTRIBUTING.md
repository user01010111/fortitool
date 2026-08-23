# Contributing

Keep changes small, testable, and limited to one format or command contract at
a time. Do not include firmware or other proprietary inputs in the repository.

## Required checks

Use Go 1.26.6 with `GOTOOLCHAIN=local`. Run these four gates before submitting
a change:

```sh
gofmt -l .
go vet ./...
go test ./...
CGO_ENABLED=0 go build -o fortitool ./cmd/fortitool
```

`gofmt -l .` must produce no output. The `CGO_ENABLED=0` build is the
release-shaped command: changes must not introduce a runtime dependency on cgo
or system libraries.

Also run `go test -race ./...` on a supported host. Changes to fixed-width
arithmetic, binary layouts, or platform-specific code need the relevant
32-bit build or test, including Linux/386 where applicable. CLI or plugin
changes must also pass both strict manifest checks:

```sh
claude plugin validate .claude-plugin/marketplace.json --strict
claude plugin validate plugin/.claude-plugin/plugin.json --strict
```

## Fixtures and sensitive inputs

Repository tests must build synthetic, redistributable fixtures in the test or
with a reviewed generator. Keep them as small as the format case permits.

Do not commit or attach firmware images, configuration backups, extracted
payloads, recovered keys, secrets, device or account identifiers, or unrelated
logs. A test must not depend on a locally held sample or an external dataset.

## Evidence levels

Use the narrowest label that describes what was actually exercised:

| Level | Meaning |
|---|---|
| Source inspection | The behaviour is visible in the exact source. |
| Generated test | A repository test constructs its own input and exercises the path. |
| Build or package gate | Formatting, compilation, vet, tests, or packaging completed for one exact tree. |
| Real-input acceptance | A command completed on a separately authorised real input and its output was checked at the stated stage. |
| Runtime or platform acceptance | Behaviour ran on the claimed OS, filesystem, VM, device, or other runtime. |

Generated tests do not prove real-input compatibility. A cross-build proves
compilation for that target, not runtime behaviour. Format claims should name
the layer or command exercised, the relevant layout or architecture boundary,
the evidence level, and the remaining acceptance gap.

## Command and format changes

A command contract change must update its `-h` text, README examples, and
`plugin/skills/fortios-firmware/SKILL.md` in the same change. Keep exit status,
argument order, output publication, permissions, redaction, and terminal-safe
display behaviour aligned across those surfaces. Update manifest descriptions
when the implemented surface changes, but do not change versions as a side
effect.

When implementing a format detail from public research, credit the source next
to the algorithm or invariant it informed and in reader documentation where it
helps. State the implemented subset directly; do not turn a port, generated
test, or compile result into a broader compatibility claim.

Avoid unrelated cleanup in the same pull request. Add focused generated tests
for success and rejection paths, and call out any check that could not run.
