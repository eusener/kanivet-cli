package version

import (
	"errors"
	"testing"
)

type check struct {
	v  string
	ok bool
}

func runChecks(t *testing.T, name string, c Constraint, checks []check) {
	t.Helper()
	for _, ch := range checks {
		if got := c.Check(ch.v); got != ch.ok {
			t.Errorf("%s: Check(%q) = %v, want %v", name, ch.v, got, ch.ok)
		}
	}
}

func TestMatchesPrefix(t *testing.T) {
	cases := []struct {
		prefix, v string
		ok        bool
	}{
		{"20", "20.11.1", true},
		{"20", "v20.0.0", true},
		{"3.12", "3.12.4", true},
		{"3.1", "3.12.4", false},
		{"20.11.1", "20.11.1", true},
		{"20.11.1", "20.11", false},
		{"1.82", "1.82", true},
	}
	for _, c := range cases {
		if got := MatchesPrefix(c.prefix, c.v); got != c.ok {
			t.Errorf("MatchesPrefix(%q, %q) = %v, want %v", c.prefix, c.v, got, c.ok)
		}
	}
}

func TestParseNPM(t *testing.T) {
	cases := []struct {
		in     string
		checks []check
	}{
		{"^20.11", []check{{"20.18.1", true}, {"20.11.0", true}, {"20.10.9", false}, {"21.0.0", false}}},
		{">=20 <23", []check{{"20.0.0", true}, {"22.11.0", true}, {"23.0.0", false}, {"18.20.4", false}}},
		{">= 18.18.0", []check{{"18.18.0", true}, {"22.0.0", true}, {"18.17.9", false}}},
		{"~1.2.3", []check{{"1.2.9", true}, {"1.3.0", false}, {"1.2.2", false}}},
		{"~1", []check{{"1.9.0", true}, {"2.0.0", false}}},
		{"^0.2.3", []check{{"0.2.9", true}, {"0.3.0", false}}},
		{"20.x", []check{{"20.5.0", true}, {"21.0.0", false}}},
		{"20", []check{{"20.5.0", true}, {"21.0.0", false}}},
		{"*", []check{{"1.0.0", true}}},
		{"18 || >=22", []check{{"18.20.0", true}, {"20.0.0", false}, {"22.1.0", true}}},
		{"18 - 20", []check{{"18.0.0", true}, {"20.9.0", true}, {"21.0.0", false}}},
		{"1.2.3 - 2.3.4", []check{{"2.3.4", true}, {"2.3.5", false}}},
		{">1.2", []check{{"1.2.9", false}, {"1.3.0", true}}},
		{"<=1.2", []check{{"1.2.9", true}, {"1.3.0", false}}},
		{"v20.11.1", []check{{"20.11.1", true}, {"20.11.2", false}}},
	}
	for _, c := range cases {
		got, err := ParseNPM(c.in)
		if err != nil {
			t.Fatalf("ParseNPM(%q): %v", c.in, err)
		}
		if got.String() != c.in {
			t.Errorf("ParseNPM(%q).String() = %q", c.in, got.String())
		}
		runChecks(t, c.in, got, c.checks)
	}
}

func TestParseNPMInvalid(t *testing.T) {
	for _, in := range []string{"", "node, qualquer uma", ">=abc", "latest", "^"} {
		if _, err := ParseNPM(in); !errors.Is(err, ErrInvalid) {
			t.Errorf("ParseNPM(%q) err = %v, want ErrInvalid", in, err)
		}
	}
}

