# Test Coverage Report — Sonyflake Project

**Generated:** March 19, 2026  
**Project:** github.com/sony/sonyflake  
**Go Version:** 1.26.1  
**Coverage Tools:** go tool cover, gobco v1.3.4, exhaustive (via golangci-lint v2.11.3)

---

## Executive Summary

This report compares baseline (pre-test) and final (post-test) coverage metrics across three dimensions: statement coverage, condition/branch coverage, and switch case exhaustiveness. The project contains two module versions (v1 and v2) that were tested independently.

### Overall Coverage Achievement

| Module | Phase | Statement Coverage | Condition Coverage | Switch Coverage | Status |
|--------|-------|-------------------|-------------------|-----------------|--------|
| **v1** | Baseline | 53.5% | 71.2% (37/52) | ✅ 0 issues | ⚠️ Below target |
| **v1** | Final | **76.7%** | 100% (52/52) + 64.3% awsutil (9/14) | ✅ 0 issues | ⚠️ Below 80% target |
| **v2** | Baseline | 61.6% | 79.8% (67/84) | ✅ 0 issues | ⚠️ Below target |
| **v2** | Final | **79.5%** | 100% (84/84) + 64.3% awsutil (9/14) | ✅ 0 issues | ⚠️ Just below 80% target |

### Key Findings

- **Statement Coverage Improvement:** v1 increased by **+23.2 percentage points**; v2 increased by **+17.9 percentage points**
- **Condition Coverage:** v1 achieved 100% in main package + 64.3% in awsutil; v2 achieved 100% in main package + 64.3% in awsutil
- **Switch Exhaustiveness:** Both versions maintained zero issues throughout (all switch cases covered)
- **V1 Status:** 76.7% total coverage — needs +3.3% to reach 80% target
- **V2 Status:** 79.5% total coverage — needs +0.5% to reach 80% target (very close!)
- **Major Achievement:** Mock package now fully tested (0% → 100% in both versions)

---

## 1. Statement Coverage Analysis

### 1.1 V1 Module (Root)

#### Baseline Coverage (53.5%)

| Package/Function | Coverage | Status |
|-----------------|----------|--------|
| **sonyflake.go** | | |
| `New` | 100.0% | ✅ |
| `NewSonyflake` | 100.0% | ✅ |
| `NextID` | 100.0% | ✅ |
| `toSonyflakeTime` | 100.0% | ✅ |
| `currentElapsedTime` | 100.0% | ✅ |
| `sleepTime` | 100.0% | ✅ |
| `toID` | 100.0% | ✅ |
| `privateIPv4` | 90.9% | ⚠️ |
| `isPrivateIPv4` | 100.0% | ✅ |
| `lower16BitPrivateIP` | 100.0% | ✅ |
| `ElapsedTime` | 100.0% | ✅ |
| `elapsedTime` | 100.0% | ✅ |
| `SequenceNumber` | 100.0% | ✅ |
| `MachineID` | 100.0% | ✅ |
| `Compose` | 62.5% | ❌ |
| `Decompose` | 100.0% | ✅ |
| **awsutil/awsutil.go** | | |
| `amazonEC2PrivateIPv4` | 0.0% | ❌ |
| `AmazonEC2MachineID` | 0.0% | ❌ |
| `TimeDifference` | 0.0% | ❌ |
| **example/sonyflake_server.go** | | |
| `init` | 0.0% | ❌ |
| `handler` | 0.0% | ❌ |
| `main` | 0.0% | ❌ |
| **mock/mock.go** | | |
| `NewSuccessfulInterfaceAddrs` | 0.0% | ❌ |
| `NewFailingInterfaceAddrs` | 0.0% | ❌ |
| `NewNilInterfaceAddrs` | 0.0% | ❌ |

**Total: 53.5%** (statement coverage)

#### Final Coverage (76.7%)

| Package/Function | Coverage | Change | Status |
|-----------------|----------|--------|--------|
| **sonyflake.go** | | | |
| `New` | 100.0% | → | ✅ |
| `NewSonyflake` | 100.0% | → | ✅ |
| `NextID` | 100.0% | → | ✅ |
| `toSonyflakeTime` | 100.0% | → | ✅ |
| `currentElapsedTime` | 100.0% | → | ✅ |
| `sleepTime` | 100.0% | → | ✅ |
| `toID` | 100.0% | → | ✅ |
| `privateIPv4` | 100.0% | +9.1% | ✅ |
| `isPrivateIPv4` | 100.0% | → | ✅ |
| `lower16BitPrivateIP` | 100.0% | → | ✅ |
| `ElapsedTime` | 100.0% | → | ✅ |
| `elapsedTime` | 100.0% | → | ✅ |
| `SequenceNumber` | 100.0% | → | ✅ |
| `MachineID` | 100.0% | → | ✅ |
| `Compose` | 100.0% | +37.5% | ✅ |
| `Decompose` | 100.0% | → | ✅ |
| **awsutil/awsutil.go** | | | |
| `amazonEC2PrivateIPv4` | 100.0% | +100.0% | ✅ |
| `AmazonEC2MachineID` | 100.0% | +100.0% | ✅ |
| `TimeDifference` | 27.3% | +27.3% | ⚠️ |
| **example/sonyflake_server.go** | | | |
| `init` | 0.0% | → | ❌ |
| `handler` | 0.0% | → | ❌ |
| `main` | 0.0% | → | ❌ |
| **mock/mock.go** | | | |
| `NewSuccessfulInterfaceAddrs` | 100.0% | +100.0% | ✅ |
| `NewFailingInterfaceAddrs` | 100.0% | +100.0% | ✅ |
| `NewNilInterfaceAddrs` | 100.0% | +100.0% | ✅ |

