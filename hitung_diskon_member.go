package main

// Flowgorithm: HitungDiskonMember
func HitungDiskonMember(isMember int, opsiMember int, biayaKiloan float64) float64 {
	var diskon float64
	if isMember == 1 && opsiMember != 4 {
		diskon = biayaKiloan * 0.10
	} else {
		diskon = 0
	}
	return diskon
}
