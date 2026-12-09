package aoc

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
)

// The runner sets AOC_INPUT_KIND (sample or input) on every run, and on a
// sample run one AOC_PARAM_<NAME> per param of the part being run. They are
// read once, on the first call, so Sample and Param in a loop cost an atomic
// load and a map lookup.
const (
	inputKindEnv   = "AOC_INPUT_KIND"
	paramEnvPrefix = "AOC_PARAM_"
)

var (
	envOnce  sync.Once
	isSample bool
	params   map[string]string // lower-cased name → value; nil when there are none
)

func loadParams() {
	isSample = os.Getenv(inputKindEnv) == "sample"
	if !isSample {
		return // a real input, an older runner or a run by hand: no params
	}
	for _, kv := range os.Environ() {
		rest, ok := strings.CutPrefix(kv, paramEnvPrefix)
		if !ok {
			continue
		}
		name, value, ok := strings.Cut(rest, "=")
		if !ok || name == "" {
			continue
		}
		if params == nil {
			params = make(map[string]string)
		}
		params[strings.ToLower(name)] = value
	}
}

// Sample reports whether this run is on a sample (AOC_INPUT_KIND=sample).
// Without AOC_INPUT_KIND (an older runner, or a binary run by hand) it is
// false. Read once, like Param.
func Sample() bool {
	envOnce.Do(loadParams)
	return isSample
}

// lookupParam finds name case-insensitively, without allocating for a name
// that is already lower case (the usual spelling).
func lookupParam(name string) (string, bool) {
	envOnce.Do(loadParams)
	if params == nil {
		return "", false
	}
	if v, ok := params[name]; ok {
		return v, true
	}
	if lower := strings.ToLower(name); lower != name {
		v, ok := params[lower]
		return v, ok
	}
	return "", false
}

// Param returns the run's value for the sample param name, or def when the
// run has none. A run on a real input never has params, so def is the real
// puzzle's value and the sample's params hold the example's:
//
//	steps := aoc.Param("steps", 64)
//
// Names are case-insensitive: "steps" reads AOC_PARAM_STEPS. The
// environment is read once, on the first call to Sample, Param or
// ParamString, so a call costs a map lookup and a strconv.Atoi and does not
// allocate for a lower-case name. That is cheap, not free: in a hot loop,
// read the param once before it.
//
// It panics when the value is not an int: a sample param that does not
// parse is a mistake in the sample, to see at once rather than run with a
// silent default.
func Param(name string, def int) int {
	v, ok := lookupParam(name)
	if !ok {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		panic(fmt.Sprintf("aoc: sample param %q is %q, not an int: fix it in the sample's params, or read it with aoc.ParamString", name, v))
	}
	return n
}

// ParamString is Param for any string value ("11,7"), returned as it is:
// parsing it is up to the solution. It returns def when the run has no
// param name, and never panics.
func ParamString(name string, def string) string {
	if v, ok := lookupParam(name); ok {
		return v
	}
	return def
}
