package main

import (
	"sort"
	"testing"
)

var sample, input, orig, out ArrSesi

func TestBothMatchStableSort(t *testing.T) {
	Synthetic(&sample, 500)
	for _, n := range [6]int{0, 1, 2, 10, 500, 5000} {
		for _, sc := range Scenarios {
			Prepare(&sample, 500, n, sc, &input)
			orig = input
			want := orig
			sort.SliceStable(want[:n], func(i, j int) bool { return want[i].Hour < want[j].Hour })
			for name, f := range map[string]SortFunc{"iter": CountingSortIterative, "rec": CountingSortRecursive} {
				f(&input, n, &out)
				for i := 0; i < n; i++ {
					if out[i] != want[i] {
						t.Fatalf("%s salah: n=%d %s", name, n, sc)
					}
				}
				if input != orig {
					t.Fatalf("%s mengubah input", name)
				}
			}
		}
	}
}

func TestParseHour(t *testing.T) {
	for s, want := range map[string]int{"2024-01-01 00:00:00": 0, "2024-02-24 23:00:00": 23, "1/5/2024 14:30": 14} {
		if got, err := ParseHour(s); err != nil || got != want {
			t.Fatalf("%s: %d %v", s, got, err)
		}
	}
	if _, err := ParseHour("abc"); err == nil {
		t.Fatal("seharusnya error")
	}
}

func TestBasicOperationCount(t *testing.T) {
	for _, n := range [4]int{0, 1, 10, 1320} {
		Synthetic(&input, n)
		want := 2*n + K - 1
		if got := opsIterative(&input, n); got != want {
			t.Errorf("iteratif n=%d: %d, ingin %d", n, got, want)
		}
		if got := opsRecursive(&input, n); got != want {
			t.Errorf("rekursif n=%d: %d, ingin %d", n, got, want)
		}
	}
}
