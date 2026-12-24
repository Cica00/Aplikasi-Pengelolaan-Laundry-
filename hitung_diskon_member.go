package main

func HitungDiskonMember(isMember int, biayaKenaDiskon float64) float64 {
	if isMember == 1 && biayaKenaDiskon > 0 {
		return biayaKenaDiskon * 0.10
	}
	return 0
}
