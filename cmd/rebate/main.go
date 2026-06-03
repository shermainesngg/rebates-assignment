package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"swe-1-feat-update-assignment/internal/rebate"
)

func main() {
	csvPath := flag.String("csv", "data/staff-id-to-team-mapping.csv", "path to the staff mapping CSV")
	flag.Parse()

	records, err := rebate.LoadCSV(*csvPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load %s: %v\n", *csvPath, err)
		os.Exit(1)
	}
	svc := rebate.NewService(rebate.NewStore(records))

	fmt.Printf("Loaded %d staff records. Commands: lookup <id> | claim <id> <price> | exit\n", len(records))

	run(svc, os.Stdin, os.Stdout)
}

// run reads and dispatches commands until EOF or "exit".
func run(svc *rebate.Service, in *os.File, out *os.File) {
	scanner := bufio.NewScanner(in)
	for {
		fmt.Fprint(out, "> ")
		if !scanner.Scan() {
			break
		}

		fields := strings.Fields(scanner.Text())
		if len(fields) == 0 {
			continue
		}

		switch strings.ToLower(fields[0]) {
		case "lookup":
			handleLookup(svc, out, fields)
		case "claim":
			handleClaim(svc, out, fields)
		case "exit", "quit":
			return
		default:
			fmt.Fprintf(out, "unknown command %q\n", fields[0])
		}
	}
}

func handleLookup(svc *rebate.Service, out *os.File, fields []string) {
	if len(fields) != 2 {
		fmt.Fprintln(out, "usage: lookup <staff_pass_id>")
		return
	}
	st, ok := svc.Lookup(fields[1])
	if !ok {
		fmt.Fprintf(out, "no staff found for pass %q\n", fields[1])
		return
	}
	fmt.Fprintf(out, "pass=%s team=%s rebate=%s created=%s\n",
		st.StaffPassID, st.TeamName, st.RebateAmount, st.CreatedAt.Format(time.RFC3339))
}

func handleClaim(svc *rebate.Service, out *os.File, fields []string) {
	if len(fields) != 3 {
		fmt.Fprintln(out, "usage: claim <staff_pass_id> <price>")
		return
	}
	price, err := rebate.ParseMoney(fields[2])
	if err != nil {
		fmt.Fprintf(out, "invalid price %q: %v\n", fields[2], err)
		return
	}

	result := svc.Claim(fields[1], price, time.Now())

	switch result.Status {
	case rebate.ClaimSuccess:
		fmt.Fprintf(out, "OK: claim recorded for %s (price %s, rebate %s)\n",
			fields[1], price, result.Staff.RebateAmount)
	case rebate.ClaimUnknownStaff:
		fmt.Fprintf(out, "REJECTED: no staff found for pass %q\n", fields[1])
	case rebate.ClaimAlreadyClaimedToday:
		fmt.Fprintf(out, "REJECTED: %s already claimed today\n", fields[1])
	case rebate.ClaimExceedsRebate:
		fmt.Fprintf(out, "REJECTED: price %s exceeds rebate %s for %s\n",
			price, result.Staff.RebateAmount, fields[1])
	}
}
