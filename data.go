package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

const seed = 42

var timeLayouts = []string{
	"2006-01-02 15:04:05", "2006-01-02 15:04", time.RFC3339,
	"2006-01-02T15:04:05", "1/2/2006 15:04", "1/2/2006 15:04:05",
}

// ParseHour mengubah timestamp menjadi jam 0..23.
func ParseHour(s string) (int, error) {
	s = strings.TrimSpace(s)
	for _, l := range timeLayouts {
		if t, err := time.Parse(l, s); err == nil {
			return t.Hour(), nil
		}
	}
	return 0, fmt.Errorf("format waktu tidak dikenal: %q", s)
}

// LoadCSV membaca dataset Kaggle. Baris tanpa waktu valid dilewati dan dihitung.
func LoadCSV(path string, data *ArrSesi) (n, skipped int, err error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	header, err := r.Read()
	if err != nil {
		return 0, 0, err
	}
	col := map[string]int{}
	for i, h := range header {
		col[strings.TrimSpace(strings.TrimPrefix(h, "\ufeff"))] = i
	}
	if _, ok := col["Charging Start Time"]; !ok {
		return 0, 0, errors.New(`kolom "Charging Start Time" tidak ditemukan`)
	}
	get := func(rec []string, name string) string {
		if i, ok := col[name]; ok && i < len(rec) {
			return rec[i]
		}
		return ""
	}
	for row := 1; n < NMAX; row++ {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return 0, skipped, err
		}
		h, err := ParseHour(get(rec, "Charging Start Time"))
		if err != nil {
			skipped++
			continue
		}
		energy, err := strconv.ParseFloat(get(rec, "Energy Consumed (kWh)"), 64)
		if err != nil || energy != energy { // kosong atau NaN
			energy = 0
		}
		data[n] = ChargingSession{row, get(rec, "User ID"), get(rec, "Charging Station ID"), energy, h}
		n++
	}
	if n == 0 {
		return 0, skipped, errors.New("tidak ada baris valid")
	}
	return n, skipped, nil
}

// Synthetic mengisi data buatan (HANYA untuk uji coba, bukan laporan).
func Synthetic(d *ArrSesi, n int) {
	rng := rand.New(rand.NewSource(seed))
	for i := 0; i < n; i++ {
		d[i] = ChargingSession{i + 1, fmt.Sprintf("SYN_%d", i+1), "SYN", 5 + rng.Float64()*70, rng.Intn(K)}
	}
}

var Scenarios = [3]string{"acak", "naik", "turun"}

// Prepare mengisi d dengan n data. Data diacak dengan seed tetap; jika n
// melebihi jumlah data, sisanya diambil acak dengan pengembalian.
func Prepare(base *ArrSesi, nBase, n int, scenario string, d *ArrSesi) {
	rng := rand.New(rand.NewSource(seed))
	perm := rng.Perm(nBase)
	for i := 0; i < n; i++ {
		if i < nBase {
			d[i] = base[perm[i]]
		} else {
			d[i] = base[rng.Intn(nBase)]
		}
	}
	switch scenario {
	case "naik":
		sort.SliceStable(d[:n], func(i, j int) bool { return d[i].Hour < d[j].Hour })
	case "turun":
		sort.SliceStable(d[:n], func(i, j int) bool { return d[i].Hour > d[j].Hour })
	}
}