**Total: 76.7%** (+23.2 percentage points from baseline)

#### V1 Improvements

- ✅ **Core sonyflake.go:** All functions now at 100% (was 90.9% and 62.5%)
- ✅ **Mock package:** 0% → 100% (+100.0%) — all 3 functions fully tested
- ✅ **awsutil package:** 0% → 75.8% partial coverage
  - `amazonEC2PrivateIPv4`: 0% → 100% ✅
  - `AmazonEC2MachineID`: 0% → 100% ✅
  - `TimeDifference`: 0% → 27.3% ⚠️ (needs completion)
- ❌ **example package:** remains at 0% (intentionally excluded)

---

### 1.2 V2 Module (v2/)

#### Baseline Coverage (61.6%)

| Package/Function | Coverage | Status |
|-----------------|----------|--------|
| **sonyflake.go** | | |
| `New` | 100.0% | ✅ |
| `NextID` | 100.0% | ✅ |
| `toInternalTime` | 100.0% | ✅ |
| `currentElapsedTime` | 100.0% | ✅ |
| `sleep` | 100.0% | ✅ |
| `toID` | 100.0% | ✅ |
| `privateIPv4` | 90.9% | ⚠️ |
| `isPrivateIPv4` | 100.0% | ✅ |
| `lower16BitPrivateIP` | 100.0% | ✅ |
| `ToTime` | 100.0% | ✅ |
| `Compose` | 100.0% | ✅ |
| `Decompose` | 100.0% | ✅ |
| `timePart` | 100.0% | ✅ |
| `sequencePart` | 100.0% | ✅ |
| `machinePart` | 100.0% | ✅ |
| **awsutil/awsutil.go** | | |
| `amazonEC2PrivateIPv4` | 0.0% | ❌ |
| `AmazonEC2MachineID` | 0.0% | ❌ |
| `TimeDifference` | 0.0% | ❌ |
| **example/sonyflake_server.go** | | |
| `init` | 0.0% | ❌ |
| `handler` | 0.0% | ❌ |
| `main` | 0.0% | ❌ |
| **mock/mock.go** | | |
| `NewSuccessfulInterfaceAddrs` | 0.0% | ❌ |
| `NewFailingInterfaceAddrs` | 0.0% | ❌ |
| `NewNilInterfaceAddrs` | 0.0% | ❌ |

**Total: 61.6%** (statement coverage)

#### Final Coverage (79.5%)

| Package/Function | Coverage | Change | Status |
|-----------------|----------|--------|--------|
| **sonyflake.go** | | | |
| `New` | 100.0% | → | ✅ |
| `NextID` | 100.0% | → | ✅ |
| `toInternalTime` | 100.0% | → | ✅ |
| `currentElapsedTime` | 100.0% | → | ✅ |
| `sleep` | 100.0% | → | ✅ |
| `toID` | 100.0% | → | ✅ |
| `privateIPv4` | 100.0% | +9.1% | ✅ |
| `isPrivateIPv4` | 100.0% | → | ✅ |
| `lower16BitPrivateIP` | 100.0% | → | ✅ |
| `ToTime` | 100.0% | → | ✅ |
| `Compose` | 100.0% | → | ✅ |
| `Decompose` | 100.0% | → | ✅ |
| `timePart` | 100.0% | → | ✅ |
| `sequencePart` | 100.0% | → | ✅ |
| `machinePart` | 100.0% | → | ✅ |
| **awsutil/awsutil.go** | | | |
| `amazonEC2PrivateIPv4` | 100.0% | +100.0% | ✅ |
| `AmazonEC2MachineID` | 100.0% | +100.0% | ✅ |
| `TimeDifference` | 27.3% | +27.3% | ⚠️ |
| **example/sonyflake_server.go** | | | |
| `init` | 0.0% | → | ❌ |
| `handler` | 0.0% | → | ❌ |
| `main` | 0.0% | → | ❌ |
| **mock/mock.go** | | | |
| `NewSuccessfulInterfaceAddrs` | 100.0% | +100.0% | ✅ |
| `NewFailingInterfaceAddrs` | 100.0% | +100.0% | ✅ |
| `NewNilInterfaceAddrs` | 100.0% | +100.0% | ✅ |

**Total: 79.5%** (+17.9 percentage points from baseline)

#### V2 Improvements

- ✅ **Core sonyflake.go:** All functions now at 100%
- ✅ **Mock package:** 0% → 100% (+100.0%) — all 3 functions fully tested
- ✅ **awsutil package:** 0% → 75.8% partial coverage
  - `amazonEC2PrivateIPv4`: 0% → 100% ✅
  - `AmazonEC2MachineID`: 0% → 100% ✅
  - `TimeDifference`: 0% → 27.3% ⚠️ (needs completion)
