package mcp

import "testing"

func TestInfo(t *testing.T) {
	info := Info()

	if info.Name != "mcp-go" {
		t.Fatalf("expected package name %q, got %q", "mcp-go", info.Name)
	}
	if info.PHPReference != "laravel/mcp" {
		t.Fatalf("expected PHP reference %q, got %q", "laravel/mcp", info.PHPReference)
	}
	if info.Target != "laravel-go" {
		t.Fatalf("expected target %q, got %q", "laravel-go", info.Target)
	}
	if info.Version == "" {
		t.Fatal("expected non-empty version")
	}
}
