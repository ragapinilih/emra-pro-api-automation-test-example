# API test report: bookmark-service

Written by the api-test-report script. Do not edit.

**Result: FAILED**

| Total cases | Passed | Failed | Not run | Duration |
|---|---|---|---|---|
| 4 | 3 | 1 | 0 | 0.01 s |

## Results by rule

| Rule | Test cases | Result |
|---|---|---|
| BMK-C01 | TC-BMK-004 | passed |
| BMK-R01 | TC-BMK-001, TC-BMK-002 | failed |
| BMK-R02 | TC-BMK-003 | passed |

## Failures

### TC-BMK-002: Refuses a title of 51 characters

Covers BMK-R01

```
bookmarks_test.go:28: status = 201, want 400; body: {"id": "1", "url": "https://example.com/1797137686372368297", "title": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}
```
