package main

import (
	"fmt"
	"strings"
)

const barWidth = 40

func cell(v float64) string {
	if v == 0 {
		return "-"
	}
	return fmt.Sprintf("%.1f", v)
}

func printTable(rs []Result) {
	fmt.Printf("\n%-8s | %8s | %14s | %14s | %7s\n", "Skenario", "n", "Iteratif (ns)", "Rekursif (ns)", "Rasio")
	fmt.Println(strings.Repeat("-", 63))
	for _, r := range rs {
		fmt.Printf("%-8s | %8d | %14s | %14s | %7s\n", r.Scenario, r.N, cell(r.Iter), cell(r.Rec), cell(r.ratio()))
	}
}

func bar(v, max float64, ch string) string {
	if v == 0 || max == 0 {
		return ""
	}
	return strings.Repeat(ch, int(v/max*barWidth+0.999))
}

// printChart menggambar batang horizontal; skala linear per skenario.
func printChart(rs []Result) {
	if len(rs) == 0 {
		fmt.Println("Belum ada hasil. Jalankan menu 1 atau 2.")
		return
	}
	peak := map[string]float64{}
	for _, r := range rs {
		peak[r.Scenario] = max(peak[r.Scenario], r.Iter, r.Rec)
	}
	last := ""
	for _, r := range rs {
		if r.Scenario != last {
			last = r.Scenario
			fmt.Printf("\nRunning time skenario %s  (# iteratif, = rekursif)\n", last)
		}
		if r.Iter > 0 {
			fmt.Printf("%8d I |%-*s %.0f ns\n", r.N, barWidth, bar(r.Iter, peak[last], "#"), r.Iter)
		}
		if r.Rec > 0 {
			fmt.Printf("%8d R |%-*s %.0f ns\n", r.N, barWidth, bar(r.Rec, peak[last], "="), r.Rec)
		}
	}
}

func printHours(data *ArrSesi, n int) {
	freq, energy := HourStats(data, n)
	peaks, total, top := PeakHours(freq)
	fmt.Println("\nJam | Sesi | Energi (kWh) | Grafik sesi")
	for h := 0; h < K; h++ {
		fmt.Printf("%3d | %4d | %12.1f | %s\n", h, freq[h], energy[h], bar(float64(freq[h]), float64(top), "#"))
	}
	switch {
	case total == K:
		fmt.Printf("\nTidak ada jam sibuk: seluruh jam memiliki %d sesi (distribusi seragam).\n", top)
	case total > 1:
		fmt.Printf("\nPeak hour seri pada jam %v, masing-masing %d sesi.\n", peaks[:total], top)
	default:
		fmt.Printf("\nPeak hour: jam %02d.00 dengan %d sesi.\n", peaks[0], top)
	}
	best := 0
	for h := 1; h < K; h++ {
		if energy[h] > energy[best] {
			best = h
		}
	}
	fmt.Printf("Total energi tertinggi: jam %02d.00 (%.1f kWh).\n", best, energy[best])
}
