package main

import "fmt"

func CetakStruk(nama, namaLayanan, estimasi string, berat, tarif float64, pakaiKuota int, kuotaTerpakai, sisaKuotaBaru, kelebihanKg, biayaPaket, biayaKiloan, biayaKiloanBersih float64, rincianItem string, biayaItem, subtotal float64, ketDiskon string, diskon, jarak, biayaAntar, total float64) {
	fmt.Println("=== STRUK LAUNDRY ===")
	fmt.Println("Nama:", nama)
	fmt.Println("Layanan:", namaLayanan)
	if namaLayanan != "Tidak ada" {
		fmt.Println("Estimasi:", estimasi)
		if pakaiKuota == 1 {
			fmt.Println("Kuota awal:", kuotaTerpakai+sisaKuotaBaru, "kg")
			fmt.Println("Berat:", berat, "kg | Kuota terpakai:", kuotaTerpakai, "kg")
			fmt.Println("Sisa kuota baru:", sisaKuotaBaru, "kg (unlimited sampai kuota habis)")
			if kelebihanKg > 0 {
				fmt.Println("Kelebihan:", kelebihanKg, "kg (Rp7000/kg)")
			}
		} else {
			fmt.Println("Berat:", berat, "kg | Tarif: Rp", tarif, "/kg")
		}
		if biayaPaket > 0 {
			fmt.Println("Harga paket member: Rp", biayaPaket)
		}
		fmt.Println("Biaya laundry kiloan (normal): Rp", biayaKiloan)
		fmt.Println("Promo/Diskon:", ketDiskon)
		fmt.Println("Diskon (khusus kiloan): -Rp", diskon)
		fmt.Println("Biaya laundry kiloan (setelah diskon): Rp", biayaKiloanBersih)
	} else {
		fmt.Println("Promo/Diskon:", ketDiskon)
	}
	if rincianItem != "" {
		fmt.Println("Item khusus (tanpa diskon):", rincianItem)
		fmt.Println("Biaya item khusus: Rp", biayaItem)
	}
	fmt.Println("Subtotal (paket + kiloan + item): Rp", subtotal)
	if jarak > 0 {
		kelipatan := int((biayaAntar - 7000) / 2000)
		fmt.Println("Jarak:", jarak, "km (+", kelipatan, "x 5 km)")
	}
	fmt.Println("Biaya antar-jemput: Rp", biayaAntar)
	fmt.Println("TOTAL BAYAR: Rp", total)
}go 