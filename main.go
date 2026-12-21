package main

import (
	"fmt"
	"os"
)

const NMAX int = 100

type Tanggal struct {
	hari, bulan, tahun int
}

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

// ============================================================
// HELPER INPUT (WAJIB ADA DI HARI 1)
// ============================================================

/*
 I.S.: -
 F.S.: mengembalikan angka bulat antara min..max, input diulang jika tidak valid
*/
func bacaAngka(prompt string, min, max int) int {
	var s string
	var x, i int
	var valid bool
	for !valid {
		fmt.Print(prompt)
		_, err := fmt.Scan(&s)
		if err != nil {
			os.Exit(0)
		}
		x = 0
		valid = len(s) > 0 && len(s) <= 9
		for i = 0; valid && i < len(s); i++ {
			if s[i] < '0' || s[i] > '9' {
				valid = false
			} else {
				x = x*10 + int(s[i]-'0')
			}
		}
		if valid && (x < min || x > max) {
			valid = false
		}
		if !valid {
			fmt.Printf("Input tidak valid, harus angka %d-%d\n", min, max)
		}
	}
	return x
}

/*
 I.S.: -
 F.S.: mengembalikan satu kata yang diketik pengguna (tanpa spasi)
*/
func bacaTeks(prompt string) string {
	var s string
	fmt.Print(prompt)
	fmt.Scan(&s)
	return s
}

// ============================================================
// DATA AWAL
// ============================================================

/*
 I.S.: T dan nKamar sembarang
 F.S.: T terisi 6 data awal kamar, nKamar = 6
*/
func isiDataAwalKamar(T *tabKamar, nKamar *int) {
	T[0] = Kamar{"K01", "Standard", "Kasur,Lemari,WiFi", "Terisi", 900000}
	T[1] = Kamar{"K02", "Standard", "Kasur,Lemari,WiFi", "Tersedia", 900000}
	T[2] = Kamar{"K03", "AC", "AC,Kasur,Meja,WiFi", "Dipesan", 1350000}
	T[3] = Kamar{"K04", "AC", "AC,Kasur,Meja,WiFi", "Terisi", 1350000}
	T[4] = Kamar{"K05", "VIP", "AC,KamarMandiDalam,TV", "Tersedia", 1850000}
	T[5] = Kamar{"K06", "Standard", "Kasur,Lemari", "Tersedia", 850000}
	*nKamar = 6
}

/*
 I.S.: P dan nPenghuni sembarang
 F.S.: P terisi 2 data awal penghuni, nPenghuni = 2
*/
func isiDataAwalPenghuni(P *tabPenghuni, nPenghuni *int) {
	P[0] = Penghuni{"Raka", "32730101", "0812345601", "Bandung", "K01",
		Tanggal{1, 8, 2026}, 5, 900000 * 5}
	P[1] = Penghuni{"Sinta", "32730102", "0812345602", "Cimahi", "K04",
		Tanggal{15, 9, 2026}, 3, 1350000 * 3}
	*nPenghuni = 2
}


// ============================================================
// TAMPIL TABEL
// ============================================================

/*
 I.S.: T terdefinisi berisi nKamar data kamar
 F.S.: Tabel data kamar ditampilkan
*/
func tampilTabelKamar(T tabKamar, nKamar int) {
	var i int
	var w string
	const garis = "+-----+--------+------------+--------------+--------------------------+------------+"

	fmt.Println()
	fmt.Println("                      === DAFTAR KAMAR KOS ===")
	fmt.Println(garis)
	fmt.Printf("| %-3s | %-6s | %-10s | %12s | %-24s | %-10s |\n",
		"No", "Nomor", "Tipe", "Harga/Bln", "Fasilitas", "Status")
	fmt.Println(garis)

	if nKamar == 0 {
		fmt.Printf("| %-86s |\n", "Belum ada data kamar.")
	} else {
		for i = 0; i < nKamar; i++ {
			// Warna ANSI sesuai status
			w = "\033[31m" // merah = Terisi
			if T[i].status == "Tersedia" {
				w = "\033[32m" // hijau
			} else if T[i].status == "Dipesan" {
				w = "\033[33m" // kuning
			}
			fmt.Printf("| %-3d | %-6s | %-10s | %12d | %-24s | %s%-10s\033[0m |\n",
				i+1, T[i].nomor, T[i].tipe, T[i].harga, T[i].fasilitas, w, T[i].status)
		}
	}

	fmt.Println(garis)
	fmt.Printf("Total kamar tercatat: %d\n", nKamar)
}


//Sequential Search 
func seqSearchKamar(T tabKamar, nKamar int, X string) int {
	var found int = -1
	var j int = 0
	for j < nKamar && found == -1 {
		if T[j].nomor == X {
			found = j
		}
		j = j + 1
	}
	return found
}


//function tambah data kamar menggunakan procedure
func tambahKamar(T *tabKamar, nKamar *int) {
	var d Kamar
	if *nKamar >= NMAX {
		fmt.Println("Data kamar penuh, kapasitas maksimal", NMAX)
		return
	}

	d.nomor = bacaTeks("Nomor kamar (contoh K07) : ")
	if seqSearchKamar(*T, *nKamar, d.nomor) != -1 {
		fmt.Println("Nomor kamar", d.nomor, "sudah terdaftar, gagal menambah")
		return
	}

	d.tipe = bacaTeks("Tipe (Standard/AC/VIP)     : ")
	d.fasilitas = bacaTeks("Fasilitas (tanpa spasi)      : ")
	d.harga = bacaAngka("Harga per bulan (Rp)         : ", 1, 100000000)
	d.status = "Tersedia"

	(*T)[*nKamar] = d
	*nKamar = *nKamar + 1
	fmt.Println("Kamar", d.nomor, "berhasil ditambahkan")
}

