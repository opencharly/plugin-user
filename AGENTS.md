# plugin-user — agent rules

> The org rulebook is the umbrella [`AGENTS.md`](https://github.com/opencharly/opencharly/blob/main/AGENTS.md)
> (opencharly/opencharly). It governs this repo. This file adds the rules only this repo has; read
> the org rulebook first. The D-numbers are rows of the umbrella's
> [`DESIGN.md`](https://github.com/opencharly/opencharly/blob/main/DESIGN.md), and the `user` word's of this repository's
> [`DESIGN.md`](DESIGN.md).

## C0 for this repo

- `/charly-internals:plugin` — before any change to the verb or its manifest.
- `/charly-internals:go` — before any change to Go code or to `schema/user.cue`.
- `/charly-check:check` — before a check is written or run.

## A question that was not answered is an error

*Enforces: C3 (D-USER-3).* **When:** you change how the verb looks at an account. **Do:** call an
account absent when `getent` ends with 2, its answer for "not found", or with 0 and a line for another account
name (`getent` reads a number as a uid), and answer every other failure as an error. Read lingering from the mark systemd keeps, because `loginctl` fails for an account without a session and
in an image that is not running. **Done when:** `TestThePluginSeesTheAccountsOfTheVenue` and
`TestThePluginAnswersAnErrorWhenNothingWasSeen` pass. *Detail:* `/charly-internals:plugin`.

## The schema is the one source of the input

*Enforces: C4 (D-USER-1, D-USER-2).* **When:** you change what a check may write under `user`.
**Do:** edit `#UserCheck` in `schema/user.cue` and run `go test ./params -update`, which writes
`params/cue_types_gen.go`. `#UserCheck` describes the value under the word, never the word as a key, and
none of the check's own fields, such as `run_as`, `timeout` and `retry`: they are `spec`'s, the same for
every verb. **Done when:** `TestTheSchemaTakesANameAndWhatTheAccountIs` has a case for the change, and
`go test ./...` passes without `-update`. *Detail:* `/charly-internals:go`, `/charly-check:check`.

## The gate

Before a push, run the commands of every class the change has, in this repository's root.

| Change class | Command |
|---|---|
| Go code or the schema | `go vet ./...`, `golangci-lint run ./...`, `go test -race ./...` |
| A `charly.yml` | `charly box validate` |

## Where things are documented

- `README.md` — what the verb does and how a check uses it.
- `schema/user.cue` — the input the verb takes.
