package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var defaultSizes = []int{1, 10, 20, 50, 100, 250, 500, 750, 1000, 1320, 5000, 10000}

const maxN = NMAX

var (
	in      = bufio.NewScanner(os.Stdin)
	base    ArrSesi
	nBase   int
	source  string
	results []Result
)

func ask(prompt string) string {
	fmt.Print(prompt)
	if !in.Scan() {
		fmt.Println()
		os.Exit(0)
	}
	return strings.TrimSpace(in.Text())
}

func askInt(prompt string, lo, hi int) int {
	for {
		v, err := strconv.Atoi(ask(prompt))
		if err == nil && v >= lo && v <= hi {
			return v
		}
		fmt.Printf("  Masukkan angka %d..%d\n", lo, hi)
	}
}

func askMode() int {
	return askInt("Algoritma [1] Iteratif [2] Rekursif [3] Bandingkan: ", 1, 3)
}

func load(path string) {
	n, skipped, err := LoadCSV(path, &base)
	if err != nil {
		fmt.Println("CSV tidak dapat dibaca:", err)
		fmt.Println(">> Memakai DATA SINTETIS (hanya uji coba, JANGAN dipakai di laporan).")
		Synthetic(&base, 1320)
		nBase, source = 1320, "SINTETIS"
	} else {
		nBase, source = n, "Kaggle"
		fmt.Printf("Terbaca %d sesi dari %s (%d baris dilewati)\n", n, path, skipped)
	}
	results = nil
}

func main() {
	path := "ev_charging_patterns.csv"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	load(path)
	for {
		fmt.Printf("\n=== COUNTING SORT JAM PENGISIAN EV (sumber: %s) ===\n", source)
		fmt.Println("1. Uji satu ukuran input")
		fmt.Println("2. Benchmark multi-ukuran, 3 skenario")
		fmt.Println("3. Grafik ASCII hasil terakhir")
		fmt.Println("4. Distribusi sesi per jam & peak hour")
		fmt.Println("5. Ekspor CSV")
		fmt.Println("6. Muat file CSV lain")
		fmt.Println("7. Cek jumlah operasi dasar C(n)")
		fmt.Println("0. Keluar")
		switch askInt("Pilih: ", 0, 7) {
		case 0:
			return
		case 1:
			single()
		case 2:
			benchmark()
		case 3:
			printChart(results)
		case 4:
			printHours(&base, nBase)
		case 5:
			export()
		case 6:
			load(ask("Path CSV: "))
		case 7:
			printOps(&base, nBase)
		}
	}
}

func single() {
	mode := askMode()
	n := askInt(fmt.Sprintf("Ukuran input n (1..%d): ", maxN), 1, maxN)
	sc := Scenarios[askInt("Skenario [1] acak [2] naik [3] turun: ", 1, 3)-1]
	Prepare(&base, nBase, n, sc, &work)
	results = []Result{Measure(&work, n, sc, mode)}
	printTable(results)

	sortFn := SortFunc(CountingSortIterative)
	if mode == 2 {
		sortFn = CountingSortRecursive
	}
	sortFn(&work, n, &sorted)
	fmt.Println("\nContoh 10 record pertama hasil urut:")
	fmt.Println("Jam | Baris | User ID    | Stasiun")
	for i := 0; i < n && i < 10; i++ {
		s := sorted[i]
		fmt.Printf("%3d | %5d | %-10s | %s\n", s.Hour, s.Row, s.UserID, s.StationID)
	}
}

func benchmark() {
	mode := askMode()
	sizes := defaultSizes
	if s := ask("Daftar n dipisah koma (Enter = default): "); s != "" {
		var custom []int
		for _, p := range strings.Split(s, ",") {
			v, err := strconv.Atoi(strings.TrimSpace(p))
			if err != nil || v < 1 || v > maxN {
				fmt.Println("Input tidak valid:", p)
				return
			}
			custom = append(custom, v)
		}
		sizes = custom
	}
	results = nil
	for _, sc := range Scenarios {
		for _, n := range sizes {
			fmt.Printf("\rMengukur %-5s n=%-8d", sc, n)
			Prepare(&base, nBase, n, sc, &work)
			results = append(results, Measure(&work, n, sc, mode))
		}
	}
	fmt.Println()
	printTable(results)
	printChart(results)
	export()
}

func export() {
	if err := ExportHours("hour_distribution.csv", source, &base, nBase); err != nil {
		fmt.Println("Gagal ekspor distribusi:", err)
	} else {
		fmt.Println("Tersimpan: hour_distribution.csv")
	}
	if len(results) == 0 {
		fmt.Println("Belum ada hasil benchmark untuk diekspor.")
		return
	}
	if err := ExportResults("benchmark_results.csv", results); err != nil {
		fmt.Println("Gagal ekspor:", err)
		return
	}
	fmt.Println("Tersimpan: benchmark_results.csv")
}
