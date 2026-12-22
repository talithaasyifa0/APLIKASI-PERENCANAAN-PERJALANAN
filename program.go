
package main

import "fmt"

func main() {

    // Deklarasi variabel
    var nama string
    var tujuan string
    var transportasi string

    var jumlahOrang int
    var jumlahHari int
    var pilihan int
    var pilihanMenu int

    var biayaTransportasi float64
    var biayaHotel float64
    var biayaMakan float64
    var biayaWisata float64
    var totalBiaya float64
    var biayaPerOrang float64
    var anggaran float64

    var cukup bool = false

    // Perulangan menu (while loop)
    for pilihanMenu != 2 {

        fmt.Println("\n================================")
        fmt.Println("   APLIKASI PERENCANAAN PERJALANAN")
        fmt.Println("================================")
        fmt.Println("1. Buat Rencana Perjalanan")
        fmt.Println("2. Keluar")

        fmt.Print("Pilih menu: ")
        fmt.Scan(&pilihanMenu)

        if pilihanMenu == 1 {

            // Input data perjalanan
            fmt.Print("\nMasukkan nama: ")
            fmt.Scan(&nama)

            fmt.Print("\nMasukkan tujuan: ")
            fmt.Scan(&tujuan)

            fmt.Print("\nJumlah orang: ")
            fmt.Scan(&jumlahOrang)

            fmt.Print("\nJumlah hari: ")
            fmt.Scan(&jumlahHari)

            // Pilihan transportasi
            fmt.Println("\nPilih transportasi:")
            fmt.Println("1. Bus - Rp150.000")
            fmt.Println("2. Kereta - Rp250.000")
            fmt.Println("3. Pesawat - Rp750.000")
            fmt.Println("4. Mobil pribadi - Rp300.000")

            fmt.Print("\nPilihan: ")
            fmt.Scan(&pilihan)

            // Percabangan transportasi
            if pilihan == 1 {
                transportasi = "Bus"
                biayaTransportasi = 150000

            } else if pilihan == 2 {
                transportasi = "Kereta"
                biayaTransportasi = 250000

            } else if pilihan == 3 {
                transportasi = "Pesawat"
                biayaTransportasi = 750000

            } else if pilihan == 4 {
                transportasi = "Mobil pribadi"
                biayaTransportasi = 300000

            } else {
                transportasi = "Tidak valid"
                biayaTransportasi = 0
            }

            biayaTransportasi *= float64(jumlahOrang)

            // Biaya hotel
            fmt.Print("\nBiaya hotel per malam: Rp")
            fmt.Scan(&biayaHotel)

            biayaHotel *= float64(jumlahHari - 1)

            // Biaya makan
            fmt.Print("\nBiaya makan per orang per hari: Rp")
            fmt.Scan(&biayaMakan)

            biayaMakan *= float64(jumlahOrang * jumlahHari)

            // For loop biaya wisata
            biayaWisata = 0

            fmt.Print("\nBerapa jenis biaya wisata tambahan? ")
            var jumlahWisata int
            fmt.Scan(&jumlahWisata)

            for i := 1; i <= jumlahWisata; i++ {

                var biaya float643

                fmt.Print("Masukkan biaya wisata ke-", i, ": Rp")
                fmt.Scan(&biaya)

                biayaWisata += biaya
            }

            // Menghitung total biaya
            totalBiaya = biayaTransportasi +
                biayaHotel + biayaMakan + biayaWisata

            biayaPerOrang = totalBiaya / float64(jumlahOrang)

            // Input anggaran
            fmt.Print("\nMasukkan anggaran: Rp")
            fmt.Scan(&anggaran)

            if totalBiaya <= anggaran {
                cukup = true
            } else {
                cukup = false
            }

            // Menampilkan hasil
            fmt.Println("\n================================")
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

            // Status anggaran
            if cukup {
                fmt.Println("\nAnggaran mencukupi!")
                fmt.Printf("Sisa anggaran: Rp%.0f\n",
                    anggaran-totalBiaya)
            } else {
                fmt.Println("\nAnggaran tidak mencukupi!")
                fmt.Printf("Kekurangan: Rp%.0f\n",
                    totalBiaya-anggaran)
            }

        } else if pilihanMenu == 2 {

            fmt.Println("\nTerima kasih telah menggunakan aplikasi!")

        } else {

            fmt.Println("\nPilihan menu tidak tersedia!")
        }
    }
}
