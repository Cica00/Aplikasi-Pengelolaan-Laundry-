package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func main() {
	var nama, namaLayanan, namaPaket, estimasi, namaItem, rincianItem, ketDiskon string
	var ulang, layanan, jenisMember, tujuanMember, isMember, pakaiKuota, pakaiSekarang, tambahItem, jenisItem, jumlahPcs, antarJemput int
	var berat, sisaKuota, kuotaAwal, kuotaTerpakai, sisaKuotaBaru, kelebihanKg, tarif, hargaPaket, biayaPaket, biayaKenaDiskon, biayaKiloan, biayaKiloanBersih, luasKarpet, hargaSatuan, subtotalItem, biayaItem, subtotal, diskon, jarak, biayaAntar, total float64
	ulang = 1
	for ulang == 1 {
		namaLayanan = "Tidak ada"
		namaPaket = ""
		estimasi = "-"
		rincianItem = ""
		ketDiskon = "Tidak ada (promo khusus member)"
		jenisMember = 0
		tujuanMember = 0
		isMember = 0
		pakaiKuota = 0
		pakaiSekarang = 0
		berat = 0
		sisaKuota = 0
		kuotaAwal = 0
		kuotaTerpakai = 0
		sisaKuotaBaru = 0
		kelebihanKg = 0
		tarif = 0
		hargaPaket = 0
		biayaPaket = 0
		biayaKenaDiskon = 0
		biayaKiloan = 0
		biayaKiloanBersih = 0
		biayaItem = 0
		subtotal = 0
		diskon = 0
		jarak = 0
		biayaAntar = 0
		total = 0
		fmt.Println("Masukkan nama pelanggan:")
		nama = bacaString()
		layanan = PilihMenu("Layanan: 1. Cuci&Setrika Reg (Rp7000/kg, 2-3hr) | 2. Cuci&Setrika Eks (Rp9500/kg, 1hr) | 3. Cuci&Lipat Reg (Rp6000/kg, 2-3hr) | 4. Cuci&Lipat Eks (Rp8500/kg, 1hr) | 5. Member Cuci&Setrika diskon 10% (Rp6300/kg) | 6. Tidak ada", 6)
		if layanan <= 4 {
			berat = InputPositif("Masukkan berat laundry (kg, harus > 0):")
			if layanan == 1 {
				namaLayanan = "Cuci & Setrika - Reguler"
				estimasi = "2-3 hari"
				tarif = 7000
			} else {
				if layanan == 2 {
					namaLayanan = "Cuci & Setrika - Ekspres"
					estimasi = "1 hari"
					tarif = 9500
				} else {
					if layanan == 3 {
						namaLayanan = "Cuci & Lipat - Reguler"
						estimasi = "2-3 hari"
						tarif = 6000
					} else {
						namaLayanan = "Cuci & Lipat - Ekspres"
						estimasi = "1 hari"
						tarif = 8500
					}
				}
			}
			biayaKiloan = berat * tarif
		} else {
			if layanan == 5 {
				isMember = 1
				tarif = 7000
				pakaiKuota = 1
				estimasi = "1-3 hari"
				jenisMember = PilihMenu("Pilih Member (diskon 10%, unlimited sampai kuota habis): 1. Silver Rp126000/20kg | 2. Gold Rp252000/40kg | 3. Platinum Rp630000/100kg", 3)
				if jenisMember == 1 {
					namaPaket = "Silver"
					kuotaAwal = 20
					hargaPaket = 126000
				} else {
					if jenisMember == 2 {
						namaPaket = "Gold"
						kuotaAwal = 40
						hargaPaket = 252000
					} else {
						namaPaket = "Platinum"
						kuotaAwal = 100
						hargaPaket = 630000
					}
				}
				tujuanMember = PilihMenu(fmt.Sprint("Pilih transaksi Member ", namaPaket, ": 1. Beli Paket Member | 2. Hanya Menggunakan Kuota Member"), 2)
				if tujuanMember == 1 {
					namaLayanan = fmt.Sprint("Member ", namaPaket, " - Beli Paket (kuota ", kuotaAwal, " kg, unlimited sampai kuota habis)")
					sisaKuota = kuotaAwal
					biayaPaket = hargaPaket
					pakaiSekarang = PilihMenu("Langsung pakai kuota untuk laundry hari ini? 1. Ya | 2. Tidak (simpan kuota)", 2)
					if pakaiSekarang == 1 {
						berat = InputPositif("Masukkan berat laundry yang dipakai (kg, harus > 0):")
					} else {
						berat = 0
					}
				} else {
					namaLayanan = fmt.Sprint("Member ", namaPaket, " - Pakai Kuota (Cuci & Setrika)")
					sisaKuota = InputKuota()
					berat = InputPositif("Masukkan berat laundry yang dipakai (kg, harus > 0):")
					biayaPaket = 0
				}
				if berat <= sisaKuota {
					kuotaTerpakai = berat
					sisaKuotaBaru = sisaKuota - berat
					kelebihanKg = 0
				} else {
					kuotaTerpakai = sisaKuota
					sisaKuotaBaru = 0
					kelebihanKg = berat - sisaKuota
				}
				biayaKenaDiskon = kuotaTerpakai * tarif
				biayaKiloan = biayaKenaDiskon + (kelebihanKg * 7000)
			} else {
				namaLayanan = "Tidak ada"
				biayaKiloan = 0
			}
		}
		if layanan == 6 {
			fmt.Println("Silakan tambah minimal 1 item satuan/karpet.")
			tambahItem = 1
		} else {
			tambahItem = PilihMenu("Tambah item satuan/karpet (tanpa diskon): 1. Ya | 2. Tidak", 2)
		}
		for tambahItem == 1 {
			jenisItem = PilihMenu("Item: 1. Bed Cover Single (30k) | 2. Bed Cover Double (35k) | 3. Selimut (30k) | 4. Sprei (8k) | 5. Boneka (20k) | 6. Tas (20k) | 7. Karpet (15k/m^2)", 7)
			if jenisItem == 7 {
				namaItem = "Karpet"
				hargaSatuan = 15000
				luasKarpet = InputPositif("Masukkan luas karpet (m^2, harus > 0):")
				subtotalItem = luasKarpet * hargaSatuan
				if rincianItem == "" {
					rincianItem = fmt.Sprint(namaItem, " (", luasKarpet, " m^2): Rp", subtotalItem)
				} else {
					rincianItem = fmt.Sprint(rincianItem, " | ", namaItem, " (", luasKarpet, " m^2): Rp", subtotalItem)
				}
			} else {
				if jenisItem == 1 {
					namaItem = "Bed Cover Single"
					hargaSatuan = 30000
				} else {
					if jenisItem == 2 {
						namaItem = "Bed Cover Double"
						hargaSatuan = 35000
					} else {
						if jenisItem == 3 {
							namaItem = "Selimut"
							hargaSatuan = 30000
						} else {
							if jenisItem == 4 {
								namaItem = "Sprei"
								hargaSatuan = 8000
							} else {
								if jenisItem == 5 {
									namaItem = "Boneka"
									hargaSatuan = 20000
								} else {
									namaItem = "Tas"
									hargaSatuan = 20000
								}
							}
						}
					}
				}
				jumlahPcs = int(InputPositif(fmt.Sprint("Masukkan jumlah ", namaItem, " (pcs, harus > 0):")))
				subtotalItem = float64(jumlahPcs) * hargaSatuan
				if rincianItem == "" {
					rincianItem = fmt.Sprint(namaItem, " (", jumlahPcs, " pcs): Rp", subtotalItem)
				} else {
					rincianItem = fmt.Sprint(rincianItem, " | ", namaItem, " (", jumlahPcs, " pcs): Rp", subtotalItem)
				}
			}
			biayaItem = biayaItem + subtotalItem
			tambahItem = PilihMenu("Tambah item lain: 1. Ya | 2. Tidak", 2)
		}
		diskon = HitungDiskonMember(isMember, biayaKenaDiskon)
		if diskon > 0 {
			ketDiskon = "Diskon Member 10% khusus laundry kiloan (Rp6300/kg)"
		} else {
			if isMember == 1 && berat == 0 {
				ketDiskon = "Beli paket member saja (belum ada laundry hari ini)"
			} else {
				if isMember == 1 && tujuanMember == 2 {
					ketDiskon = "Kuota member habis (tarif reguler Rp7000/kg)"
				} else {
					ketDiskon = "Tidak ada (promo khusus member)"
				}
			}
		}
		biayaKiloanBersih = biayaKiloan - diskon
		subtotal = biayaPaket + biayaKiloanBersih + biayaItem
		antarJemput = PilihMenu("Antar-jemput (5km Rp7000, +Rp2000/5km): 1. Ya | 2. Tidak", 2)
		if antarJemput == 1 {
			jarak = InputPositif("Masukkan jarak antar-jemput (km, harus > 0):")
			biayaAntar = HitungBiayaAntar(jarak)
		} else {
			jarak = 0
			biayaAntar = 0
		}
		total = subtotal + biayaAntar
		CetakStruk(nama, namaLayanan, estimasi, berat, tarif, pakaiKuota, kuotaTerpakai, sisaKuotaBaru, kelebihanKg, biayaPaket, biayaKiloan, biayaKiloanBersih, rincianItem, biayaItem, subtotal, ketDiskon, diskon, jarak, biayaAntar, total)
		ulang = PilihMenu("Transaksi baru: 1. Ya | 2. Tidak", 2)
	}
	fmt.Println("Terima kasih!")
}

var scanner = bufio.NewScanner(os.Stdin)

func bacaString() string {
	if !scanner.Scan() {
		os.Exit(0)
	}
	return strings.TrimSpace(scanner.Text())
}

func bacaInt() int {
	for {
		nilai, err := strconv.Atoi(bacaString())
		if err == nil {
			return nilai
		}
		fmt.Println("Masukkan bilangan bulat:")
	}
}

func bacaReal() float64 {
	for {
		nilai, err := strconv.ParseFloat(
			strings.ReplaceAll(bacaString(), ",", "."), 64,
		)
		if err == nil && !math.IsNaN(nilai) && !math.IsInf(nilai, 0) {
			return nilai
		}
		fmt.Println("Masukkan angka yang valid:")
	}
}