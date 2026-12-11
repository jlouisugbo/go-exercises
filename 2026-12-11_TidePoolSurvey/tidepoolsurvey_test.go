package tidepoolsurvey

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"strconv"
	"testing"
)

const examplePart1 = `pool-1: 3 anemones, 12 barnacles

pool-2: 5 anemones, 2 anemones, 7 barnacles, 1 crabs

pool-3: 0 crabs, 9 barnacles`

func TestPart1Examples(t *testing.T) {
	t.Run("readme example", func(t *testing.T) {
		got := Part1(examplePart1)
		if got != 39 {
			t.Errorf("Part1(example) = %d, want 39", got)
		}
	})

	t.Run("trailing comma and ragged whitespace", func(t *testing.T) {
		// Extra spaces around the count/species and a trailing comma
		// followed by trailing whitespace should not change the count.
		input := "pool-5:   10   crows ,  3 gulls ,  \npool-6: 0 otters"
		got := Part1(input)
		if got != 13 {
			t.Errorf("Part1(input) = %d, want 13", got)
		}
	})

	t.Run("blank lines are separators", func(t *testing.T) {
		input := "pool-1: 4 anemones, 6 anemones\n\n   \npool-2: 2 crabs"
		got := Part1(input)
		if got != 12 {
			t.Errorf("Part1(input) = %d, want 12", got)
		}
	})

	t.Run("multi-word species names", func(t *testing.T) {
		input := "pool-9: 5 hermit crabs, 10 sea urchins"
		got := Part1(input)
		if got != 15 {
			t.Errorf("Part1(input) = %d, want 15", got)
		}
	})

	t.Run("a sighting of zero still counts as a sighting", func(t *testing.T) {
		input := "pool-20: 0 chitons"
		got := Part1(input)
		if got != 0 {
			t.Errorf("Part1(input) = %d, want 0", got)
		}
	})
}

func TestInputPart1(t *testing.T) {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		t.Fatalf("reading input.txt: %v", err)
	}

	answer := Part1(string(data))
	t.Logf("Part1 answer: %d", answer)

	const wantDigest = "dd9aeb02300988abbd4b4ce511a4a86ea368c8c83bbaa322d1fccdba0225f523"
	sum := sha256.Sum256([]byte(strconv.Itoa(answer)))
	gotDigest := hex.EncodeToString(sum[:])

	if gotDigest != wantDigest {
		t.Errorf("Part1(input.txt) is wrong (digest mismatch)")
	}
}
