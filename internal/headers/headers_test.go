package headers

import "testing"

func TestParseEmpty(t *testing.T) {
	result, err := Parse("  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 0 {
		t.Fatalf("expected empty map, got %v", result)
	}
}

func TestParseJSON(t *testing.T) {
	result, err := Parse(`{"Content-Type":"application/json","Accept":"*/*"}`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["Content-Type"] != "application/json" {
		t.Fatalf("unexpected Content-Type: %q", result["Content-Type"])
	}
	if result["Accept"] != "*/*" {
		t.Fatalf("unexpected Accept: %q", result["Accept"])
	}
}

func TestParsePairs(t *testing.T) {
	result, err := Parse("Content-Type: application/json, Accept: */*")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["Content-Type"] != "application/json" {
		t.Fatalf("unexpected Content-Type: %q", result["Content-Type"])
	}
	if result["Accept"] != "*/*" {
		t.Fatalf("unexpected Accept: %q", result["Accept"])
	}
}

func TestParseInvalidPair(t *testing.T) {
	if _, err := Parse("no-colon"); err == nil {
		t.Fatal("expected error for invalid header pair")
	}
}

func TestParseJSONInvalid(t *testing.T) {
	if _, err := Parse(`{"Content-Type":`); err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestParseLines(t *testing.T) {
	result, err := ParseLines("Content-Type: application/json\nAccept: */*\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 2 {
		t.Fatalf("expected 2 headers, got %d", len(result))
	}
	if result["Accept"] != "*/*" {
		t.Fatalf("unexpected Accept: %q", result["Accept"])
	}
}

func TestParseLinesInvalid(t *testing.T) {
	if _, err := ParseLines("Content-Type application/json\n"); err == nil {
		t.Fatal("expected error for invalid header line")
	}
}
