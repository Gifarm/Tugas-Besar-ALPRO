package main

import "fmt"

const NMAX int = 100

type Tanggal struct{ hari, bulan, tahun int }

type Kamar struct {
	nomor, tipe, fasilitas, status string
	harga                          int
}

type Penghuni struct {
	nama, identitas, telepon, alamat, nomorKamar string
	tglMasuk                                     Tanggal
	lama, total                                  int
}

type tabKamar    [NMAX]Kamar
type tabPenghuni [NMAX]Penghuni

func tampilMenu() {
	fmt.Println("=== SISTEM MANAJEMEN KOS ===")
	fmt.Println("1. Tambah Kamar")
	fmt.Println("2. Hapus Kamar")
	fmt.Println("3. Tampilkan Data")
	fmt.Println("0. Keluar")
}

func main() {
	var K tabKamar
	var P tabPenghuni
	var nk, np, pilih int
	pilih = -1
	for pilih != 0 {
		fmt.Println()
		tampilMenu()
		fmt.Print("Pilih menu: ")
		fmt.Scan(&pilih)
		// switch-case dikasih di progres 1.2
	}
	fmt.Println("Terima kasih.")
}