package rebate

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

func LoadCSV(path string) ([]Staff, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open csv: %w", err)
	}
	defer f.Close()
	return parseCSV(f)
}

func parseCSV(r io.Reader) ([]Staff, error) {
	reader := csv.NewReader(r)

	header, err := reader.Read()
	if err != nil {
		if err == io.EOF {
			return nil, nil // empty file
		}
		return nil, fmt.Errorf("read header: %w", err)
	}

	col := make(map[string]int, len(header))
	for i, name := range header {
		name = strings.TrimPrefix(name, "\ufeff")
		col[strings.TrimSpace(name)] = i
	}

	for _, needed := range []string{"staff_pass_id", "team_name", "rebate_amount", "created_at"} {
		if _, ok := col[needed]; !ok {
			return nil, fmt.Errorf("missing required column %q in header %v", needed, header)
		}
	}

	var out []Staff
	line := 1
	for {
		rec, err := reader.Read()
		if err == io.EOF {
			break
		}
		line++
		if err != nil {
			return nil, fmt.Errorf("read row %d: %w", line, err)
		}

		amount, err := ParseMoney(rec[col["rebate_amount"]])
		if err != nil {
			return nil, fmt.Errorf("row %d: rebate_amount %q: %w", line, rec[col["rebate_amount"]], err)
		}

		createdRaw := strings.TrimSpace(rec[col["created_at"]])
		createdMillis, err := strconv.ParseInt(createdRaw, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("row %d: created_at %q: %w", line, createdRaw, err)
		}

		out = append(out, Staff{
			StaffPassID:  strings.TrimSpace(rec[col["staff_pass_id"]]),
			TeamName:     strings.TrimSpace(rec[col["team_name"]]),
			RebateAmount: amount,
			CreatedAt:    time.UnixMilli(createdMillis),
		})
	}
	return out, nil
}

// ParseMoney parses a decimal amount into cents
// allows a currency prefix like "SGD 8.00" or "$5.00" since the csv file has them.
func ParseMoney(s string) (Money, error) {
	s = strings.TrimSpace(s)

	if i := strings.LastIndexFunc(s, func(r rune) bool {
		return !(r >= '0' && r <= '9') && r != '.' && r != '-'
	}); i >= 0 {
		s = strings.TrimSpace(s[i+1:])
	}

	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid amount: %w", err)
	}
	return Money(int64(f*100 + 0.5)), nil
}
