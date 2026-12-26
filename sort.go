package main

// K adalah jumlah kemungkinan kunci: jam 0..23.
const K = 24

// NMAX adalah kapasitas array data.
const NMAX = 100000

// ChargingSession adalah satu record sesi pengisian. Hour adalah kunci urut.
type ChargingSession struct {
	Row       int // nomor baris asal, dipakai untuk membuktikan stabilitas
	UserID    string
	StationID string
	EnergyKWh float64
	Hour      int // 0..23
}

// ArrSesi adalah array statis; jumlah elemen yang terisi disimpan terpisah (n).
type ArrSesi [NMAX]ChargingSession

// ArrJam menyimpan frekuensi atau posisi untuk setiap jam.
type ArrJam [K]int


type SortFunc func(a *ArrSesi, n int, out *ArrSesi)

func CountingSortIterative(a *ArrSesi, n int, out *ArrSesi) {
	var count ArrJam
	for i := 0; i < n; i++ {
		count[a[i].Hour]++
	}
	for h := 1; h < K; h++ {
		count[h] += count[h-1]
	}
	for i := n - 1; i >= 0; i-- {
		h := a[i].Hour
		count[h]--
		out[count[h]] = a[i]
	}
}

func CountingSortRecursive(a *ArrSesi, n int, out *ArrSesi) {
	var count ArrJam
	countRange(a, &count, 0, n-1)
	prefixRange(&count, 1, K-1)
	placeRange(a, out, &count, 0, n-1)
}

func countRange(a *ArrSesi, count *ArrJam, low, high int) {
	if low > high {
		return
	}
	count[a[low].Hour]++
	countRange(a, count, low+1, high)
}

func prefixRange(count *ArrJam, low, high int) {
	if low > high {
		return
	}
	count[low] += count[low-1]
	prefixRange(count, low+1, high)
}

// placeRange bergerak dari belakang (high) agar urutan tetap stabil.
func placeRange(a, out *ArrSesi, count *ArrJam, low, high int) {
	if low > high {
		return
	}
	h := a[high].Hour
	count[h]--
	out[count[h]] = a[high]
	placeRange(a, out, count, low, high-1)
}

// HourStats mengembalikan frekuensi dan total energi per jam.
func HourStats(a *ArrSesi, n int) (freq ArrJam, energy [K]float64) {
	for i := 0; i < n; i++ {
		freq[a[i].Hour]++
		energy[a[i].Hour] += a[i].EnergyKWh
	}
	return
}

// PeakHours mengisi semua jam berfrekuensi maksimum (menangani seri).
func PeakHours(freq ArrJam) (hours ArrJam, total, max int) {
	for h := 0; h < K; h++ {
		if freq[h] > max {
			max, total = freq[h], 0
		}
		if freq[h] == max && max > 0 {
			hours[total] = h
			total++
		}
	}
	return
}
