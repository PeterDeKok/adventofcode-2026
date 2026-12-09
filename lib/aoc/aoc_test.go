package aoc

import (
	"strings"
	"testing"
)

func TestModeFromEnvironment(t *testing.T) {
	for env, want := range map[string]RunMode{"speed": Speed, "debug": Debug, "draw": Draw} {
		t.Setenv("AOC_MODE", env)
		if got := Mode(); got != want || got.String() != env {
			t.Errorf("AOC_MODE=%s: %v", env, got)
		}
	}
}

// A value that is not a mode prints as RunMode(n), in a log line or an
// error, instead of panicking.
func TestRunModeStringUnknown(t *testing.T) {
	for m, want := range map[RunMode]string{-1: "RunMode(-1)", Draw + 1: "RunMode(3)"} {
		if got := m.String(); got != want {
			t.Errorf("%d: %q, want %q", int(m), got, want)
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

// setParamsEnv sets the run's environment and makes the next call read it
// again; the cache is reset after the test too.
func setParamsEnv(t *testing.T, env map[string]string) {
	t.Helper()
	for k, v := range env {
		t.Setenv(k, v)
	}
	resetParams()
	t.Cleanup(resetParams)
}

func TestSample(t *testing.T) {
	for kind, want := range map[string]bool{"sample": true, "input": false, "": false, "SAMPLE": false} {
		setParamsEnv(t, map[string]string{"AOC_INPUT_KIND": kind})
		if got := Sample(); got != want {
			t.Errorf("AOC_INPUT_KIND=%q: Sample() = %v", kind, got)
		}
	}
}

func TestParamOnSample(t *testing.T) {
	setParamsEnv(t, map[string]string{
		"AOC_INPUT_KIND":  "sample",
		"AOC_PARAM_STEPS": "6",
		"AOC_PARAM_SIZE":  "11,7",
		"AOC_PARAM_EMPTY": "",
		"AOC_PARAM_NEG":   "-3",
	})
	if got := Param("steps", 64); got != 6 {
		t.Errorf("Param(steps) = %d", got)
	}
	if got := Param("STEPS", 64); got != 6 {
		t.Errorf("Param(STEPS) = %d", got)
	}
	if got := Param("Steps", 64); got != 6 {
		t.Errorf("Param(Steps) = %d", got)
	}
	if got := Param("neg", 0); got != -3 {
		t.Errorf("Param(neg) = %d", got)
	}
	if got := Param("missing", 64); got != 64 {
		t.Errorf("Param(missing) = %d", got)
	}
	if got := ParamString("size", "101,103"); got != "11,7" {
		t.Errorf("ParamString(size) = %q", got)
	}
	if got := ParamString("Size", "101,103"); got != "11,7" {
		t.Errorf("ParamString(Size) = %q", got)
	}
	if got := ParamString("missing", "101,103"); got != "101,103" {
		t.Errorf("ParamString(missing) = %q", got)
	}
	// Set but empty is a value, not a missing param.
	if got := ParamString("empty", "x"); got != "" {
		t.Errorf("ParamString(empty) = %q", got)
	}
}

// A real input, an older runner (no AOC_INPUT_KIND) or a run by hand never
// has params, even when AOC_PARAM_* happens to be set.
func TestParamNotOnSample(t *testing.T) {
	for _, kind := range []string{"input", ""} {
		setParamsEnv(t, map[string]string{"AOC_INPUT_KIND": kind, "AOC_PARAM_STEPS": "6"})
		if got := Param("steps", 64); got != 64 {
			t.Errorf("AOC_INPUT_KIND=%q: Param(steps) = %d", kind, got)
		}
		if got := ParamString("steps", "64"); got != "64" {
			t.Errorf("AOC_INPUT_KIND=%q: ParamString(steps) = %q", kind, got)
		}
	}
}

// The environment is read once: a change after the first call is not seen
// until the cache is reset.
func TestParamReadOnce(t *testing.T) {
	setParamsEnv(t, map[string]string{"AOC_INPUT_KIND": "sample", "AOC_PARAM_STEPS": "6"})
	if got := Param("steps", 64); got != 6 {
		t.Fatalf("Param(steps) = %d", got)
	}
	t.Setenv("AOC_PARAM_STEPS", "10")
	t.Setenv("AOC_INPUT_KIND", "input")
	if got := Param("steps", 64); got != 6 || !Sample() {
		t.Fatalf("after a change: Param(steps) = %d, Sample() = %v; want the first read", got, Sample())
	}
}

func TestParamPanicsOnNonInt(t *testing.T) {
	setParamsEnv(t, map[string]string{"AOC_INPUT_KIND": "sample", "AOC_PARAM_SIZE": "11,7"})
	defer func() {
		msg, _ := recover().(string)
		for _, want := range []string{`"size"`, `"11,7"`, "not an int", "sample's params"} {
			if !strings.Contains(msg, want) {
				t.Errorf("panic %q lacks %q", msg, want)
			}
		}
	}()
	Param("size", 0)
	t.Fatal("no panic")
}

func TestParamDoesNotAllocate(t *testing.T) {
	setParamsEnv(t, map[string]string{"AOC_INPUT_KIND": "sample", "AOC_PARAM_STEPS": "6"})
	Param("steps", 64) // the first call reads the environment
	if n := testing.AllocsPerRun(100, func() {
		_ = Param("steps", 64)
		_ = Param("missing", 64)
		_ = ParamString("steps", "")
		_ = Sample()
	}); n != 0 {
		t.Fatalf("%v allocations per run", n)
	}
}

func BenchmarkParam(b *testing.B) {
	b.Setenv("AOC_INPUT_KIND", "sample")
	b.Setenv("AOC_PARAM_STEPS", "6")
	resetParams()
	b.Cleanup(resetParams)
	s := 0
	for b.Loop() {
		s += Param("steps", 64)
	}
	_ = s
}