//function ubah data kamar menggunakan procedure
func ubahKamar(T *tabKamar, nKamar int) {
	var nomor string
	var idx int
	nomor = bacaTeks("Nomor kamar yang diubah : ")
	idx = seqSearchKamar(*T, nKamar, nomor)

	if idx == -1 {
		fmt.Println("Kamar dengan nomor", nomor, "tidak ditemukan")
		return
	}

	// Tampilkan data lama biar user tau dia ngubah apa
	fmt.Println("Data lama:", T[idx].tipe, "-", T[idx].harga, "-", T[idx].fasilitas)

	T[idx].tipe = bacaTeks("Tipe baru                  : ")
	T[idx].harga = bacaAngka("Harga baru (Rp)            : ", 1, 100000000)
	T[idx].fasilitas = bacaTeks("Fasilitas baru             : ")

	fmt.Println("Data kamar", nomor, "berhasil diubah")
}
/*
 I.S.: P terdefinisi berisi nPenghuni data penghuni
 F.S.: Tabel data penghuni ditampilkan
*/
func tampilTabelPenghuni(P tabPenghuni, nPenghuni int) {
	var i int
	const garis = "+-----+----------------+--------------+--------------+--------------+--------+--------------+------+--------------+"

	fmt.Println()
	fmt.Println("                              === DAFTAR PENGHUNI KOS ===")
	fmt.Println(garis)
	fmt.Printf("| %-3s | %-14s | %-12s | %-12s | %-12s | %-6s | %-12s | %4s | %12s |\n",
		"No", "Nama", "Identitas", "Telepon", "Alamat", "Kamar", "Tgl Masuk", "Lama", "Total (Rp)")
	fmt.Println(garis)

	if nPenghuni == 0 {
		fmt.Printf("| %-109s |\n", "Belum ada data penghuni.")
	} else {
		for i = 0; i < nPenghuni; i++ {
			fmt.Printf("| %-3d | %-14s | %-12s | %-12s | %-12s | %-6s | %02d/%02d/%04d | %4d | %12d |\n",
				i+1,
				P[i].nama,
				P[i].identitas,
				P[i].telepon,
				P[i].alamat,
				P[i].nomorKamar,
				P[i].tglMasuk.hari,
				P[i].tglMasuk.bulan,
				P[i].tglMasuk.tahun,
				P[i].lama,
				P[i].total,
			)
		}
	}

	fmt.Println(garis)
	fmt.Printf("Total penghuni aktif: %d\n", nPenghuni)
}

// ============================================================
// MENU
// ============================================================

func tampilMenu() {
	fmt.Println("+=================================================+")
	fmt.Printf("|%12s\033[36m%-37s\033[0m|\n", "", "SISTEM MANAJEMEN KOS")
	fmt.Println("+=================================================+")
	fmt.Printf("| %-24s %-22s |\n", "1. Tambah Kamar", "6. Ubah Penghuni")
	fmt.Printf("| %-24s %-22s |\n", "2. Ubah Kamar", "7. Check-out Penghuni")
	fmt.Printf("| %-24s %-22s |\n", "3. Hapus Kamar", "8. Cari Data")
	fmt.Printf("| %-24s %-22s |\n", "4. Pesan/Batal Pesan", "9. Urutkan Kamar")
	fmt.Printf("| %-24s %-22s |\n", "5. Check-in Penghuni", "10. Tampilkan Data")
	fmt.Printf("| %-24s %-22s |\n", "", "0. Keluar")
	fmt.Println("+=================================================+")
}

// ============================================================
// MAIN
// ============================================================

func main() {
	var K tabKamar
	var P tabPenghuni
	var nk, np, pilih int

	isiDataAwalKamar(&K, &nk)
	isiDataAwalPenghuni(&P, &np)

	fmt.Println("K O S A N")
	fmt.Println("Kelola kamar & penghuni")

	pilih = -1
	for pilih != 0 {
		fmt.Println()
		tampilMenu()
		pilih = bacaAngka("Pilih menu: ", 0, 10)

		switch pilih {
		case 1:
			tambahKamar(&K, &nk)         //← Hari 2 
		case 2:
			ubahKamar(&K, nk)             //← Hari 2 
		case 3:
			// hapusKamar(&K, &nk)           ← Hari 2 
		case 4:
			// pesanKamar(&K, nk)            ← Hari 2 
		case 5:
			// tambahPenghuni(&K, nk, &P, &np) ← Hari 3
		case 6:
			// ubahPenghuni(&P, np, K, nk)   ← Hari 3
		case 7:
			// hapusPenghuni(&P, &np, &K, nk) ← Hari 3
		case 8:
			// cari(K, nk, P, np)            ← Hari 3 
		case 9:
			// urutkan(&K, nk)               ← Hari 4
		case 10:
			tampilTabelKamar(K, nk)
			tampilTabelPenghuni(P, np)
		case 0:
			fmt.Println("Terima kasih.")
		default:
			fmt.Println("Menu tidak valid.")
		}
	}
}