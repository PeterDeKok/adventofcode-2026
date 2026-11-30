package aoc

import "testing"

func TestModeFromEnvironment(t *testing.T) {
	for env, want := range map[string]RunMode{"speed": Speed, "debug": Debug, "draw": Draw} {
		t.Setenv("AOC_MODE", env)
		if got := Mode(); got != want || got.String() != env {
			t.Errorf("AOC_MODE=%s: %v", env, got)
		}
	}
}

// Without AOC_MODE (a binary run by hand) the build tags decide.
func TestModeFromBuildTags(t *testing.T) {
	t.Setenv("AOC_MODE", "")
	want := Speed
	if Debugging() {
		want = Debug
	}
	if Drawing() {
		want = Draw
	}
	if got := Mode(); got != want {
		t.Fatalf("Debugging=%v Drawing=%v: %v, want %v", Debugging(), Drawing(), got, want)
	}
}

func TestOutDir(t *testing.T) {
	t.Setenv("AOC_OUT", "/tmp/x")
	if OutDir() != "/tmp/x" {
		t.Fatal(OutDir())
	}
	t.Setenv("AOC_OUT", "")
	if OutDir() != "" {
		t.Fatal(OutDir())
	}
}