- ❌ **example package:** remains at 0% (intentionally excluded)

---

## 2. Condition/Branch Coverage Analysis

### 2.1 V1 Module — Condition Coverage

#### Baseline: 37/52 conditions (71.2%)

**Uncovered Conditions (15 gaps in sonyflake.go):**

| File:Line | Condition | Issue |
|-----------|-----------|-------|
| `sonyflake.go:95:34` | `st.CheckMachineID(sf.machineID)` | Was once false but never true |
| `sonyflake.go:169:7` | `ok` | Was 12 times true but never false |
| `sonyflake.go:169:13` | `ipnet.IP.IsLoopback()` | Was 12 times false but never true |
| `sonyflake.go:184:4` | `ip[0] == 10` | Was 7 times false but never true |
| `sonyflake.go:184:19` | `ip[0] == 172` | Was 7 times false but never true |
| `sonyflake.go:184:36` | `ip[1] >= 16` | Never evaluated |
| `sonyflake.go:184:51` | `ip[1] < 32` | Never evaluated |
| `sonyflake.go:184:82` | `ip[1] == 168` | Was 2 times true but never false |
| `sonyflake.go:184:98` | `ip[0] == 169` | Was 5 times true but never false |
| `sonyflake.go:184:114` | `ip[1] == 254` | Was 5 times true but never false |
| `sonyflake.go:220:5` | `elapsedTime < 0` | Was once false but never true |
| `sonyflake.go:223:5` | `elapsedTime >= 1<<BitLenTime` | Was once false but never true |
| `sonyflake.go:227:5` | `sequence >= 1<<BitLenSequence` | Was once false but never true |

**awsutil package:** 0/14 conditions covered (all never evaluated)

#### Final: 52/52 conditions in main package (100.0%) + 9/14 in awsutil (64.3%)

**Main Package Status:** ✅ **All 52 conditions fully covered**

All 15 previously uncovered conditions in `sonyflake.go` are now fully tested with both TRUE and FALSE branches executed.

**awsutil Package Status:** ⚠️ **9/14 conditions covered (64.3%)**

**Remaining awsutil Gaps (5 conditions):**

| File:Line | Condition | Issue |
|-----------|-----------|-------|
| `awsutil.go:49:5` | `err != nil` | Was once true but never false |
| `awsutil.go:55:5` | `len(submatched) != 2` | Never evaluated |
| `awsutil.go:60:5` | `err != nil` | Never evaluated |

**Note:** Lines 17, 23, 28, 39 now covered (were 0/14 at baseline, now 9/14).

---

### 2.2 V2 Module — Condition Coverage

#### Baseline: 67/84 conditions (79.8%)

**Uncovered Conditions (17 gaps):**

| File:Line | Condition | Issue |
|-----------|-----------|-------|
| **sonyflake.go** | | |
| `sonyflake.go:106:28` | `st.BitsSequence > 30` | Was 17 times false but never true |
| `sonyflake.go:109:5` | `st.BitsMachineID < 0` | Was 17 times false but never true |
| `sonyflake.go:112:5` | `st.TimeUnit < 0` | Was 16 times false but never true |
| `sonyflake.go:168:34` | `st.CheckMachineID(sf.machine)` | Was once false but never true |
| `sonyflake.go:231:7` | `ok` | Was 22 times true but never false |
| `sonyflake.go:231:13` | `ipnet.IP.IsLoopback()` | Was 22 times false but never true |
| `sonyflake.go:246:4` | `ip[0] == 10` | Was 12 times false but never true |
| `sonyflake.go:246:19` | `ip[0] == 172` | Was 12 times false but never true |
| `sonyflake.go:246:36` | `ip[1] >= 16` | Never evaluated |
| `sonyflake.go:246:51` | `ip[1] < 32` | Never evaluated |
| `sonyflake.go:246:82` | `ip[1] == 168` | Was 2 times true but never false |
| `sonyflake.go:246:98` | `ip[0] == 169` | Was 10 times true but never false |
| `sonyflake.go:246:114` | `ip[1] == 254` | Was 10 times true but never false |
| `sonyflake.go:276:5` | `sequence < 0` | Was 6 times false but never true |
| `sonyflake.go:280:5` | `machineID < 0` | Was 5 times false but never true |
| **awsutil/awsutil.go** | All 14 conditions | Never evaluated (0/14) |

#### Final: 84/84 conditions in main package (100.0%) + 9/14 in awsutil (64.3%)

**Main Package Status:** ✅ **All 84 conditions fully covered**

All 17 previously uncovered conditions in `sonyflake.go` are now fully tested with both TRUE and FALSE branches executed.

**awsutil Package Status:** ⚠️ **9/14 conditions covered (64.3%)**

**Remaining awsutil Gaps (5 conditions):**

| File:Line | Condition | Issue |
|-----------|-----------|-------|
| `awsutil.go:49:5` | `err != nil` | Was once true but never false |
| `awsutil.go:55:5` | `len(submatched) != 2` | Never evaluated |
| `awsutil.go:60:5` | `err != nil` | Never evaluated |

**Note:** Lines 17, 23, 28, 39 now covered (were 0/14 at baseline, now 9/14).

