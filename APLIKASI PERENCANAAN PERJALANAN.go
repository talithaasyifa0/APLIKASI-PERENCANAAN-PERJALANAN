package main

import "fmt"

func main() {
	var nama, tujuan, transportasi, pilihan string
	var jumlahOrang, jumlahHari, pilihanMenu int
	var biayaTransportasi, biayaHotel, biayaMakan, biayaWisata, biayaPerOrang, totalBiaya, anggaran float64
	var cukup bool = false

	for pilihanMenu != 2 {
		fmt.Println("================================")
		fmt.Println("APLIKASI PERENCANAAN PERJALANAN")
		fmt.Println("================================")
		fmt.Println("1. Buat Rencana Perjalanan")
		fmt.Println("2. Keluar")

		fmt.Print("Pilih menu: ")
		fmt.Scan(&pilihanMenu)

		if pilihanMenu == 1 {
			fmt.Print("Masukkan nama: ")
			fmt.Scan(&nama)

			fmt.Print("Masukkan tujuan: ")
			fmt.Scan(&tujuan)

			fmt.Print("Jumlah orang: ")
			fmt.Scan(&jumlahOrang)

			fmt.Print("Jumlah hari: ")
			fmt.Scan(&jumlahHari)

			fmt.Println("Pilih transportasi:")
			fmt.Println("1. Bus - Rp150.000")
			fmt.Println("2. Kereta - Rp250.000")
			fmt.Println("3. Pesawat - Rp750.000")
			fmt.Println("4. Mobil pribadi - Rp300.000")

			fmt.Print("Pilihan: ")
			fmt.Scan(&pilihan)

			if pilihan == "1" {
				transportasi = "Bus"
				biayaTransportasi = 150000

			} else if pilihan == "2" {
				transportasi = "Kereta"
				biayaTransportasi = 250000

			} else if pilihan == "3" {
				transportasi = "Pesawat"
				biayaTransportasi = 750000

			} else if pilihan == "4" {
				transportasi = "Mobil pribadi"
				biayaTransportasi = 300000

			} else {
				fmt.Println("Transportasi Tidak valid")
				transportasi = "Tidak Valid"
				biayaTransportasi = 0
			}
			biayaTransportasi *= float64(jumlahOrang)

			fmt.Print("Biaya hotel per malam: Rp")
			fmt.Scan(&biayaHotel)
			biayaHotel *= float64(jumlahHari - 1)

			fmt.Print("Biaya makan per orang per hari: Rp")
			fmt.Scan(&biayaMakan)
			biayaMakan *= float64(jumlahOrang * jumlahHari)

			biayaWisata = 0
			fmt.Print("Berapa jenis biaya wisata tambahan? ")
			var jumlahWisata, i int
			fmt.Scan(&jumlahWisata)
			for i = 1; i <= jumlahWisata; i++ {
				var biaya float64
				fmt.Print("Masukkan biaya wisata ke-", i, ": Rp")
				fmt.Scan(&biaya)
				biayaWisata += biaya
			}

			totalBiaya = biayaTransportasi +
				biayaHotel + biayaMakan + biayaWisata
			biayaPerOrang = totalBiaya / float64(jumlahOrang)

			fmt.Print("Masukkan anggaran: Rp")
			fmt.Scan(&anggaran)
			if totalBiaya <= anggaran {
				cukup = true
			} else {
				cukup = false
			}

			fmt.Println("================================")
			fmt.Println("       RENCANA PERJALANAN")
			fmt.Println("================================")

			fmt.Println("Nama:", nama)
			fmt.Println("Tujuan:", tujuan)
			fmt.Println("Jumlah orang:", jumlahOrang)
			fmt.Println("Jumlah hari:", jumlahHari)
			fmt.Println("Transportasi:", transportasi)

			fmt.Println("\nRINCIAN BIAYA")
			fmt.Printf("Transportasi: Rp%.0f\n", biayaTransportasi)
			fmt.Printf("Hotel: Rp%.0f\n", biayaHotel)
			fmt.Printf("Makan: Rp%.0f\n", biayaMakan)
			fmt.Printf("Wisata: Rp%.0f\n", biayaWisata)
			fmt.Printf("Total biaya: Rp%.0f\n", totalBiaya)
			fmt.Printf("Biaya per orang: Rp%.0f\n", biayaPerOrang)

			if cukup {
				fmt.Println("Anggaran mencukupi!")
				fmt.Printf("Sisa anggaran: Rp%.0f\n", anggaran-totalBiaya)
			} else {
				fmt.Println("Anggaran tidak mencukupi!")
				fmt.Printf("Kekurangan: Rp%.0f\n", totalBiaya-anggaran)
			}

		} else if pilihanMenu == 2 {

			fmt.Println("Terima kasih telah menggunakan aplikasi!")

		} else {

			fmt.Println("Pilihan menu tidak tersedia!")
		}
	}

}