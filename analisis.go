package main

import "fmt"

// Operasi dasar: pembaruan array count pada ketiga tahap
// (count[h]++, count[h] += count[h-1], count[h]--).
// Fungsi di file ini hanya untuk menghitung C(n) dan TIDAK ikut benchmark,
// sehingga penghitung tidak memengaruhi running time.

// opsIterative: C(n) = Σ(i=0..n-1) 1 + Σ(h=1..K-1) 1 + Σ(i=0..n-1) 1 = 2n + K - 1
func opsIterative(a *ArrSesi, n int) (c int) {
	var count ArrJam
	for i := 0; i < n; i++ {
		count[a[i].Hour]++
		c++
	}
	for h := 1; h < K; h++ {
		count[h] += count[h-1]
		c++
	}
	for i := n - 1; i >= 0; i-- {
		count[a[i].Hour]--
		c++
	}
	return c
}

// opsCount: H(0) = 0, H(n) = H(n-1) + 1  =>  H(n) = n
func opsCount(a *ArrSesi, count *ArrJam, n int) int {
	if n == 0 {
		return 0
	}
	c := opsCount(a, count, n-1)
	count[a[n-1].Hour]++
	return c + 1
}

// opsPrefix: P(0) = 0, P(i) = P(i-1) + 1  =>  P(K-1) = K - 1
func opsPrefix(count *ArrJam, i int) int {
	if i == 0 {
		return 0
	}
	c := opsPrefix(count, i-1)
	count[i] += count[i-1]
	return c + 1
}

// opsPlace: Q(0) = 0, Q(n) = Q(n-1) + 1  =>  Q(n) = n
func opsPlace(a *ArrSesi, count *ArrJam, n int) int {
	if n == 0 {
		return 0
	}
	count[a[n-1].Hour]--
	return 1 + opsPlace(a, count, n-1)
}

// opsRecursive: C(n) = H(n) + P(K-1) + Q(n) = 2n + K - 1
func opsRecursive(a *ArrSesi, n int) int {
	var count ArrJam
	return opsCount(a, &count, n) + opsPrefix(&count, K-1) + opsPlace(a, &count, n)
}

// printOps membandingkan hitungan program dengan rumus analisis matematis.
func printOps(base *ArrSesi, nBase int) {
	fmt.Println("\nOperasi dasar: pembaruan array count. Rumus: C(n) = 2n + K - 1, K = 24")
	fmt.Printf("%8s | %10s | %10s | %10s\n", "n", "Iteratif", "Rekursif", "Rumus")
	for _, n := range []int{1, 10, 100, 1000, 1320, 5000, 10000} {
		Prepare(base, nBase, n, "acak", &work)
		fmt.Printf("%8d | %10d | %10d | %10d\n", n, opsIterative(&work, n), opsRecursive(&work, n), 2*n+K-1)
	}
}
