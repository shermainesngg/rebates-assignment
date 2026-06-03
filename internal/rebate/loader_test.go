package rebate

import (
	"strings"
	"testing"
)

func TestParseMoney(t *testing.T) {
	cases := []struct {
		in   string
		want Money
	}{
		{"12.50", 1250},
		{"8.00", 800},
		{"SGD 8.00", 800},
		{"$5.00", 500},
		{"  10.00  ", 1000},
		{"0.05", 5},
	}
	for _, c := range cases {
		got, err := ParseMoney(c.in)
		if err != nil {
			t.Errorf("ParseMoney(%q) returned error: %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("ParseMoney(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestParseMoney_Invalid(t *testing.T) {
	for _, in := range []string{"", "abc", "SGD"} {
		if _, err := ParseMoney(in); err == nil {
			t.Errorf("ParseMoney(%q): expected an error, got nil", in)
		}
	}
}

func TestParseCSV_RealWorldFormat(t *testing.T) {
	const data = "\ufeffteam_name,created_at,staff_pass_id,rebate_amount\n" +
		"BASS,1623772799000,STAFF_1,12.50\n" +
		"SLYTHERIN,1626838523289,STAFF_2,SGD 8.00\n"

	staff, err := parseCSV(strings.NewReader(data))
	if err != nil {
		t.Fatalf("parseCSV: %v", err)
	}
	if len(staff) != 2 {
		t.Fatalf("got %d records, want 2", len(staff))
	}

	if staff[0].StaffPassID != "STAFF_1" || staff[0].TeamName != "BASS" {
		t.Errorf("row 0 parsed wrong: %+v", staff[0])
	}
	if staff[0].RebateAmount != 1250 {
		t.Errorf("row 0 rebate = %d, want 1250", staff[0].RebateAmount)
	}
	if staff[1].RebateAmount != 800 {
		t.Errorf("row 1 rebate = %d, want 800 (SGD prefix)", staff[1].RebateAmount)
	}
}

func TestParseCSV_MissingColumn(t *testing.T) {
	const data = "team_name,staff_pass_id\nBASS,STAFF_1\n"
	if _, err := parseCSV(strings.NewReader(data)); err == nil {
		t.Error("expected an error when a required column is missing")
	}
}

func TestParseCSV_BadCreatedAt(t *testing.T) {
	const data = "team_name,created_at,staff_pass_id,rebate_amount\n" +
		"BASS,not-a-number,STAFF_1,12.50\n"
	if _, err := parseCSV(strings.NewReader(data)); err == nil {
		t.Error("expected an error for non-numeric created_at")
	}
}

func TestParseCSV_Empty(t *testing.T) {
	staff, err := parseCSV(strings.NewReader(""))
	if err != nil {
		t.Fatalf("parseCSV on empty input: %v", err)
	}
	if len(staff) != 0 {
		t.Errorf("got %d records from empty input, want 0", len(staff))
	}
}