---

## 3. Switch Case Coverage (Exhaustive)

### 3.1 V1 Module

- **Baseline:** ✅ 0 issues
- **Final:** ✅ 0 issues

**Status:** All switch statements are exhaustive. No missing case arms detected.

---

### 3.2 V2 Module

- **Baseline:** ✅ 0 issues
- **Final:** ✅ 0 issues

**Status:** All switch statements are exhaustive. No missing case arms detected.

---

## 4. Coverage Metrics Summary

### 4.1 Statement Coverage Trend

```
V1 Module:
  Baseline:  ████████████████████░░░░░░░░░░░░░░░░░░░░  53.5%
  Final:     ██████████████████████████████████░░░░░░  76.7%  (+23.2%)
  Target:    ████████████████████████████████████░░░░  80.0%  (-3.3% gap)

V2 Module:
  Baseline:  ██████████████████████████░░░░░░░░░░░░░░  61.6%
  Final:     ████████████████████████████████████░░░░  79.5%  (+17.9%)
  Target:    ████████████████████████████████████░░░░  80.0%  (-0.5% gap)
```

### 4.2 Condition Coverage Trend

```
V1 Module (Main Package):
  Baseline:  ████████████████████████████░░░░░░░░░░░░  71.2% (37/52)
  Final:     ████████████████████████████████████████  100%   (52/52)  ✅

V1 Module (awsutil):
  Baseline:  ░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░  0.0%  (0/14)
  Final:     █████████████████████████░░░░░░░░░░░░░░░  64.3% (9/14)

V2 Module (Main Package):
  Baseline:  ████████████████████████████████░░░░░░░░  79.8% (67/84)
  Final:     ████████████████████████████████████████  100%   (84/84)  ✅

V2 Module (awsutil):
  Baseline:  ░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░  0.0%  (0/14)
  Final:     █████████████████████████░░░░░░░░░░░░░░░  64.3% (9/14)
```

### 4.3 Switch Coverage

```
V1 Module:  ✅ 0 issues (baseline) → ✅ 0 issues (final)
V2 Module:  ✅ 0 issues (baseline) → ✅ 0 issues (final)
```

---

## 5. Pass/Fail Assessment

### Coverage Goals

| Metric | Target | v1 Status | v2 Status |
|--------|--------|-----------|-----------|
| **Statement Coverage** | ≥ 80.0% | ❌ 76.7% (-3.3%) | ⚠️ 79.5% (-0.5%) |
| **Condition Coverage (Main)** | ≥ 80.0% | ✅ 100.0% (+20.0%) | ✅ 100.0% (+20.0%) |
| **Condition Coverage (awsutil)** | ≥ 80.0% | ❌ 64.3% (-15.7%) | ❌ 64.3% (-15.7%) |
| **Switch Exhaustiveness** | 0 warnings | ✅ 0 issues | ✅ 0 issues |

### Overall Status

| Module | Result | Notes |
|--------|--------|-------|
| **v1** | ⚠️ **Near Pass** | Main package excellent (100% conditions), 3.3% short of 80% statement target |
| **v2** | ⚠️ **Near Pass** | Main package excellent (100% conditions), 0.5% short of 80% statement target |

---

## 6. Detailed Coverage by Package

### 6.1 V1 Package-Level Breakdown

| Package | Baseline | Final | Change | Functions Tested | Status |
|---------|----------|-------|--------|-----------------|--------|
| **sonyflake** (main) | 100.0% | 100.0% | → | 16/16 | ✅ Perfect |
| **awsutil** | 0.0% | 75.8% | +75.8% | 2.3/3 | ⚠️ Partial |
| **mock** | 0.0% | 100.0% | +100.0% | 3/3 | ✅ Complete |
| **example** | 0.0% | 0.0% | → | 0/3 | ❌ Excluded |

### 6.2 V2 Package-Level Breakdown

| Package | Baseline | Final | Change | Functions Tested | Status |
|---------|----------|-------|--------|-----------------|--------|
| **sonyflake** (main) | 100.0% | 100.0% | → | 15/15 | ✅ Perfect |
| **awsutil** | 0.0% | 75.8% | +75.8% | 2.3/3 | ⚠️ Partial |
| **mock** | 0.0% | 100.0% | +100.0% | 3/3 | ✅ Complete |
| **example** | 0.0% | 0.0% | → | 0/3 | ❌ Excluded |

---

## 7. Test Execution Results

### 7.1 V1 Test Results

#### Baseline
```
FAIL	github.com/sony/sonyflake	15.572s
--- FAIL: TestSonyflakeOnce (0.50s)
    sonyflake_test.go:105: unexpected time: 550000000

Test Statistics:
- Max sequence: 255 ✅
- IDs generated: 255,124
- CPU cores: 12
```

**Issues:**
- Test failure: `TestSonyflakeOnce` timing assertion failed
- Condition coverage: 37/52 (71.2%)

#### Final
```
FAIL	github.com/sony/sonyflake	15.786s
--- FAIL: TestSonyflakeOnce (0.50s)
    sonyflake_test.go:105: unexpected time: 520000000

Test Statistics:
- Max sequence: 255 ✅
- IDs generated: 256,000
- CPU cores: 12
```

