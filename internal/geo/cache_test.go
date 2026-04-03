package geo

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNewCache_EmptyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "geo.json")

	cache, err := NewCache(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, ok := cache.Get("1.2.3.4")
	if ok {
		t.Error("expected miss for empty cache")
	}
}

func TestCache_SetAndGet(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "geo.json")

	cache, err := NewCache(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	entry := GeoEntry{City: "Berlin", Country: "DE", Org: "Test ISP"}
	cache.Set("1.2.3.4", entry)

	got, ok := cache.Get("1.2.3.4")
	if !ok {
		t.Fatal("expected cache hit")
	}
	if got.City != "Berlin" {
		t.Errorf("City = %q, want %q", got.City, "Berlin")
	}
	if got.Country != "DE" {
		t.Errorf("Country = %q, want %q", got.Country, "DE")
	}
}

func TestCache_Expired(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "geo.json")

	cache, err := NewCache(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Set an entry with old timestamp.
	cache.mu.Lock()
	cache.entries["1.2.3.4"] = GeoEntry{
		City:     "Old",
		CachedAt: time.Now().Unix() - cacheTTL - 1,
	}
	cache.mu.Unlock()

	_, ok := cache.Get("1.2.3.4")
	if ok {
		t.Error("expected miss for expired entry")
	}
}

func TestCache_SaveAndReload(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "geo.json")

	cache, err := NewCache(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	cache.Set("1.2.3.4", GeoEntry{City: "Tokyo", Country: "JP", Org: "Test"})
	if err := cache.Save(); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// Reload.
	cache2, err := NewCache(path)
	if err != nil {
		t.Fatalf("unexpected error on reload: %v", err)
	}

	got, ok := cache2.Get("1.2.3.4")
	if !ok {
		t.Fatal("expected cache hit after reload")
	}
	if got.City != "Tokyo" {
		t.Errorf("City = %q, want %q", got.City, "Tokyo")
	}
}

func TestCache_FilterUncached(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "geo.json")

	cache, err := NewCache(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	cache.Set("1.2.3.4", GeoEntry{City: "Cached"})

	ips := []string{"1.2.3.4", "5.6.7.8", "9.10.11.12"}
	uncached := cache.FilterUncached(ips)

	if len(uncached) != 2 {
		t.Fatalf("expected 2 uncached, got %d", len(uncached))
	}
	if uncached[0] != "5.6.7.8" || uncached[1] != "9.10.11.12" {
		t.Errorf("unexpected uncached IPs: %v", uncached)
	}
}

func TestNewCache_CorruptedFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "geo.json")

	// Write garbage.
	if err := os.WriteFile(path, []byte("not json{{{"), 0644); err != nil {
		t.Fatal(err)
	}

	cache, err := NewCache(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should have empty cache.
	_, ok := cache.Get("1.2.3.4")
	if ok {
		t.Error("expected miss for corrupted cache file")
	}
}
