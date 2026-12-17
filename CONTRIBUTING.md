# Contributing

Issues and pull requests are welcome. For a change larger than a fix, open an issue first, so the
approach is agreed before the code.

- How the code is laid out, the checks to run and the rules a change keeps: [AGENTS.md](AGENTS.md)
  (written for people and coding agents alike).
- `tools/check.sh` must pass; CI runs it on every pull request, and the tests on macOS and Windows.
- A change to an answer of the CLI rewrites `testdata/golden` (`go test ./cmd/codemap -run TestGolden
  -update`); say in the pull request why the answer changed.
- codemap knows no particular project: what differs between projects goes into `codemap.yml` and the
  presets, never into the code (docs/decisions/0006).
- A wrong answer on your project is best reported with a small Kotlin or Java example that shows it;
  `testdata/navapp` is where such examples become tests.
- Commit messages: one sentence on what changed and why it matters, no prefixes.
- A user-visible change adds a line under `[Unreleased]` in [CHANGELOG.md](CHANGELOG.md).
- Everyone taking part follows the [Code of Conduct](CODE_OF_CONDUCT.md).

## Checks

```
go vet ./... && go test ./...
```

`internal/build/navigation_test.go` builds the map of `testdata/navapp`, an app with one screen set per navigation
preset and one of fragments in an XML navigation graph (an `<action>`, a nested graph, a dialog, an
Activity started with an Intent); `testdata/navapp/update.sh` compiles it into `classes.zip` (Android SDK, Gradle).

`internal/project/gradle_test.go` runs the Gradle model script on a copy of the fixture, as `codemap init`
and as the build hook under Isolated Projects; it needs Gradle and the Android SDK, so it runs only with
`CODEMAP_GRADLE_TEST` set to the Gradle command (`CODEMAP_GRADLE_TEST=./gradlew go test ./internal/project`).

`cmd/codemap/golden_test.go` runs the CLI on the fixture and compares the `--json` of each call in `goldenCalls`
(without `meta`) with `testdata/golden`. The impact calls are the precision rules of the walk, one
scenario each in `testdata/navapp/app/src/main/java/navapp/impact`. A change that means to change
an answer rewrites the files with `go test -run TestGolden -update`; the diff is part of the review.
