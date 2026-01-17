package main

import(
	"fmt"
)

func main () {
	var Harga_Per_Unit float64
	var Jumlah_Unit_Terjual float64
	var Biaya_Operasional float64
	var Pendapatan_Sebelum_Pajak float64

	const HPP float64 = 10
	const Bunga float64 = 2.5
	const Pajak_yang_Dibayar float64 = 1000


	fmt.Print("Masukkan harga barang per unit: ")
	fmt.Scan(&Harga_Per_Unit)

	fmt.Print("Masukkan Jumlah Unit Terjual: ")
	fmt.Scan(&Jumlah_Unit_Terjual)

	fmt.Print("Masukkan Biaya Operasional: ")
	fmt.Scan(&Biaya_Operasional)

	fmt.Print("Masukkan Pendapatan Sebelum Pajak: ")
	fmt.Scan(&Pendapatan_Sebelum_Pajak)

	revenue := Harga_Per_Unit * Jumlah_Unit_Terjual

	hppTotal := HPP * Jumlah_Unit_Terjual
	bungaCost := revenue * Bunga / 100
	totalExpenses := Biaya_Operasional + (HPP + Jumlah_Unit_Terjual)

	if  Pendapatan_Sebelum_Pajak == 0 {
		fmt.Println("Pendapatan Sebelum Pajak Tidak Bisa 0")
		return
	}

	taxRate := Pajak_yang_Dibayar/Pendapatan_Sebelum_Pajak * 100


	fmt.Println(revenue)

	fmt.Println(taxRate)

	fmt.Println(hppTotal)
	fmt.Println(bungaCost)
	fmt.Println(totalExpenses)
}