# Branch Coverage Report — Manual Steps

This document contains every command needed to generate a comprehensive branch coverage report using the three-tool strategy. Run these manually at Phase 1 (baseline) and Phase 3 (final) of the test implementation workflow.

---

## Version Reference

| Component | Version Used | Go 1.26.1 Compatible | Notes |
|---|---|---|---|
| **Go** | `1.26.1` (Mar 5, 2026) | ✅ | Confirmed installed |
| **gobco** | `v1.3.4` | ✅ | Install standalone via `go install` |
| **exhaustive** (via golangci-lint) | bundled in `v2.11.3` | ✅ | Uses `golang.org/x/tools v0.42.0` |
| **golangci-lint** | `v2.11.3` (Mar 10, 2026) | ✅ | Built with Go 1.26.1; confirmed working |

> **Important:** `exhaustive` is used exclusively through `golangci-lint v2.11.3` — no separate installation needed.

---

## Step 0 — Install Go

> Skip this section if `go version` already prints `go1.26.x` or later.

### Windows

1. Download the installer from the official release page:
   ```
   https://go.dev/dl/go1.26.1.windows-amd64.msi
   ```
2. Run the `.msi` installer — it sets `PATH` automatically.
3. Open a **new** PowerShell window and verify:
   ```powershell
   go version
   # Expected output: go version go1.26.1 windows/amd64
   ```
4. If `go` is not recognised after install, add it to PATH manually:
   ```powershell
   # Add permanently via System Environment Variables UI, or temporarily per session:
   $env:Path += ";C:\Program Files\Go\bin"
   go version
   ```

### macOS
```bash
# Using the official installer
# Download: https://go.dev/dl/go1.26.1.darwin-amd64.pkg
# Or via Homebrew:
brew install go
brew upgrade go     # if already installed

go version
# Expected: go version go1.26.1 darwin/amd64
```

### Linux
```bash
# Download and install
wget https://go.dev/dl/go1.26.1.linux-amd64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.26.1.linux-amd64.tar.gz

# Add to PATH (add to ~/.bashrc or ~/.zshrc for permanence)
export PATH=$PATH:/usr/local/go/bin

go version
# Expected: go version go1.26.1 linux/amd64
```

---

## Step 1 — Install Test Coverage Tools (One-time)

> Run these once after Go is installed. All tools land in `$GOPATH/bin`:
> - Windows: `%USERPROFILE%\go\bin`
> - macOS/Linux: `~/go/bin`

```bash
# 1. gobco v1.3.4 — condition/branch coverage per boolean expression
#    Compatible with Go 1.26.1 ✅
go install github.com/rillig/gobco@latest

# 2. golangci-lint v2.11.3 — lint runner that bundles exhaustive internally
#    IMPORTANT: v2 uses /v2/ in the module path — the old v1 path will install an outdated version
#    Compatible with Go 1.26.1 ✅ (built with go1.26.1, uses golang.org/x/tools v0.42.0)
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.11.3

# NOTE: exhaustive is bundled inside golangci-lint — no separate install required.
```

> **Windows PATH note:** If PowerShell says `command not found` after install, add the Go bin directory to your session:
> ```powershell
> $env:Path += ";$env:USERPROFILE\go\bin"
> ```
> To make this permanent, add `%USERPROFILE%\go\bin` via **System Properties → Environment Variables → PATH**.

**Verify both tools are installed and working:**
```bash
gobco -help                # should print: usage: gobco.exe [options] package...
golangci-lint --version    # should print: golangci-lint has version 2.11.3 built with go1.26.1
```

---

## Coverage Goal (Step 2 onwards)


| Tool                        | Target        | Fails CI when                     |
| --------------------------- | ------------- | --------------------------------- |
| `go tool cover` (statement) | ≥ 80% total   | Coverage drops below 80%          |
| `gobco` (condition)         | ≥ 80%         | Conditions evaluated only one way |
| `exhaustive` (switch)       | Zero warnings | Any switch case arm is missing    |


---

## Phase 1 — Baseline Report (before writing tests)

Run against the existing code to identify every uncovered branch, condition, and switch arm. This output is your gap list for test implementation.

### Step 1.1 — Statement Coverage (go tool cover)

**v1 module (root):**

```bash
# Run tests and emit coverage profile
go test -short -covermode=count -coverprofile="Test Report/v1_baseline_coverage.out" ./...

# Per-function text summary
go tool cover -func="Test Report/v1_baseline_coverage.out"

# Visual HTML — open in browser (red = uncovered block)
go tool cover -html="Test Report/v1_baseline_coverage.out" -o "Test Report/v1_baseline_coverage.html"
```

**v2 module (from v2/ directory):**

```bash
cd v2

go test -short -covermode=count -coverprofile="../Test Report/v2_baseline_coverage.out" ./...

go tool cover -func="../Test Report/v2_baseline_coverage.out"

go tool cover -html="../Test Report/v2_baseline_coverage.out" -o "../Test Report/v2_baseline_coverage.html"
```

**How to read the HTML output:**