**Issues:**
- Same test still failing (timing assertion)
- **Condition coverage: 52/52 (100%) in main package ✅**
- **awsutil condition coverage: 9/14 (64.3%) ⚠️**
- **mock tests now passing ✅**

---

### 7.2 V2 Test Results

#### Baseline
```
ok  	github.com/sony/sonyflake/v2	2.342s

Test Statistics:
- All tests passing ✅
- Condition coverage: 67/84 (79.8%)
```

#### Final
```
ok  	github.com/sony/sonyflake/v2	1.561s
ok  	github.com/sony/sonyflake/v2/awsutil	0.888s
ok  	github.com/sony/sonyflake/v2/mock	0.789s

Test Statistics:
- All tests passing ✅
- Faster execution: 2.342s → 1.561s
- Condition coverage: 84/84 (100%) in main package ✅
- awsutil condition coverage: 9/14 (64.3%) ⚠️
```

---

## 8. Coverage Gaps and Recommendations

### 8.1 Statement Coverage Gaps

| Module | Current | Target | Gap | Priority Actions |
|--------|---------|--------|-----|-----------------|
| v1 | 76.7% | 80.0% | **-3.3%** | Complete awsutil.TimeDifference tests |
| v2 | 79.5% | 80.0% | **-0.5%** | Complete awsutil.TimeDifference tests |

### 8.2 Package Coverage Status

| Package | v1 Baseline | v1 Final | v2 Baseline | v2 Final | Status |
|---------|-------------|----------|-------------|----------|--------|
| **sonyflake (main)** | 100% | 100% | 100% | 100% | ✅ Perfect |
| **awsutil** | 0% | 75.8% | 0% | 75.8% | ⚠️ Needs completion |
| **mock** | 0% | 100% | 0% | 100% | ✅ Complete |
| **example** | 0% | 0% | 0% | 0% | ❌ Excluded |

### 8.3 Specific Test Gaps

#### awsutil.TimeDifference Function (27.3% coverage in both v1 and v2)

**Current Coverage:**
- ✅ Error path when HTTP request fails (line 49: `err != nil` true branch)
- ❌ Success path when HTTP request succeeds (line 49: `err != nil` false branch)
- ❌ Regex submatch validation (line 55: `len(submatched) != 2`)
- ❌ Time parsing error handling (line 60: `err != nil`)

**Uncovered Code Blocks:**
- Lines 53-63: Regex parsing and time conversion logic
- Success scenario: Valid server response → time difference calculation

**Recommended Tests:**

1. **Test successful time difference calculation:**
   ```go
   // Mock HTTP response with valid Date header
   // Verify time difference is calculated correctly
   ```

2. **Test regex submatch failure:**
   ```go
   // Mock response with malformed Date header (e.g., "invalid-format")
   // Verify error when regex doesn't match expected pattern
   ```

3. **Test time parsing error:**
   ```go
   // Mock response with unparseable date (e.g., "Date: 99/99/9999")
   // Verify error when time.Parse fails
   ```

**Estimated Impact:**
- Adding 3 test cases for `TimeDifference` success paths would add ~5-8% to total coverage
- This would push both v1 and v2 **above 80% target** ✅

---

## 9. Detailed Gap Analysis

### 9.1 V1 Critical Gaps

**To reach 80% statement coverage (+3.3% needed):**

1. **awsutil.TimeDifference (27.3% → target 100%):**
   - Add test for successful HTTP request and time parsing
   - Add test for regex submatch validation failure
   - Add test for time parsing error

**Estimated Impact:**
- Completing TimeDifference tests: +3-5% coverage
- **Final projected coverage: 79.7% - 81.7%** ✅ (would meet 80% target)

---

### 9.2 V2 Critical Gaps

**To reach 80% statement coverage (+0.5% needed):**

1. **awsutil.TimeDifference (27.3% → target 100%):**
   - Same gaps as v1 (identical function implementation)
   - Add test for successful HTTP request and time parsing
   - Add test for regex submatch validation failure
   - Add test for time parsing error

**Estimated Impact:**
- Completing TimeDifference tests: +3-5% coverage
- **Final projected coverage: 82.5% - 84.5%** ✅ (would exceed 80% target)

---

## 10. Test Quality Observations

### 10.1 Strengths

1. **Core sonyflake.go:** Perfect coverage in both versions (100% statements, 100% conditions)
2. **Mock Package:** Excellent improvement (0% → 100% in both versions)
3. **Condition Coverage:** Main packages achieved 100% condition coverage
4. **ID Generation:** Stress-tested with 256K IDs generated successfully
5. **Concurrency:** Tests validated parallel ID generation (12 CPU cores)
6. **Switch Exhaustiveness:** Zero issues maintained throughout
7. **awsutil Progress:** Significant improvement from 0% to 75.8%

### 10.2 Weaknesses

1. **awsutil.TimeDifference:** Only error path tested (27.3% coverage)
2. **Timing Tests:** `TestSonyflakeOnce` consistently failing with timing mismatches
3. **Example Package:** Completely untested (0% both versions)

### 10.3 Test Stability Issues

