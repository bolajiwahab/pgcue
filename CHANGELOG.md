## v0.2.0 (2026-12-28)

### Feat

- expand vacuum, replication, statistics, and storage diagnostics (#45)
- add lock contention and concurrency investigation checks (#29)

### Fix

- **deps**: update golang:1.27.5-alpine3.24 docker digest to 73ccbb5 (#30)
- **deps**: update go modules (#34)
- **docker**: update alpine docker tag to v3.25.1 (#43)
- **deps**: update go modules (#24)

## v0.1.0 (2026-12-15)

### Feat

- expand PostgreSQL investigation checks and catalogue docs (#26)
- add check for wal (#8)
- add check for storage (#7)
- add check for statements (#6)
- implement cli (#5)
- implement cli factory (#3)
- implement output (#2)
- implement catalogue loader (#1)

### Fix

- **docker**: update alpine docker tag to v3.25.0 (#25)

### Refactor

- simplify tests, coverage, and PostgreSQL dependency handling (#23)
- rename internal module (#4)