- **Green block** = statement executed at least once ✅
- **Red block** = statement never executed ❌ → needs a test
- Each `if/else` arm is a separate block — red arm = missing branch test

---

### Step 1.2 — Condition Coverage (gobco)

> **gobco limitation:** v1.3.4 only accepts **one package per invocation** — passing multiple packages causes a panic.
> Run it once per package and append the output.

**v1 module — run once per package:**

```powershell
gobco .; $null = $?
gobco ./awsutil; $null = $?
gobco ./mock; $null = $?
```

**v2 module — from v2/ directory:**

```powershell
cd v2
gobco .; $null = $?
gobco ./awsutil; $null = $?
gobco ./mock; $null = $?
```

**How to read gobco output:**

```
discount.go:18:5: "price < 0" was never false      ← TRUE branch only tested, FALSE arm missing
discount.go:28:5: "quantity >= 100" was never true  ← FALSE branch only tested, TRUE arm missing
discount.go:44:8: "err != nil" was never true       ← error path never triggered

Condition coverage: 9/12 = 75.0%   ← below 80%, needs more tests
```

Each line gives you: file, line, exact expression, and which outcome is missing. Write one test case per flagged line.

**Save gobco output to file (append each package):**

```powershell
# v1 — one package per invocation, append to single file
# "; $null = $?" silences PowerShell's NativeCommandError noise when gobco exits non-zero
# (e.g. due to a failing test). It is a no-op when tests pass. Safe on all commands.
gobco .         >  "Test Report/v1_baseline_gobco.txt" 2>&1; $null = $?
gobco ./awsutil >> "Test Report/v1_baseline_gobco.txt" 2>&1; $null = $?
gobco ./mock    >> "Test Report/v1_baseline_gobco.txt" 2>&1; $null = $?

# v2 — from v2/ directory
gobco .         >  "../Test Report/v2_baseline_gobco.txt" 2>&1; $null = $?
gobco ./awsutil >> "../Test Report/v2_baseline_gobco.txt" 2>&1; $null = $?
gobco ./mock    >> "../Test Report/v2_baseline_gobco.txt" 2>&1; $null = $?
```

---

### Step 1.3 — Switch Case Coverage (exhaustive via golangci-lint)

> Use golangci-lint to run exhaustive — do **not** run `exhaustive` standalone on Go 1.26.1 (incompatible).
> The `--enable-only` flag is the v2 replacement for the removed `--disable-all` flag.

```bash
# v1 — run exhaustive only (no other linters)
golangci-lint run --enable-only exhaustive --no-config ./...

# v2 — from v2/ directory
cd v2
golangci-lint run --enable-only exhaustive --no-config ./...
```

**How to read exhaustive output:**

```
sonyflake.go:45:2: exhaustive: missing cases in switch of type CustomerTier: TierEnterprise
```

This means `TierEnterprise` has no `case` arm in that `switch` — either the case is missing from production code, or no test ever passes that value. Zero output lines = all switch arms are covered.

**Save exhaustive output to file:**

```bash
# v1
golangci-lint run --enable-only exhaustive --no-config ./... > "Test Report/v1_baseline_exhaustive.txt" 2>&1

# v2
cd v2
golangci-lint run --enable-only exhaustive --no-config ./... > "../Test Report/v2_baseline_exhaustive.txt" 2>&1
```

---

### Step 1.4 — Baseline Summary

After running all three tools, your gap list should look like:


| Gap type                  | Source          | Action                                          |
| ------------------------- | --------------- | ----------------------------------------------- |
| Red block in HTML         | `go tool cover` | Add test for that `if/else` arm or error path   |
| "was never true/false"    | `gobco`         | Add test where that operand independently fails |
| "missing cases in switch" | `exhaustive`    | Add test that passes the missing enum value     |


---

## Phase 2 — Incremental Check (while writing tests)

Re-run individual tools as tests are added to confirm gaps are closing. No need to regenerate the full report for every test — spot-check the specific package you are working on:

```bash
# Quick statement check on one package
go test -short -covermode=count -coverprofile=tmp.out ./awsutil/...
go tool cover -func=tmp.out

# Quick condition check — one package at a time (gobco v1.3.4 limitation)
gobco ./awsutil; $null = $?

# Quick switch check on one package (via golangci-lint — standalone exhaustive is incompatible with Go 1.26.1)
golangci-lint run --enable-only exhaustive --no-config ./awsutil/...
```

---

## Phase 3 — Final Report (after all tests are written)

Repeat all steps from Phase 1 but save outputs with a `_final_` prefix. These are the artefacts that prove the ≥ 80% goal is met.

### Step 3.1 — Final Statement Coverage

**v1:**

```bash
go test -short -covermode=count -coverprofile="Test Report/v1_final_coverage.out" ./...
go tool cover -func="Test Report/v1_final_coverage.out"
go tool cover -html="Test Report/v1_final_coverage.out" -o "Test Report/v1_final_coverage.html"
```

**v2:**

