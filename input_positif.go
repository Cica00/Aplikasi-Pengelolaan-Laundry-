package main

import "fmt"
func InputPositif(pesan string) float64 {
	var nilai float64
	fmt.Println(pesan)
	nilai = bacaReal()
	for nilai <= 0 {
		fmt.Println("Nilai harus lebih dari 0. Coba lagi.")
		nilai = bacaReal()
	}
	return nilai
}
