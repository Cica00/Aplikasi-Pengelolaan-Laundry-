package main

import "fmt"

// Flowgorithm: InputKuota
func InputKuota() float64 {
	var sisaKuota float64
	fmt.Println("Masukkan sisa kuota member (kg, min 0):")
	sisaKuota = bacaReal()
	for sisaKuota < 0 {
		fmt.Println("Sisa kuota tidak boleh negatif.")
		sisaKuota = bacaReal()
	}
	return sisaKuota
}