```bash
cd v2
go test -short -covermode=count -coverprofile="../Test Report/v2_final_coverage.out" ./...
go tool cover -func="../Test Report/v2_final_coverage.out"
go tool cover -html="../Test Report/v2_final_coverage.out" -o "../Test Report/v2_final_coverage.html"
```

### Step 3.2 — Final Condition Coverage

```powershell
# v1 — one package per invocation, append to single file
gobco .         >  "Test Report/v1_final_gobco.txt" 2>&1; $null = $?
gobco ./awsutil >> "Test Report/v1_final_gobco.txt" 2>&1; $null = $?
gobco ./mock    >> "Test Report/v1_final_gobco.txt" 2>&1; $null = $?

# v2 — from v2/ directory
gobco .         >  "../Test Report/v2_final_gobco.txt" 2>&1; $null = $?
gobco ./awsutil >> "../Test Report/v2_final_gobco.txt" 2>&1; $null = $?
gobco ./mock    >> "../Test Report/v2_final_gobco.txt" 2>&1; $null = $?
```

### Step 3.3 — Final Switch Case Coverage

```bash
# v1
golangci-lint run --enable-only exhaustive --no-config ./... > "Test Report/v1_final_exhaustive.txt" 2>&1

# v2
cd v2
golangci-lint run --enable-only exhaustive --no-config ./... > "../Test Report/v2_final_exhaustive.txt" 2>&1
```

---

## Pass / Fail Criteria


| Check                            | Pass condition                          |
| -------------------------------- | --------------------------------------- |
| `go tool cover -func` total line | `total: (statements) ≥ 80.0%`           |
| `gobco` final line               | `Condition coverage: X/Y = ≥ 80.0%`     |
| `exhaustive` output              | Empty (zero lines = zero missing cases) |


If any check fails, look at the gap, add the missing test, and re-run only the failing tool.

---

## Troubleshooting


| Problem                                                        | Cause                                                           | Fix                                                                  |
| -------------------------------------------------------------- | --------------------------------------------------------------- | -------------------------------------------------------------------- |
| `gobco: command not found`                                        | Not installed or `$GOPATH/bin` not in PATH                                               | Run `go install github.com/rillig/gobco@latest`; add `$GOPATH/bin` to PATH (see Step 1) |
| `GetFileAttributesEx ...\.cursor: The system cannot find the path specified` | `gobco ./...` on Windows walks the file system and stumbles on the `.cursor` hidden directory | Never use `./...` with gobco — run one package at a time: `gobco .`, `gobco ./awsutil`, etc. |
| `panic: checking multiple packages doesn't work yet` | gobco v1.3.4 only accepts one package argument per invocation | Run gobco separately for each package and append output: `gobco . > out.txt`, `gobco ./awsutil >> out.txt` |
| PowerShell `NativeCommandError` block written into gobco output file | A test inside the package fails → gobco exits with status 1 → PowerShell captures its own error via `2>&1` | The condition coverage lines that follow the error block are still valid — use `; $null = $?` after the command to suppress the PowerShell noise |
| `golangci-lint: command not found`                                | Not installed or `$GOPATH/bin` not in PATH                                               | Run `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.11.3`; check PATH |
| `golangci-lint: unknown flag: --disable-all`                      | `--disable-all` was removed in golangci-lint v2                                          | Replace with `--enable-only <lintername>` (v2 syntax)                |
| `go test` fails with `[setup failed]`                             | Missing dependency in `go.mod`                                                           | Run `go mod tidy`                                                    |
| `exhaustive` reports a case you cannot test                       | Production `switch` uses `default` to swallow unhandled values                           | Add `// TODO(testability):` in test file, document the gap           |
| `go tool cover` shows < 80% but HTML looks fully green            | Running with `-coverpkg=./...` (cross-package denominator)                               | Run per-package to get accurate individual numbers                   |
| `http.DefaultTransport` mutation causes race in parallel tests    | Two sub-tests running `overrideDefaultTransport` simultaneously                          | Remove `t.Parallel()` from tests that mutate `http.DefaultTransport` |


---

## Test Report Directory Structure

```
Test Report/
├── v1_baseline_coverage.out      ← Phase 1: raw profile
├── v1_baseline_coverage.html     ← Phase 1: visual HTML
├── v1_baseline_gobco.txt         ← Phase 1: condition gaps
├── v1_baseline_exhaustive.txt    ← Phase 1: switch gaps
├── v2_baseline_coverage.out
├── v2_baseline_coverage.html
├── v2_baseline_gobco.txt
├── v2_baseline_exhaustive.txt
├── v1_final_coverage.out         ← Phase 3: raw profile
├── v1_final_coverage.html        ← Phase 3: visual HTML
├── v1_final_gobco.txt            ← Phase 3: condition coverage
├── v1_final_exhaustive.txt       ← Phase 3: switch coverage
├── v2_final_coverage.out
├── v2_final_coverage.html
├── v2_final_gobco.txt
├── v2_final_exhaustive.txt
└── COVERAGE_REPORT.md            ← summary document
```

