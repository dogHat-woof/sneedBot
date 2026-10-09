package resources

import (
	"testing"
)

func TestSeedsFS(t *testing.T) {
	data, err := Seeds.ReadFile("seeds/enemy.json")
	if err != nil {
		t.Fatalf("Failed to read seeds/enemy.json from embedded FS: %v", err)
	}
	if len(data) == 0 {
		t.Errorf("seeds/enemy.json is empty")
	}
}