func TestParsePEP440(t *testing.T) {
	cases := []struct {
		in     string
		checks []check
	}{
		{">=3.11,<3.13", []check{{"3.11.0", true}, {"3.12.7", true}, {"3.13.0", false}, {"3.10.14", false}}},
		{">= 3.11, < 3.13", []check{{"3.12.0", true}, {"3.13.1", false}}},
		{"~=3.11", []check{{"3.12.4", true}, {"3.11.0", true}, {"4.0.0", false}}},
		{"~=3.11.2", []check{{"3.11.9", true}, {"3.12.0", false}, {"3.11.1", false}}},
		{"==3.12.*", []check{{"3.12.4", true}, {"3.13.0", false}}},
		{"!=3.12.*,>=3.11", []check{{"3.11.9", true}, {"3.12.1", false}, {"3.13.0", true}}},
		{"==3.12", []check{{"3.12.0", true}, {"3.12.1", false}}},
		{">3.11", []check{{"3.11.0", false}, {"3.11.1", true}}},
		{"^3.11", []check{{"3.13.0", true}, {"4.0.0", false}}},
		{"3.11.*", []check{{"3.11.4", true}, {"3.12.0", false}}},
		{">=3.8,<3.9 || >=3.11", []check{{"3.8.10", true}, {"3.10.0", false}, {"3.12.0", true}}},
	}
	for _, c := range cases {
		got, err := ParsePEP440(c.in)
		if err != nil {
			t.Fatalf("ParsePEP440(%q): %v", c.in, err)
		}
		runChecks(t, c.in, got, c.checks)
	}
}

func TestParsePEP440Invalid(t *testing.T) {
	for _, in := range []string{"", "~=3", "python3", ">=", "==abc"} {
		if _, err := ParsePEP440(in); !errors.Is(err, ErrInvalid) {
			t.Errorf("ParsePEP440(%q) err = %v, want ErrInvalid", in, err)
		}
	}
}

func TestMin(t *testing.T) {
	runChecks(t, "Min(1.22)", Min("1.22"), []check{{"1.22.0", true}, {"1.23.4", true}, {"1.21.9", false}})
}

func TestRollForward(t *testing.T) {
	cases := []struct {
		v, policy, raw string
		checks         []check
	}{
		{"8.0.100", "latestFeature", ">=8.0.100 <8.1", []check{{"8.0.404", true}, {"8.0.099", false}, {"8.1.100", false}, {"9.0.100", false}}},
		{"8.0.100", "", ">=8.0.100 <8.0.200", []check{{"8.0.110", true}, {"8.0.200", false}}},
		{"8.0.302", "latestPatch", ">=8.0.302 <8.0.400", []check{{"8.0.310", true}, {"8.0.400", false}}},
		{"8.0.100", "latestMinor", ">=8.0.100 <9", []check{{"8.5.100", true}, {"9.0.100", false}}},
		{"8.0.100", "latestMajor", ">=8.0.100", []check{{"10.0.100", true}}},
		{"8.0.100", "disable", "8.0.100", []check{{"8.0.100", true}, {"8.0.101", false}}},
	}
	for _, c := range cases {
		got, err := RollForward(c.v, c.policy)
		if err != nil {
			t.Fatalf("RollForward(%q, %q): %v", c.v, c.policy, err)
		}
		if got.String() != c.raw {
			t.Errorf("RollForward(%q, %q).String() = %q, want %q", c.v, c.policy, got.String(), c.raw)
		}
		runChecks(t, c.v+"/"+c.policy, got, c.checks)
	}
	if _, err := RollForward("8.0", "latestFeature"); !errors.Is(err, ErrInvalid) {
		t.Errorf("RollForward com versão parcial devia falhar")
	}
	if _, err := RollForward("8.0.100", "sideways"); !errors.Is(err, ErrInvalid) {
		t.Errorf("RollForward com política desconhecida devia falhar")
	}
}

func TestAnd(t *testing.T) {
	a, _ := ParseNPM(">=18")
	b, _ := ParseNPM("<21 || >=22")
	runChecks(t, "and", a.And(b), []check{{"18.0.0", true}, {"21.0.0", false}, {"22.0.0", true}, {"16.0.0", false}})
	if !Any().And(a).Check("18.0.0") || Any().And(a).Check("17.0.0") {
		t.Errorf("Any().And(a) devia ser a")
	}
}
