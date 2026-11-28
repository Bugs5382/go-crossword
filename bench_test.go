package crossword

/*
Apache License 2.0

Copyright 2026 Shane

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestBenchTable prints how often and how fast each preset fills, so presets
// can be tuned. It runs only with CROSSWORD_BENCH=1 (see `task bench`) and
// needs CROSSWORD_BENCH_LIST, a file of lines "word" or "word commonness".
// Optional: CROSSWORD_BENCH_RUNS (seeds per row, default 6),
// CROSSWORD_BENCH_TIMEOUT (seconds per run, default 20) and
// CROSSWORD_BENCH_SHARES (comma list of CommonShare values to sweep).
func TestBenchTable(t *testing.T) {
	if os.Getenv("CROSSWORD_BENCH") != "1" {
		t.Skip("set CROSSWORD_BENCH=1 and CROSSWORD_BENCH_LIST=<file> to run the bench")
	}
	path := os.Getenv("CROSSWORD_BENCH_LIST")
	if path == "" {
		t.Fatal("CROSSWORD_BENCH_LIST is not set")
	}
	words := benchList(t, path)
	runs := envInt("CROSSWORD_BENCH_RUNS", 6)
	timeout := time.Duration(envInt("CROSSWORD_BENCH_TIMEOUT", 20)) * time.Second
	shares := []float64{0}
	if v := os.Getenv("CROSSWORD_BENCH_SHARES"); v != "" {
		shares = nil
		for _, f := range strings.Split(v, ",") {
			x, err := strconv.ParseFloat(strings.TrimSpace(f), 64)
			if err != nil {
				t.Fatal(err)
			}
			shares = append(shares, x)
		}
	}

	fmt.Printf("%-6s %-7s %-6s %-8s %-8s %-9s %-10s %s\n", "preset", "size", "share", "solved", "median", "density", "mean pct", "slowest")
	for _, pr := range Presets() {
		for _, share := range shares {
			p := pr
			if share > 0 {
				p.CommonShare = share
			}
			var times []time.Duration
			var dens, pct float64
			solved := 0
			for seed := uint64(1); seed <= uint64(runs); seed++ {
				ctx, cancel := context.WithTimeout(context.Background(), timeout)
				start := time.Now()
				puz, err := Generate(ctx, words, p.Options(seed))
				cancel()
				times = append(times, time.Since(start))
				if err != nil {
					continue
				}
				if ps := Validate(puz, words, Rules{MinWordLen: 3, FullyCrossed: true, Connected: true, Symmetric: p.Symmetric}); len(ps) != 0 {
					t.Fatalf("%s seed %d: invalid puzzle: %+v", p.Name, seed, ps[0])
				}
				solved++
				dens += puz.Density
				pct += Score(puz, words).MeanPercentile
			}
			sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
			d, m := "-", "-"
			if solved > 0 {
				d, m = fmt.Sprintf("%.3f", dens/float64(solved)), fmt.Sprintf("%.3f", pct/float64(solved))
			}
			fmt.Printf("%-6s %-7s %-6.2f %-8s %-8s %-9s %-10s %s\n", p.Name, fmt.Sprintf("%dx%d", p.Rows, p.Cols), p.CommonShare,
				fmt.Sprintf("%d/%d", solved, runs), times[len(times)/2].Round(time.Millisecond), d, m, times[len(times)-1].Round(time.Millisecond))
		}
	}
}

func benchList(t *testing.T, path string) *WordList {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var es []Entry
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		parts := strings.Fields(sc.Text())
		if len(parts) == 0 {
			continue
		}
		e := Entry{Word: parts[0]}
		if len(parts) > 1 {
			if e.Commonness, err = strconv.Atoi(parts[1]); err != nil {
				t.Fatalf("bad commonness in %q", sc.Text())
			}
		}
		es = append(es, e)
	}
	l, err := NewWordList(es)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func envInt(name string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(name)); err == nil && v > 0 {
		return v
	}
	return def
}
