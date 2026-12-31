## v0.19.6 (Released 2026-12-31)

BUILD

- Update `github.com/moov-io/ach` to v1.72.4 (#438)
- Update `github.com/moov-io/base` to v0.69.4 (#435)
- Update Docker Compose tag (#433) and GitHub Actions workflow dependencies (#434)

## v0.19.2 (Released 2026-12-17)

BUILD

- fix(deps): update all (#423). This updates github.com/moov-io/ach to v1.71.2.

## v0.19.1 (Released 2026-12-15)

BUILD

- fix(deps): update module github.com/moov-io/ach to v1.71.1 (#422)
- fix(deps): update module github.com/moov-io/base to v0.69.1 (#421)
- chore(deps): update moov/ach-test-harness docker tag to v0.19.0 (#419)

## v0.19.0 (Released 2026-12-10)

IMPROVEMENTS

- matcher: support StandardEntryClassCode (#417)
- ci: publish linux/arm64 release binary (#418)

BUILD

- fix(deps): update moov-io modules: ach v1.71.0, base v0.69.0, and iso4217 v0.5.1
- chore(deps): update go toolchain directive to v1.27.5 (#416)
- ci: bump the zizmor reusable workflow pin (#415)
- ci: use Dependabot for GitHub Actions updates (#414)
- fix(deps): update opentelemetry-go monorepo to v1.48.0 (#413)
- fix(deps): update all (#412)

## v0.18.2 (Released 2026-12-02)

BUILD

- Update the Go dependencies and tidy go.mod. This includes moov-io/ach v1.70.0, moov-io/base v0.68.4, and moov-io/iso4217 v0.5.0.
- fix(deps): update all (#410)
- chore(deps): update github/codeql-action action to v4.39.5 (#411)

## v0.18.1 (Released 2026-11-23)

BUG FIXES

- response: write copied entries again, and test the example configs (#407). The harness writes copy, return, and correction files again. ACHDriver.PutFile no longer rejects batches from the harness that have no file header or file control. The harness still validates FTP uploads.
- build: embed the default config, and smoke test the binary (#408). The binary contains configs/config.default.yml. Binaries from `make dist` and `go install` start outside the repository.
- cmd: log startup errors, and add -h and -version flags (#406). The program logs the real cause of a startup config error and exits. Before, it had a nil-pointer panic.

IMPROVEMENTS

- -version prints the version and exits. -h prints usage, including APP_CONFIG and APP_CONFIG_SECRETS (#406).
- docs: add getting started steps, delays and the search API (#409)

BUILD

- chore(deps): update github/codeql-action action to v4.39.4 (#405)
- fix(deps): update module github.com/moov-io/ach to v1.69.0 (#404)
- fix(deps): update module github.com/moov-io/ach to v1.68.1 (#403)
- chore(deps): update all (#402)

## v0.18.0 (Released 2026-11-16)

IMPROVEMENTS

- ci: publish linux/amd64 and linux/arm64 docker tags (#401)

BUILD

- chore(deps): update go toolchain directive to v1.27.4 (#400)
- fix(deps): update module github.com/moov-io/base to v0.68.2 (#399)
- fix(deps): update module github.com/moov-io/base to v0.68.1 (#398)
- chore(deps): update github/codeql-action action to v4.39.3 (#397)
- chore(deps): update moov/ach-test-harness docker tag to v0.17.2 (#396)

## v0.17.2 (Released 2026-11-03)

BUILD

- fix(deps): bump github.com/moov-io/ach to v1.68.0 (#395). The writer encodes Nacha records as ISO-8859-1.
- chore(deps): update github/codeql-action action to v4.39.2 (#394)
- fix(deps): update module github.com/moov-io/ach to v1.67.0 (#393)
- fix(deps): update module github.com/moov-io/ach to v1.66.0 (#392)
- fix(deps): update module github.com/moov-io/ach to v1.65.2 (#391)
- fix(deps): update module github.com/moov-io/base to v0.66.0 (#390)
- chore(deps): update github/codeql-action action to v4.39.1 (#389)
- fix(deps): update module github.com/moov-io/ach to v1.65.1 (#388)
- chore(deps): update go toolchain directive to v1.27.3 (#387)
- chore(deps): update github/codeql-action action to v4.39.0 (#386)
- chore(deps): update moov/ach-test-harness docker tag to v0.17.1 (#385)

## v0.17.1 (Released 2026-10-12)

IMPROVEMENTS

- fix: allow disabling admin pprof via config (#384). Servers.Admin.Pprof.Enabled: false disables pprof. If you omit the pprof config, pprof stays on.

BUILD

- chore(deps): update go toolchain directive to v1.27.2 (#383)
- fix(deps): update all (#382)
- fix(deps): update module github.com/moov-io/ach to v1.64.0 (#381)
- fix(deps): update opentelemetry-go monorepo to v1.47.0 (#380)
- fix(deps): update module github.com/moov-io/ach to v1.63.7 (#379)
- chore(deps): update github/codeql-action action to v4.38.2 (#378)
- fix(deps): update module github.com/moov-io/ach to v1.63.6 (#377)
- chore(deps): update github/codeql-action action to v4.38.1 (#376)
- chore(deps): update moov/ach-test-harness docker tag to v0.17.0 (#375)

## v0.17.0 (Released 2026-09-17)

IMPROVEMENTS

- feat: support returning ACK entries for CCD (#374). CCD checking credit and savings credit entries (transaction codes 22 and 32) request an acknowledgment when the discretionary data is AK. The harness still uses returns and corrections first. The harness can copy an entry and also return an ACK for it.
- Add AGENTS.md pointing at org-wide agent instructions

BUG FIXES

- fix: jail entries and batches search path to the FTP root (#358)

BUILD

- fix(deps): bump github.com/moov-io/ach to v1.63.5 and otel sdk/exporters to v1.46.0
- fix(deps): update module github.com/moov-io/ach to v1.63.4 (#373). This also updates the go directive to 1.26.0.
- fix(deps): bump google.golang.org/grpc to v1.83.2 (#371)
- chore(deps): update go toolchain directive to v1.27.1 (#370)
- fix(deps): update module github.com/moov-io/base to v0.63.3 (#359)
- Other dependency and CI updates (#349-#357, #360-#369, #372), including zizmor GitHub Actions security analysis (#355)

## v0.16.7 (Released 2026-08-07)

IMPROVEMENTS

- fix: migrate to goftp.io/server/v2 (#347)

BUILD

- chore(deps): bump github.com/moov-io/base to v0.62.1 (#348)
- fix(deps): update all (#318)
- fix(deps): update opentelemetry-go monorepo to v1.45.0 (#345)
- chore(deps): update moov/ach-test-harness docker tag to v0.16.6 (#344)

## v0.16.6 (Released 2026-07-30)

BUILD

- fix(deps): update google.golang.org/grpc to v1.82.1 (GO-2026-6061)

## v0.16.5 (Tagged 2026-07-30, no GitHub release)

BUILD

- fix(deps): update github.com/moov-io/ach to v1.62.0
- fix(deps): update module github.com/moov-io/ach to v1.61.3 (#343)
- fix(deps): update module github.com/moov-io/ach to v1.61.2 (#342)
- chore(deps): update go toolchain directive to v1.26.5 (#341)
- fix(deps): update all (#340)
- fix(deps): update opentelemetry-go monorepo to v1.44.0 (#339)
- chore(deps): update moov/ach-test-harness docker tag to v0.16.4 (#338)

## v0.16.4 (Released 2026-05-11)

BUILD

- Dependency updates: moov-io/ach up to v1.61.0, moov-io/base up to v0.61.2, the Go toolchain up to v1.26.3, OpenTelemetry, and the Renovate config (#320-#337)
- chore: remove nolint directives
- test: verify copying includes addenda

## v0.16.3 (Released 2026-01-12)

IMPROVEMENTS

- response: copy addenda02 and addenda05 records over (#319)

BUILD

- build: use macos-latest
- Dependency updates: moov-io/ach up to v1.55.1, moov-io/base up to v0.60.0, the Go toolchain up to v1.25.5, and OpenTelemetry (#260, #301-#317)

## v0.16.2 (Released 2025-06-24)

BUILD

- build: update moov-io/ach to v1.51.0
- fix(deps): update module github.com/moov-io/base to v0.56.0 (#300)
- fix(deps): update module github.com/moov-io/base to v0.55.1 (#298)
- fix(deps): update module github.com/moov-io/ach to v1.50.0 (#299)
- chore(deps): update dependency go to v1.24.4 (#297)
- fix(deps): update module github.com/moov-io/ach to v1.49.2 (#296)
- fix(deps): update module github.com/moov-io/ach to v1.49.1 (#295)
- fix(deps): update opentelemetry-go monorepo to v1.36.0 (#294)
- chore(deps): update moov/ach-test-harness docker tag to v0.16.1 (#293)
- chore(deps): update dependency go to v1.24.3 (#292)

## v0.16.1 (Released 2025-05-19)

BUILD

- build: update dependencies

## v0.16.0 (Released 2025-01-17)

IMPROVEMENTS

- feat: uploaded files which are invalid won't be successfully accepted by ach-test-harness

BUILD

- fix(deps): update module github.com/moov-io/ach to v1.45.3 (#278)

## v0.15.1 (Released 2024-12-17)

IMPROVEMENTS

- docs: add not matcher section
- fix: Match is empty if CompanyIdentification and CompanyEntryDescription are blank
- response: record errors on spans
- response: sort entries before final .Create()

BUILD

- fix(deps): update opentelemetry-go monorepo to v1.33.0 (#272)

## v0.15.0 (Released 2024-12-11)

IMPROVEMENTS

- response: add companyID and companyEntryDescription as matcher fields
- response/match: add "NOT" matcher conditions

BUILD

- fix(deps): update module github.com/moov-io/ach to v1.44.2 (#268)
- fix(deps): update opentelemetry-go monorepo to v1.32.0 (#264)

## v0.14.3 (Released 2024-09-17)

IMPROVEMENTS

- response: include more uniqness in generated filenames

BUILD

- fix(deps): update opentelemetry-go monorepo to v1.30.0

## v0.14.2 (Released 2024-09-11)

IMPROVEMENTS

- configs: set up default service name for telemetry
- feat: support GL and Loan transaction codes for Returns/NOCs

BUILD

- (deps): update opentelemetry-go monorepo to v1.29.0
- chore(deps): update actions/checkout action to v4
- chore(deps): update actions/setup-go action to v5
- chore(deps): update github/codeql-action action to v3
- chore(deps): update golang docker tag to v1.23
- fix(deps): update module github.com/moov-io/ach to v1.42.0

## v0.13.1 (Released 2024-08-13)

IMPROVEMENTS

- response: remove noisy match spans

## v0.13.0 (Released 2024-08-12)

IMPROVEMENTS

- meta: add telemetry via OpenTracing

BUILD

- fix(deps): update module github.com/moov-io/ach to v1.41.0

## v0.12.1 (Released 2024-07-19)

IMPROVEMENTS

- service: switch logging to DiscardLogger

## v0.12.0 (Released 2024-07-18)

IMPROVEMENTS

- feat: simplify green path logging

BUILD

- fix(deps): update module github.com/moov-io/base to v0.51.1
- fix(deps): update module github.com/moov-io/ach to v1.40.1

## v0.11.0 (Released 2024-06-26)

IMPROVEMENTS

- feat: batches endpoint for searching files and returning batches

BUILD

- fix(deps): update module github.com/moov-io/ach to v1.40.3
- fix(deps): update module github.com/moov-io/base to v0.50.0

## v0.10.5 (Released 2024-05-10)

IMPROVEMENTS

- response: fix ATX/CTX AddendaCount in entry transformer

BUILD

- fix(deps): update module github.com/moov-io/ach to v1.39.2
- fix(deps): update module github.com/moov-io/base to v0.49.2

## v0.10.4 (Released 2024-04-11)

IMPROVEMENTS

- response: fixup ODFI and RDFI Identification on corrections and returns
- test: verify ODFIIdentification in return/correction BatchHeader
- test: verify every prenote correction and return transaction code

BUILD

- chore(deps): update dependency go to v1.22.2
- fix(deps): update module github.com/moov-io/ach to v1.37.2

## v0.10.3 (Released 2024-03-20)

IMPROVEMENTS

- fix: adjust TransactionCode code for prenote returns

BUILD

- chore(deps): update dependency go to v1.22.1
- fix(deps): update module github.com/moov-io/ach to v1.36.1
- fix(deps): update module github.com/stretchr/testify to v1.9.0

## v0.10.2 (Released 2024-02-23)

IMPROVEMENTS

- fix: use RDFI in batch header for returns/corrections/etc

## v0.10.1 (Released 2024-02-12)

BUILD

- build: fix issue when releasing on ARM macos

## v0.10.0 (Released 2024-02-08)

IMPROVEMENTS

- fix: cleanup matching logs, one log per entry

BUILD

- fix(deps): update module github.com/moov-io/ach to v1.34.2
- fix(deps): update module github.com/moov-io/base to v0.48.5
- test: run on macos 13.x (Intel) and 14.x (M1/ARM)
- chore(deps): update golang docker tag to v1.22

## v0.9.1 (Released 2023-11-27)

IMPROVEMENTS

- achx: fix ABA8 panic, generate correction/return trace numbers from RDFIIdentification
- fix: use fmt.Errorf instead of pkg/errors
- response: set OriginalDFI correctly on corrections/returns

## v0.9.0 (Released 2023-11-21)

IMPROVEMENTS

- response: compare entryType directly against TransactionCode as well

BUILD

- chore(deps): update dependency go to v1.21.4
- fix(deps): update module github.com/gorilla/mux to v1.8.1
- fix(deps): update module github.com/moov-io/ach to v1.33.3
- fix(deps): update module github.com/moov-io/base to v0.48.2

## v0.8.3.1 (Released 2023-09-22)

IMPROVEMENTS

- feat: generate multiple batches in one reconciliation file

BUILD

- fix(deps): update module github.com/moov-io/ach to v1.32.2
- fix(deps): update module github.com/moov-io/base to v0.46.0
- fix(deps): update go version to v1.21.0

## v0.8.2 (Released 2023-08-11)

IMPROVEMENTS

- feat: Add directory to search options on entries search API
- fix: Fix logic in transforming cases of multiple entries

BUILD

- fix(deps): update module github.com/moov-io/ach to v1.32.1
- fix(deps): update golang docker tag to v1.21

## v0.8.1 (Released 2023-08-03)

This release of ach-test-harness includes a new property (`delay: <duration>`) on actions,
which allows for returns and corrections to be produced after the initial upload. The delay
feature allows for more testing scenarios.

IMPROVEMENTS

- feat: add support for future-dated actions
- test: verify OriginalTrace is set properl

BUILD

- fix(deps): update module github.com/moov-io/ach to v1.32.0
- fix(deps): update module github.com/moov-io/base to v0.45.1

## v0.7.0 (Released 2023-02-21)

IMPROVEMENTS

- feat: add prenote entryType matcher, properly correct/return prenotes
- fix: FINAL match log
- test: linter fixup, increase coverage requirement

BUILD

- build: update moov-io/ach to v1.29.0
- chore(deps): update golang docker tag to v1.20
- fix(deps): update module github.com/moov-io/base to v0.39.0

## v0.6.9 (Released 2023-01-13)

Note: moov-io/ach version v1.28.0 does not preserve spaces in fields like `DFIAccountNumber`. Enable `PreserveSpaces: true` to restore this behavior.

BUILD

- fix(deps): update module github.com/moov-io/ach to v1.28.0
- fix(deps): update module github.com/moov-io/base to v0.38.1

## v0.6.8 (Released 2022-12-08)

BUILD

- fix(deps): update module github.com/moov-io/ach to v1.26.0
- fix(deps): update module github.com/moov-io/base to v0.37.0

## v0.6.7 (Released 2022-11-15)

BUILD

- fix(deps): update module github.com/moov-io/ach to v1.23.1
- fix(deps): update module github.com/moov-io/base to v0.36.2
- fix(deps): update module github.com/stretchr/testify to v1.8.1

## v0.6.6 (Released 2022-09-21)

IMPROVEMENTS

- response/match: use structured logging

BUILD

- build: Use go1.19.1 in CI and releases
- fix(deps): update module github.com/moov-io/ach to v1.20.1

## v0.6.4 (Released 2022-09-19)

BUILD

- build: require go 1.19.1 in CI/CD

## v0.6.3 (Released 2022-09-19)

BUILD

- chore(deps): update dependency golang to v1.19
- fix(deps): update module github.com/stretchr/testify to v1.8.0
- fix(deps): update module github.com/moov-io/base to v0.35.0

## v0.6.2 (Released 2022-05-18)

BUILD

- chore(deps): update dependency golang to v1.18
- fix(deps): update module github.com/moov-io/ach to v1.15.1
- fix(deps): update module github.com/moov-io/base to v0.29.2
- fix(deps): update module github.com/stretchr/testify to v1.7.1

## v0.6.1 (Released 2021-11-16)

IMPROVEMENTS

- entries: search even partial files

## v0.6.0 (Released 2021-11-08)

BREAKING CHANGES

moov-io/base introduces errors when unexpected configuration attributes are found in the files parsed on startup.

BUILD

- chore(deps): update moov/ach-test-harness docker tag to v0.5.2
- fix(deps): update module github.com/moov-io/ach to v1.12.2
- fix(deps): update module github.com/moov-io/base to v0.27.0

## v0.5.2 (Released 2021-09-14)

IMPROVEMENTS

- service: create Action.Copy paths on startup

BUILD

- chore(deps): update golang docker tag to v1.17
- fix(deps): update module github.com/moov-io/ach to v1.12.1
- fix(deps): update module github.com/moov-io/base to v0.24.0

## v0.5.1 (Released 2021-08-11)

BUG FIXES

- response: write parent directories if needed

BUILD

- build: enable gosec linter
- chore(deps): update moov/ach-test-harness docker tag to v0.5.0
- fix(deps): update module github.com/moov-io/base to v0.22.0

## v0.5.0 (Released 2021-07-30)

ADDITIONS

- entries: add search endpoint over account numbers, trace numbers, amount, and created at timestamps
- response: Allow setting `ach.ValidateOpts` in config

BUILD

- build: use debian stable's slim image
- fix(deps): update module github.com/moov-io/ach to v1.10.1
- fix(deps): update module github.com/moov-io/base to v0.21.1

## v0.4.1 (Released 2021-06-28)

This release contains MacOS and Windows binaries.

## v0.4.0 (Released 2021-03-30)

BREAKING CHANGES

- response: add entry type matcher for debit or credit entry

IMPROVEMENTS

- build: update moov-io/base together with gogo/protobug to fix CVE
- docs: refresh the readme after newer matchers

## v0.3.0 (Released 2021-03-22)

ADDITIONS

- response: add a "Copy" matcher for mirroring entries to another file
- response: introduce RoutingNumber matcher
- service: add route to render merged config

IMPROVEMENTS

- config: add example of routingNumber -> copy response
- fix(deps): update module github.com/moov-io/ach to v1.6.3

BUG FIXES

- configs: fix default with empty object

## v0.2.2 (Released 2021-03-10)

BUG FIXES

- response/matcher: fix strict match on amounts
- response/matcher: fix sprintf logs in matcher

IMPROVEMENTS

- response: include debug logging in matching

## v0.2.1 (Released 2021-03-08)

BUG FIXES

- response: count positive/negative matches for complex Action selection

## v0.2.0 (Released 2021-03-03)

ADDITIONS

- response: include matcher for IndividualName

IMPROVEMENTS

- response: add Matcher tests
- response: add MorphEntry transform tests

## v0.1.2 (Released 2021-03-02)

BUG FIXES

- response: don't create Batch or File if it's empty

BUILD

- fix(deps): update module github.com/moov-io/base to v0.17.0

## v0.1.1 (Released 2021-03-02)

BUILD

- Fix `docker push` command in release Action

## v0.1.0 (Released 2021-03-02)

This is the initial release of ach-test-harness. Please try it out and let us know in our `#ach` slack channel your thoughts, bugs, improvements, and feedback!
