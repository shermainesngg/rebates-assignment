# Staff Drink Rebate System
A CLI that loads a staff-pass to rebate mapping from CSV and processes drink rebate claims, enforcing one claim per staff member per calendar day.

### Running

Requires Go (1.23+)

Run the CLI:
```bash
go run ./cmd/rebate
```
Then type commands at the `>` prompt:
```
lookup <staff_pass_id>          # print a staff member's record 
claim <staff_pass_id> <price>   # process a drink claim
exit                            # quit 
```

Example:
```
> lookup STAFF_H123804820G
pass=STAFF_H123804820G team=BASS rebate=12.50 created=2021-06-15T23:59:59+08:00
> claim STAFF_H123804820G 5.00
OK: claim recorded for STAFF_H123804820G (price 5.00, rebate 12.50)
```

### Running the tests

```bash
go test ./...            # run all tests (e.g: go test -v -run TestParse ./internal/rebate/)
go test -v ./...         # verbose: list each test 
go test -cover ./...     # with coverage
```

### Architecture
Separate the concerns into layers: 
- **CLI** (`cmd/rebate/main.go`) - reads stdin, parses commands, prints results.
- **Service** (`internal/rebate/rebate.go`) - the Lookup and Claim functions, takes data in and returns a result.
- **Store** (`internal/rebate/rebate.go`) - in-memory state: a `staff` map
  (read-only, loaded from the CSV, keyed by pass ID for fast lookup) and a
  `lastClaim` map (claim history, built up at runtime).
- **Loader** (`internal/rebate/loader.go`) - parses the CSV into staff records.

Data Flow:
1. Once at startup: load the CSV once -> build the store -> build the service.
2. Then loop: read a line -> parse -> call service (Lookup/Claim), print the result.

### Operations
- Lookup(passID) - returns the staff record, plus a bool for found/not found.
- Claim(passID, price, now) - runs the claim rules in order:
  a. Pass ID doesn't exist -> ClaimUnknownStaff
  b. Already claimed today (lastClaim vs now, same calendar day) -> ClaimAlreadyClaimedToday
  c. Price exceeds their rebate -> ClaimExceedsRebate (records nothing, so they can retry with a cheaper drink)
  d. Otherwise -> record in lastClaim -> ClaimSuccess

### Design Decisions
- **Money stored as integer cents** (`Money int64`) - avoids floating-point rounding errors with currency.
- **Claim outcomes are a status enum, not Go errors** - "already claimed" and "unknown staff" are expected results, not failures.
- **CSV parsed by header name, not column position** 

### Assumptions
The instructions gives a price at claim time but never defines how it relates to `rebate_amount`. I assumed:
- **Rebates reset each calendar day** - the rebate is a daily entitlement, consistent with the "once per calendar day" rule
- **A claim's price cannot exceed the staff member's rebate amount** - the rebate is the ceiling on a single claim. Over-rebate claims are rejected and record nothing.
- **"Calendar day" means the machine's local timezone** - we pass time.Now() (local time) and sameDay compares the date components. So the day boundary is local server time, not UTC and not the staff member's timezone. 
- **Claim history is in-memory only, it does not persist after a restart**

The provided CSV also differs from the spec, so the loader is resilient to it: columns are mapped **by header name** (real order is `team_name, created_at, staff_pass_id, rebate_amount`), a UTF-8 BOM on the first header is stripped, and a currency prefix like `SGD 8.00` is tolerated by the money parser.
