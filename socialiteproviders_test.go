package socialiteproviders

import "testing"

func TestInfo(t *testing.T) {
	info := Info()

	if info.Name != "socialite-providers-go" {
		t.Fatalf("expected package name %q, got %q", "socialite-providers-go", info.Name)
	}
	if info.PHPReference != "socialiteproviders/manager" {
		t.Fatalf("expected PHP reference %q, got %q", "socialiteproviders/manager", info.PHPReference)
	}
	if info.Target != "laravel-go" {
		t.Fatalf("expected target %q, got %q", "laravel-go", info.Target)
	}
	if info.Version == "" {
		t.Fatal("expected non-empty version")
	}
}
