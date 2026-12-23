package main

import "fmt"

// Flowgorithm: CetakStruk
func CetakStruk(nama string, namaLayanan string, estimasi string, berat float64, tarif float64, pakaiKuota int, kuotaTerpakai float64, sisaKuotaBaru float64, kelebihanKg float64, biayaKiloan float64, rincianItem string, biayaItem float64, subtotal float64, ketDiskon string, diskon float64, jarak float64, biayaAntar float64, total float64) {
	var kelipatan int
	fmt.Println("=== STRUK LAUNDRY ===")
	fmt.Println(fmt.Sprint("Nama: ", nama))
	fmt.Println(fmt.Sprint("Layanan: ", namaLayanan))
	if namaLayanan != "Tidak ada" {
		fmt.Println(fmt.Sprint("Estimasi: ", estimasi))
		if pakaiKuota == 1 {
			fmt.Println(fmt.Sprint("Berat: ", berat, " kg | Kuota terpakai: ", kuotaTerpakai, " kg"))
			fmt.Println(fmt.Sprint("Sisa kuota baru: ", sisaKuotaBaru, " kg (unlimited sampai kuota habis)"))
			if kelebihanKg > 0 {
				fmt.Println(fmt.Sprint("Kelebihan: ", kelebihanKg, " kg (Rp7000/kg)"))
			}
		} else {
			fmt.Println(fmt.Sprint("Berat/Kuota: ", berat, " kg | Tarif normal: Rp", tarif, "/kg"))
		}
		fmt.Println(fmt.Sprint("Biaya kiloan (normal): Rp", biayaKiloan))
	}
	if rincianItem != "" {
		fmt.Println(fmt.Sprint("Item khusus: ", rincianItem))
		fmt.Println(fmt.Sprint("Biaya item: Rp", biayaItem))
	}
	fmt.Println(fmt.Sprint("Subtotal: Rp", subtotal))
	fmt.Println(fmt.Sprint("Promo/Diskon: ", ketDiskon))
	fmt.Println(fmt.Sprint("Diskon: Rp", diskon))
	if jarak > 0 {
		kelipatan = int((biayaAntar - 7000) / 2000)
		fmt.Println(fmt.Sprint("Jarak: ", jarak, " km (+", kelipatan, " x 5 km)"))
	}
	fmt.Println(fmt.Sprint("Biaya antar-jemput: Rp", biayaAntar))
	fmt.Println(fmt.Sprint("TOTAL BAYAR: Rp", total))
}