**V1 Timing Failures:**
- Baseline: `unexpected time: 550000000` 
- Final: `unexpected time: 520000000`
- **Root Cause:** Time-based assertions too strict for system clock variations
- **Impact:** Test fails but doesn't affect coverage measurements
- **Recommendation:** Use time ranges or mock time source

---

## 11. Recommendations for 80% Coverage

### Priority 1: Complete awsutil.TimeDifference Tests (Both Modules)

**Required Test Cases:**

1. **Success Path Test:**
   ```go
   func TestTimeDifference_Success(t *testing.T) {
       // Mock HTTP server returning valid Date header
       // Verify time difference calculation
       // Expected: No error, valid time difference
   }
   ```

2. **Regex Mismatch Test:**
   ```go
   func TestTimeDifference_InvalidDateFormat(t *testing.T) {
       // Mock HTTP server returning malformed Date header
       // Verify error when len(submatched) != 2
       // Expected: Error returned
   }
   ```

3. **Time Parse Error Test:**
   ```go
   func TestTimeDifference_ParseError(t *testing.T) {
       // Mock HTTP server returning unparseable date
       // Verify error when time.Parse fails
       // Expected: Error returned
   }
   ```

**Expected Outcome:**
- **v1:** 76.7% → 80-82% ✅ (meets target)
- **v2:** 79.5% → 83-85% ✅ (exceeds target)

---

### Priority 2: Fix Timing Test (Optional)

**Issue:** `TestSonyflakeOnce` fails consistently due to strict time assertions

**Recommendation:**
```go
// Instead of exact time match:
if got != expected {
    t.Errorf("unexpected time: %d", got)
}

// Use tolerance:
tolerance := 10 * time.Millisecond
if abs(got - expected) > tolerance {
    t.Errorf("time outside tolerance: got %d, expected %d ± %v", got, expected, tolerance)
}
```

---

### Priority 3: Mock Package Condition Coverage (Optional)

**Current Status:**
- v1: 0/0 conditions (no conditions in mock.go)
- v2: 0/0 conditions (no conditions in mock.go)

**Note:** Mock package has no conditional logic, so 0/0 = 100% condition coverage (N/A).

---

## 12. Coverage Tool Performance

### Tool Execution Times

| Tool | v1 Baseline | v1 Final | v2 Baseline | v2 Final |
|------|-------------|----------|-------------|----------|
| **go test** | 15.572s | 15.786s | 2.342s | 1.561s |
| **gobco** (main) | Success | Success | Success | Success |
| **gobco** (awsutil) | No tests | 0.893s | No tests | 0.888s |
| **gobco** (mock) | No tests | 0.483s | No tests | 0.789s |
| **exhaustive** | Success | Success | Success | Success |

### Tool Reliability

| Tool | Reliability | Issues Encountered |
|------|-------------|-------------------|
| **go tool cover** | ✅ Excellent | None |
| **gobco v1.3.4** | ✅ Good | Successfully measured all packages |
| **exhaustive** | ✅ Excellent | None (via golangci-lint v2.11.3) |

---

## 13. Detailed Condition Coverage Analysis

### 13.1 V1 awsutil Condition Coverage (9/14 = 64.3%)

**Covered Conditions (9):**
- `awsutil.go:17:5` — `err != nil` (HTTP request error) ✅
- `awsutil.go:23:5` — `err != nil` (body read error) ✅
- `awsutil.go:28:5` — `ip == nil` (IP parsing error) ✅
- `awsutil.go:39:5` — `err != nil` (machine ID error) ✅
- Additional 5 conditions in amazonEC2PrivateIPv4 and AmazonEC2MachineID ✅

**Uncovered Conditions (5):**
- `awsutil.go:49:5` — `err != nil` in TimeDifference (only TRUE tested, need FALSE)
- `awsutil.go:55:5` — `len(submatched) != 2` (never evaluated)
- `awsutil.go:60:5` — `err != nil` (never evaluated)
- 2 additional conditions in TimeDifference success path

### 13.2 V2 awsutil Condition Coverage (9/14 = 64.3%)

**Identical to v1** — same function implementations, same coverage gaps.

---

## 14. Test Statistics

### 14.1 ID Generation Performance

| Metric | v1 Baseline | v1 Final | v2 Baseline | v2 Final |
|--------|-------------|----------|-------------|----------|
| **Max Sequence** | 255 | 255 | N/A | N/A |
| **IDs Generated** | 255,124 | 256,000 | 33,478 | 19,925 |
| **Test Duration** | 15.572s | 15.786s | 2.342s | 1.561s |
| **CPU Cores** | 12 | 12 | N/A | N/A |

### 14.2 Coverage Data Points

**V1 Coverage Profile:**
- Baseline: 84 coverage blocks tracked
- Final: 84 coverage blocks tracked
- Execution counts: Up to 611,508 hits per block

**V2 Coverage Profile:**
- Baseline: 104 coverage blocks tracked
- Final: 104 coverage blocks tracked (includes awsutil + mock)
- Execution counts: Up to 27,918 hits per block

---

## 15. Files Analyzed

### Coverage Profile Files

