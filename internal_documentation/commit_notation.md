# Arlo's Git notation

Write commits with `scripts/create-commit-message.sh <risk> <intention> "<message>"`, using the **full words** below.
The symbols are what appear in the log; they're for reading past commits.

```
<risk> <intention> <description>
```

| script arg | code | intention |
| - | - | - |
| `feature` | F | feature |
| `bug` | B | bugfix |
| `refactor` | r | refactoring |
| `test` | t | test-only |
| `environment` | e | development environment |
| `documentation` | d | documentation |

| script arg | code | risk |
| - | - | - |
| `completely_safe` | . | We are completely certain that it can't break production |
| `proven` | - | **Whole system** is verified with comprehensive (unit) testing, before and after this change |
| `single_item` | ! | **This behavior change** is verified with automated tests |
| `other` | @ | No verification |

`***` for probably-broken checkpoint

`e` (development environment) changes are always `.` — they can't possibly break production, regardless of how much testing was done.

## Examples

```
. d Update TODO
. t Add test for such-and-such
- r extract function
! F add custom date format scrubbers
```

