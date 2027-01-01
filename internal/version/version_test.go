package version

import "testing"

func TestStringUsesInjectedVersion(t *testing.T) {
	original := Version
	t.Cleanup(func() { Version = original })
	Version = "1.2.3"

	if got := String(); got != "1.2.3" {
		t.Fatalf("String() = %q, want %q", got, "1.2.3")
	}
}

func TestStringReturnsNonEmptyFallback(t *testing.T) {
	original := Version
	t.Cleanup(func() { Version = original })
	Version = "dev"

	if got := String(); got == "" {
		t.Fatal("String() returned an empty fallback version")
	}
}
