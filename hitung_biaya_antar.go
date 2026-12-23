package main

// Flowgorithm: HitungBiayaAntar
func HitungBiayaAntar(jarak float64) float64 {
	var biayaAntar, sisaJarak float64
	biayaAntar = 7000
	sisaJarak = jarak - 5
	for sisaJarak > 0 {
		biayaAntar = biayaAntar + 2000
		sisaJarak = sisaJarak - 5
	}
	return biayaAntar
}
