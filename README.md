# Tubes AKA: Counting Sort Jam Pengisian EV

## Cara menjalankan (lakukan berurutan)
1. Pasang Go 1.21+ (https://go.dev/dl), cek dengan `go version`.
2. Unduh dataset Kaggle, ganti nama menjadi `ev_charging_patterns.csv`, taruh di folder ini.
3. `go test ./...`  (harus `ok`)
4. `go run .`  (atau `go run . path/ke/file.csv`)
5. Menu 4: cek distribusi per jam. Menu 2, pilih 3, Enter: benchmark + ekspor CSV.
6. `pip install matplotlib` lalu `python plot.py`.

Jika CSV tidak ada, program memakai data SINTETIS (hanya uji coba; grafik diberi tanda).

## Tahap 1: Pemetaan masalah dan struktur data
- `"2024-01-01 13:00:00"` -> `time.Parse("2006-01-02 15:04:05", s)` -> `t.Hour()` = 13 (kunci 0..23, k=24). Baris yang gagal dibaca dilewati dan dihitung.
- Struct `ChargingSession{Row, UserID, StationID, EnergyKWh, Hour}`. `Row` membuktikan stabilitas.
- Skenario: `acak` (data asli diacak, seed 42), `naik`, `turun`. Urutan asli berkas kronologis (jam berulang), bukan acak.
- Ukuran: 1, 10, 20, 50, 100, 250, 500, 750, 1000, 1320, serta 5000 dan 10000 (oversampling, hanya untuk tren running time).

## Eksperimen yang stabil
- Laptop dicolok listrik, mode performa, tutup browser/IDE berat.
- Jalankan benchmark 3 kali; jika selisih besar (mis. >15%), ulangi. Pakai satu run yang sama untuk tabel dan grafik.
- Catat prosesor, RAM, OS, versi Go di laporan.
- Jangan mengubah kode di antara run yang dibandingkan.

## Struktur kode
`sort.go` algoritma, `data.go` CSV dan skenario, `bench.go` pengukuran dan ekspor, `ui.go` tabel/grafik ASCII, `main.go` menu, `sort_test.go` uji kebenaran dan stabilitas, `plot.py` grafik laporan.