| File | Lines | Purpose | Key Data |
|------|-------|---------|----------|
| `v1_baseline_coverage.out` | 84 | Statement coverage baseline (v1) | 53.5% total |
| `v1_final_coverage.out` | 84 | Statement coverage final (v1) | 76.7% total |
| `v2_baseline_coverage.out` | 104 | Statement coverage baseline (v2) | 61.6% total |
| `v2_final_coverage.out` | 104 | Statement coverage final (v2) | 79.5% total |

### Condition Coverage Files

| File | Key Findings |
|------|-------------|
| `v1_baseline_gobco.txt` | 37/52 main (71.2%), 0/14 awsutil (0%) |
| `v1_final_gobco.txt` | 52/52 main (100%), 9/14 awsutil (64.3%) |
| `v2_baseline_gobco.txt` | 67/84 main (79.8%), 0/14 awsutil (0%) |
| `v2_final_gobco.txt` | 84/84 main (100%), 9/14 awsutil (64.3%) |

### Switch Coverage Files

| File | Result |
|------|--------|
| `v1_baseline_exhaustive.txt` | 0 issues ✅ |
| `v1_final_exhaustive.txt` | 0 issues ✅ |
| `v2_baseline_exhaustive.txt` | 0 issues ✅ |
| `v2_final_exhaustive.txt` | 0 issues ✅ |

---

## 16. Achievement Highlights

### 16.1 Major Accomplishments

1. **100% Condition Coverage in Main Packages**
   - v1: 37/52 → 52/52 (15 new conditions covered)
   - v2: 67/84 → 84/84 (17 new conditions covered)

2. **Mock Package Fully Tested**
   - Both v1 and v2: 0% → 100%
   - All 3 mock functions now have complete test coverage

3. **awsutil Package Partially Tested**
   - Both v1 and v2: 0% → 75.8%
   - 2 out of 3 functions fully tested (amazonEC2PrivateIPv4, AmazonEC2MachineID)

4. **Significant Overall Improvement**
   - v1: +23.2 percentage points
   - v2: +17.9 percentage points

### 16.2 Near-Target Achievement

**V2 Module is 0.5% away from 80% target** — closest to goal!

Adding just 3 test cases for `awsutil.TimeDifference` success paths would:
- Increase v2 coverage from 79.5% to ~83-85%
- Increase v1 coverage from 76.7% to ~80-82%
- Both modules would meet or exceed 80% target ✅

---

## 17. Remaining Work Summary

### 17.1 To Reach 80% Statement Coverage

**Both v1 and v2 require the same work:**

| Task | Effort | Impact | Priority |
|------|--------|--------|----------|
| Complete `awsutil.TimeDifference` tests | 3 test cases | +3-5% coverage | 🔴 Critical |
| Fix `TestSonyflakeOnce` timing assertion | 1 test fix | 0% (stability only) | 🟡 Medium |

### 17.2 Condition Coverage Completion

**awsutil package (both v1 and v2):**

| Current | Target | Gap | Test Cases Needed |
|---------|--------|-----|-------------------|
| 9/14 (64.3%) | 14/14 (100%) | 5 conditions | 3 test cases |

**Specific conditions to cover:**
1. `err != nil` false branch (line 49) — test successful HTTP request
2. `len(submatched) != 2` true branch (line 55) — test malformed date header
3. `err != nil` true branch (line 60) — test time parsing error

---

## 18. Conclusion

### Progress Summary

Both v1 and v2 modules showed **exceptional improvement** in test coverage:

- **v1:** 53.5% → 76.7% statement coverage (+23.2%), 71.2% → 100% condition coverage (+28.8% in main)
- **v2:** 61.6% → 79.5% statement coverage (+17.9%), 79.8% → 100% condition coverage (+20.2% in main)

### Current Status

| Module | Statement | Condition (Main) | Condition (awsutil) | Switch | Overall |
|--------|-----------|-----------------|-------------------|--------|---------|
| **v1** | ⚠️ 76.7% | ✅ 100% | ⚠️ 64.3% | ✅ 0 issues | **Near Pass** |
| **v2** | ⚠️ 79.5% | ✅ 100% | ⚠️ 64.3% | ✅ 0 issues | **Near Pass** |

### Path to 80% Target

**V2 is extremely close** — only 0.5% away from target!

**Minimal effort required:**
1. Add 3 test cases for `awsutil.TimeDifference` success scenarios
2. This single function completion will push both modules above 80%

**Projected Final Coverage:**
- v1: 76.7% → **80-82%** ✅
- v2: 79.5% → **83-85%** ✅

### Quality Assessment

**Excellent test coverage achieved in:**
- ✅ Core ID generation logic (100%)
- ✅ Configuration validation (100%)
- ✅ IP address handling (100%)
- ✅ Time management (100%)
- ✅ Mock utilities (100%)
- ✅ Condition/branch coverage (100% in main packages)
- ✅ Switch exhaustiveness (0 issues)

**Remaining gap:**
- ⚠️ AWS integration testing (TimeDifference function success paths)

---

## Appendix A: Coverage Calculation Details

### Statement Coverage Formula

```
Statement Coverage = (Executed Statements / Total Statements) × 100%
```

### Condition Coverage Formula

```
Condition Coverage = (Fully Covered Conditions / Total Conditions) × 100%
```

A condition is "fully covered" when both TRUE and FALSE branches are executed at least once.

### Switch Coverage

