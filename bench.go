package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strconv"
	"time"
)

const (
	minReps   = 100                  // minimal pengulangan per sampel
	samples   = 7                    // jumlah sampel; diambil median
	minSample = 5 * time.Millisecond // agar tidak kalah oleh resolusi timer
)

// Result menyimpan rata-rata waktu per pemanggilan (ns). 0 berarti tidak diukur.
type Result struct {
	Scenario  string
	N         int
	Iter, Rec float64
}

// Array statis untuk data uji dan hasil urut.
var work, sorted ArrSesi

func timeReps(f SortFunc, d *ArrSesi, n, reps int) time.Duration {
	start := time.Now()
	for i := 0; i < reps; i++ {
		f(d, n, &sorted)
	}
	return time.Since(start)
}

func calibrate(f SortFunc, d *ArrSesi, n int) int {
	reps := minReps
	for timeReps(f, d, n, reps) < minSample {
		reps *= 2
	}
	return reps
}

func median(x []float64) float64 {
	slices.Sort(x) // hanya untuk statistik, di luar pengukuran
	return x[len(x)/2]
}

// Measure hanya mengukur fungsi sort. mode: 1=iteratif, 2=rekursif, 3=keduanya.
func Measure(d *ArrSesi, n int, scenario string, mode int) Result {
	res := Result{Scenario: scenario, N: n}
	funcs := []SortFunc{CountingSortIterative, CountingSortRecursive}
	var times [2][]float64
	var reps [2]int
	for i, f := range funcs {
		if mode&(1<<i) != 0 {
			reps[i] = calibrate(f, d, n) // sekaligus pemanasan (termasuk stack)
		}
	}
	for s := 0; s < samples; s++ {
		for j := 0; j < 2; j++ {
			i := (s + j) % 2 // urutan bergantian agar adil
			if mode&(1<<i) == 0 {
				continue
			}
			runtime.GC()
			t := timeReps(funcs[i], d, n, reps[i])
			times[i] = append(times[i], float64(t.Nanoseconds())/float64(reps[i]))
		}
	}
	if mode&1 != 0 {
		res.Iter = median(times[0])
	}
	if mode&2 != 0 {
		res.Rec = median(times[1])
	}
	return res
}

func num(v float64) string {
	if v == 0 {
		return ""
	}
	return strconv.FormatFloat(v, 'f', 2, 64)
}

func (r Result) ratio() float64 {
	if r.Iter == 0 {
		return 0
	}
	return r.Rec / r.Iter
}

func writeCSV(path string, rows [][]string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	if err := w.WriteAll(rows); err != nil {
		return err
	}
	return f.Close()
}

// ExportResults menulis benchmark_results.csv.
func ExportResults(path string, rs []Result) error {
	rows := [][]string{{"scenario", "n", "iter_ns", "rec_ns", "ratio"}}
	for _, r := range rs {
		rows = append(rows, []string{r.Scenario, strconv.Itoa(r.N), num(r.Iter), num(r.Rec), num(r.ratio())})
	}
	return writeCSV(path, rows)
}

// ExportHours menulis distribusi per jam untuk grafik batang.
func ExportHours(path, source string, data *ArrSesi, n int) error {
	freq, energy := HourStats(data, n)
	rows := [][]string{{"hour", "sessions", "energy_kwh", "source"}}
	for h := 0; h < K; h++ {
		rows = append(rows, []string{strconv.Itoa(h), strconv.Itoa(freq[h]), fmt.Sprintf("%.2f", energy[h]), source})
	}
	return writeCSV(path, rows)
}
