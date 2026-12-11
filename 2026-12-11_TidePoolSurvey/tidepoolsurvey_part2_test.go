// Don't read this file until TestInputPart1 passes.
package tidepoolsurvey

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"strconv"
	"testing"
)

const examplePart2 = examplePart1

func TestPart2Examples(t *testing.T) {
	t.Run("readme example", func(t *testing.T) {
		got := Part2(examplePart2)
		if got != 28 {
			t.Errorf("Part2(example) = %d, want 28", got)
		}
	})

	t.Run("tie goes to the lowest pool number", func(t *testing.T) {
		// gulls ties at 6 between pool-2 and pool-4: pool-2 wins (2*6=12).
		// crabs has no competition: pool-9 wins outright (9*9=81).
		input := "pool-4: 6 gulls\npool-2: 6 gulls\npool-9: 9 crabs"
		got := Part2(input)
		if got != 93 {
			t.Errorf("Part2(input) = %d, want 93", got)
		}
	})

	t.Run("duplicate sightings in a pool are combined before comparing pools", func(t *testing.T) {
		// pool-1's two sightings of anemones combine to 10, which beats
		// pool-2's single sighting of 9 -- so pool-1 wins (1*10=10).
		input := "pool-1: 5 anemones, 5 anemones\npool-2: 9 anemones"
		got := Part2(input)
		if got != 10 {
			t.Errorf("Part2(input) = %d, want 10", got)
		}
	})
}

func TestInputPart2(t *testing.T) {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		t.Fatalf("reading input.txt: %v", err)
	}

	answer := Part2(string(data))
	t.Logf("Part2 answer: %d", answer)

	const wantDigest = "1dfab4f73fd3f0afedf7f339bbc14e270ae9d31310a28de559b1e0aedb4a48e5"
	sum := sha256.Sum256([]byte(strconv.Itoa(answer)))
	gotDigest := hex.EncodeToString(sum[:])

	if gotDigest != wantDigest {
		t.Errorf("Part2(input.txt) is wrong (digest mismatch)")
	}
}