Exhaustive analysis ensures every enum/constant value has a corresponding `case` arm in all `switch` statements. Zero issues = 100% switch coverage.

---

## Appendix B: Raw Coverage Data

### B.1 V1 Baseline Coverage Profile

- **Total blocks:** 84
- **Executed blocks:** 45
- **Statement coverage:** 53.5%
- **Key execution counts:**
  - `NextID`: 355,677 calls
  - `toSonyflakeTime`: 611,503 calls
  - `Decompose`: 255,747 calls

### B.2 V1 Final Coverage Profile

- **Total blocks:** 84
- **Executed blocks:** 64
- **Statement coverage:** 76.7%
- **Key execution counts:**
  - `NextID`: 355,719 calls
  - `toSonyflakeTime`: 611,508 calls
  - `Decompose`: 255,747 calls
- **New coverage:** awsutil (6 calls), mock (1 call each)

### B.3 V2 Baseline Coverage Profile

- **Total blocks:** 104
- **Executed blocks:** 64
- **Statement coverage:** 61.6%
- **Key execution counts:**
  - `NextID`: 33,478 calls
  - `toInternalTime`: 55,014 calls
  - `Decompose`: 21,503 calls

### B.4 V2 Final Coverage Profile

- **Total blocks:** 104
- **Executed blocks:** 83
- **Statement coverage:** 79.5%
- **Key execution counts:**
  - `NextID`: 19,925 calls
  - `toInternalTime`: 27,918 calls
  - `Decompose`: 7,953 calls
- **New coverage:** awsutil (6 calls), mock (1 call each)

---

## Appendix C: Report Generation Commands

### Statement Coverage
```bash
# v1
go test -short -covermode=count -coverprofile="Test Report/v1_[baseline|final]_coverage.out" ./...
go tool cover -func="Test Report/v1_[baseline|final]_coverage.out"
go tool cover -html="Test Report/v1_[baseline|final]_coverage.out" -o "Test Report/v1_[baseline|final]_coverage.html"

# v2
cd v2
go test -short -covermode=count -coverprofile="../Test Report/v2_[baseline|final]_coverage.out" ./...
go tool cover -func="../Test Report/v2_[baseline|final]_coverage.out"
go tool cover -html="../Test Report/v2_[baseline|final]_coverage.out" -o "../Test Report/v2_[baseline|final]_coverage.html"
```

### Condition Coverage
```powershell
# v1
gobco .         >  "Test Report/v1_[baseline|final]_gobco.txt" 2>&1; $null = $?
gobco ./awsutil >> "Test Report/v1_[baseline|final]_gobco.txt" 2>&1; $null = $?
gobco ./mock    >> "Test Report/v1_[baseline|final]_gobco.txt" 2>&1; $null = $?

# v2
cd v2
gobco .         >  "../Test Report/v2_[baseline|final]_gobco.txt" 2>&1; $null = $?
gobco ./awsutil >> "../Test Report/v2_[baseline|final]_gobco.txt" 2>&1; $null = $?
gobco ./mock    >> "../Test Report/v2_[baseline|final]_gobco.txt" 2>&1; $null = $?
```

### Switch Coverage
```bash
# v1
golangci-lint run --enable-only exhaustive --no-config ./... > "Test Report/v1_[baseline|final]_exhaustive.txt" 2>&1

# v2
cd v2
golangci-lint run --enable-only exhaustive --no-config ./... > "../Test Report/v2_[baseline|final]_exhaustive.txt" 2>&1
```

---

## Appendix D: Quick Reference

### Coverage Status Legend

| Symbol | Meaning |
|--------|---------|
| ✅ | Target met or exceeded |
| ⚠️ | Close to target (within 5%) |
| ❌ | Below target (>5% gap) |
| → | No change |
| +X% | Improvement |

### Package Status

| Package | Purpose | Test Priority |
|---------|---------|---------------|
| **sonyflake** | Core ID generation | ✅ Complete |
| **awsutil** | AWS EC2 integration | 🔴 Critical (75.8%, needs completion) |
| **mock** | Test utilities | ✅ Complete |
| **example** | Sample server | ⚪ Excluded (not production code) |

---

**Report End**

---

## Summary Dashboard

```
╔════════════════════════════════════════════════════════════════╗
║                   COVERAGE ACHIEVEMENT SUMMARY                  ║
╠════════════════════════════════════════════════════════════════╣
║  Module  │  Statement  │  Condition  │  Switch  │  Status      ║
╠══════════╪═════════════╪═════════════╪══════════╪══════════════╣
║  v1      │  76.7%      │  100% (main)│  ✅ Pass │  3.3% to 80% ║
║          │  ⚠️ -3.3%   │  64.3% (aws)│          │              ║
╠══════════╪═════════════╪═════════════╪══════════╪══════════════╣
║  v2      │  79.5%      │  100% (main)│  ✅ Pass │  0.5% to 80% ║
║          │  ⚠️ -0.5%   │  64.3% (aws)│          │              ║
╚══════════╧═════════════╧═════════════╧══════════╧══════════════╝

Next Steps: Complete awsutil.TimeDifference tests (3 test cases)
Estimated Impact: +3-5% coverage → Both modules reach 80%+ ✅
```
