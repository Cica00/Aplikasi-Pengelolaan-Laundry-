package main

import (
	"fmt"
	"strings"
)
func PilihMenu(pesan string, batas int) int {
	var pilihan int
	fmt.Println(strings.ReplaceAll(pesan, " | ", "\n"))
	pilihan = bacaInt()
	for pilihan < 1 || pilihan > batas {
		fmt.Println("Pilihan tidak valid. Coba lagi.")
		pilihan = bacaInt()
	}
	return pilihan
}
