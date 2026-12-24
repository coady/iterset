// Constraints spell Set[K] as MapSet[K, struct{}]. The types are identical,
// but naming the alias in an imported generic method constraint deadlocks
// the Go compiler. Refs golang/go#75757.
package iterset_test

import (
	"testing"

	"github.com/coady/iterset"
)

func TestImport(t *testing.T) {
	if !iterset.Of(1).Contains(1) {
		t.Fatal("missing key")
	}
}
