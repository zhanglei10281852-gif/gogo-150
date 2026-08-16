package schedule

import "testing"

func TestOf(t *testing.T) {
	for letters, want := range map[string]string{
		"QA": "QA", "qa": "QA", " QA ": "QA",
		"Q": "Q", "PS": "PS", "TK": "TK", "Z": "Z", "ZA": "ZA",
	} {
		class := Of(letters)
		if class == nil {
			t.Fatalf("%q is in the schedules", letters)
		}
		if class.Letters != want {
			t.Fatalf("%q resolved to %s, want %s", letters, class.Letters, want)
		}
		if class.Subject == "" {
			t.Fatalf("%s has no subject", class.Letters)
		}
	}
	// Letters that are not listed fall back to the broader group.
	if class := Of("QAZ"); class == nil || class.Letters != "QA" {
		t.Fatalf("QAZ resolved to %+v", class)
	}
	if class := Of("PSX"); class == nil || class.Letters != "PS" {
		t.Fatalf("PSX resolved to %+v", class)
	}
	// House classes are not in the schedules at all.
	for _, letters := range []string{"XX", "X", "YY", "WW", "IO", ""} {
		if class := Of(letters); class != nil {
			t.Fatalf("%q should not be in the schedules, got %+v", letters, class)
		}
		if Known(letters) {
			t.Fatalf("%q should not be known", letters)
		}
	}
	if !Known("QA") {
		t.Fatal("QA should be known")
	}
}

func TestAll(t *testing.T) {
	all := All()
	if len(all) != Count() {
		t.Fatalf("All lists %d of %d entries", len(all), Count())
	}
	if Count() < 30 {
		t.Fatalf("the schedules only hold %d entries", Count())
	}
	previous := ""
	for _, class := range all {
		if class.Letters <= previous {
			t.Fatalf("%s does not come after %s", class.Letters, previous)
		}
		previous = class.Letters
		if class.Subject == "" {
			t.Fatalf("%s has no subject", class.Letters)
		}
	}
	if all[0].Letters != "A" {
		t.Fatalf("the schedules start at %s", all[0].Letters)
	}
}
