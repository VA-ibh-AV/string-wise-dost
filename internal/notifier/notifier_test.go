package notifier

import (
	"testing"
	"time"
)

func TestQuiet(t *testing.T) {
	s := Settings{QuietStart: "22:00", QuietEnd: "08:00"}
	at := func(day, hh, mm int) time.Time { return time.Date(2026, 12, day, hh, mm, 0, 0, IST) }
	// 2026-12-14 is a Monday, 2026-12-12 a Saturday.
	cases := []struct {
		t     time.Time
		quiet bool
	}{
		{at(14, 10, 0), false},
		{at(14, 21, 59), false},
		{at(14, 22, 0), true},
		{at(15, 7, 59), true},
		{at(15, 8, 0), false},
		{at(12, 13, 0), false}, // Saturday: weekends are off by default
	}
	for _, c := range cases {
		if got := s.Quiet(c.t); got != c.quiet {
			t.Errorf("Quiet(%v) = %v", c.t, got)
		}
	}
	s.Weekends = true
	if !s.Quiet(at(12, 13, 0)) {
		t.Errorf("Saturday not quiet with weekends on")
	}
	s.Weekends, s.QuietStart = false, ""
	if s.Quiet(at(12, 23, 0)) {
		t.Errorf("quiet with no quiet hours")
	}
	if DefaultSettings().Quiet(at(14, 23, 0)) {
		t.Errorf("default settings have quiet hours")
	}
	// Quiet hours are in IST whatever zone the time is in.
	s = Settings{QuietStart: "22:00", QuietEnd: "08:00"}
	if !s.Quiet(time.Date(2026, 12, 14, 17, 0, 0, 0, time.UTC)) { // 22:30 IST
		t.Errorf("UTC time not converted to IST")
	}
}

func TestParseSettings(t *testing.T) {
	s := ParseSettings(`{"off":{"nudge":true},"weekends":false}`)
	if !s.Off["nudge"] || s.Weekends || s.QuietStart != "" {
		t.Fatalf("settings: %+v", s)
	}
	if s := ParseSettings("{}"); s.Weekends || s.QuietStart != "" || s.Off == nil {
		t.Fatalf("defaults: %+v", s)
	}
}

func TestSummary(t *testing.T) {
	a := Summary([]Alert{{Title: "a"}, {Title: "b"}, {Title: "c"}, {Title: "d"}, {Title: "e"}})
	if a.Title != "5 things waiting on Dost" || a.Body != "e · d · c and 2 more" || a.URL != "/inbox" {
		t.Fatalf("summary: %+v", a)
	}
}
