package frame

import (
	"sort"
	"strings"
	"testing"
)

const extract = `# name: Omnibus extract
# count: n
region   age      n
north    35-54    40
north    18-34    30
south    18-34    20
east     55+      10
west     18-34     5
`

// TestLevelsHandedOutBelongToTheCaller covers the level list of a variable. The
// order the levels are in is not decoration: it is the numbering the answers were
// coded with, the order the population margins are lined up on, and the order the
// rows of a crosstab come out in. Readers sort that list for an index and filter
// it to drop a category, both in place, because both were handed a list of their
// own. If the list is the data set's own, either of those quietly renumbers the
// survey and the weights land on the wrong categories.
func TestLevelsHandedOutBelongToTheCaller(t *testing.T) {
	f, err := ParseString("extract.dat", extract)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	const wantRegions = "north,south,east,west"
	const wantAges = "35-54,18-34,55+"
	if got := strings.Join(f.Levels("region"), ","); got != wantRegions {
		t.Fatalf("region levels=%q, want %q", got, wantRegions)
	}
	if got := strings.Join(f.Levels("age"), ","); got != wantAges {
		t.Fatalf("age levels=%q, want %q", got, wantAges)
	}

	// Sorting the levels for an alphabetical index is the commonest thing done
	// with them, and it must not reach the data set.
	sorted := f.Levels("region")
	sort.Strings(sorted)
	if got := strings.Join(sorted, ","); got != "east,north,south,west" {
		t.Fatalf("the sorted copy reads %q", got)
	}
	if got := strings.Join(f.Levels("region"), ","); got != wantRegions {
		t.Fatalf("sorting a copy of the levels reordered the data set: %q, want %q", got, wantRegions)
	}
	if got := strings.Join(f.SortedLevels("region"), ","); got != "east,north,south,west" {
		t.Fatalf("SortedLevels=%q", got)
	}
	if got := strings.Join(f.Levels("region"), ","); got != wantRegions {
		t.Fatalf("SortedLevels reordered the data set: %q, want %q", got, wantRegions)
	}

	// Dropping a category by filtering in place does not reach it either.
	levels := f.Levels("region")
	kept := levels[:0]
	for _, level := range levels {
		if level == "south" {
			continue
		}
		kept = append(kept, level)
	}
	if len(kept) != 3 {
		t.Fatalf("the filter kept %d levels, want 3", len(kept))
	}
	if got := strings.Join(f.Levels("region"), ","); got != wantRegions {
		t.Fatalf("filtering a copy of the levels rewrote the data set: %q, want %q", got, wantRegions)
	}

	// Nor does writing into it.
	mine := f.Levels("age")
	mine[0] = "REWRITTEN"
	if got := strings.Join(f.Levels("age"), ","); got != wantAges {
		t.Fatalf("writing into the levels changed the data set: %q", got)
	}

	// Two readers do not share one slice.
	one, two := f.Levels("region"), f.Levels("region")
	one[2] = "REWRITTEN"
	if two[2] == "REWRITTEN" {
		t.Fatalf("two readers share one slice")
	}

	// The numbering the answers were coded with still matches the order, which is
	// the whole reason the order has to hold still.
	for _, variable := range f.Variables() {
		for i, level := range f.Levels(variable) {
			if at := f.LevelIndex(variable, level); at != i {
				t.Fatalf("%s=%s sits at %d but is numbered %d", variable, level, i, at)
			}
		}
	}
	// And so do the counts and the weighted totals, which are indexed by that
	// numbering and labelled from the level list.
	counts := f.Counts("region")
	wantCounts := map[string]int{"north": 70, "south": 20, "east": 10, "west": 5}
	for i, level := range f.Levels("region") {
		if counts[i] != wantCounts[level] {
			t.Fatalf("%s counts %d, want %d", level, counts[i], wantCounts[level])
		}
	}
	totals, err := f.Totals("region", f.DesignWeights())
	if err != nil {
		t.Fatalf("Totals: %v", err)
	}
	for i, level := range f.Levels("region") {
		if totals[i] != float64(wantCounts[level]) {
			t.Fatalf("%s weighs %g, want %d", level, totals[i], wantCounts[level])
		}
		if rows := f.RowsAt("region", i); len(rows) != wantCounts[level] {
			t.Fatalf("%s has %d rows, want %d", level, len(rows), wantCounts[level])
		}
		if got := f.Level("region", f.RowsAt("region", i)[0]); got != level {
			t.Fatalf("the first respondent at %s reads as %q", level, got)
		}
	}
	// The printed summary names each category once.
	summary := f.Summary()
	for _, level := range []string{"north", "south", "east", "west"} {
		if got := strings.Count(summary, level+"="); got != 1 {
			t.Fatalf("%s appears %d times in the summary:\n%s", level, got, summary)
		}
	}
	if !strings.Contains(summary, "north=70") || !strings.Contains(summary, "west=5") {
		t.Fatalf("the summary has the counts on the wrong categories:\n%s", summary)
	}
}
