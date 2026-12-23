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

type tabKamar [NMAX]Kamar
type tabPenghuni [NMAX]Penghuni

// mengembalikan angka bulat antara min..max, input diulang jika tidak valid
func bacaAngka(prompt string, min, max int) int {
	var s string
	var x, i int
	var valid bool
	for !valid {
		fmt.Print(prompt)
		_, err := fmt.Scan(&s)
		if err != nil {
			fmt.Println("")
			fmt.Println("Terima kasih.")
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

// mengembalikan satu kata yang diketik pengguna (tanpa spasi)
func bacaTeks(prompt string) string {
	var s string
	fmt.Print(prompt)
	fmt.Scan(&s)
	return s
}

// ============================================================
// DATA AWAL
// ============================================================
// T dan nKamar sembarang
// T terisi 6 data awal kamar, nKamar = 6
func isiDataAwalKamar(T *tabKamar, nKamar *int) {
	T[0] = Kamar{"K01", "Standard", "Kasur,Lemari,WiFi", "Terisi", 900000}
	T[1] = Kamar{"K02", "Standard", "Kasur,Lemari,WiFi", "Tersedia", 900000}
	T[2] = Kamar{"K03", "AC", "AC,Kasur,Meja,WiFi", "Dipesan", 1350000}
	T[3] = Kamar{"K04", "AC", "AC,Kasur,Meja,WiFi", "Terisi", 1350000}
	T[4] = Kamar{"K05", "VIP", "AC,KamarMandiDalam,TV", "Tersedia", 1850000}
	T[5] = Kamar{"K06", "Standard", "Kasur,Lemari", "Tersedia", 850000}
	*nKamar = 6
}

// P dan nPenghuni sembarang P terisi 2 data awal penghuni, nPenghuni = 2
func isiDataAwalPenghuni(P *tabPenghuni, nPenghuni *int) {
	P[0] = Penghuni{"Raka", "32730101", "0812345601", "Bandung", "K01",
		Tanggal{1, 8, 2026}, 5, 900000 * 5}
	P[1] = Penghuni{"Sinta", "32730102", "0812345602", "Cimahi", "K04",
		Tanggal{15, 9, 2026}, 3, 1350000 * 3}
	*nPenghuni = 2
}

// Sequential Search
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

// function tambah data kamar menggunakan procedure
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

// function ubah data kamar menggunakan procedure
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
I.S.: T berisi nKamar data kamar, P berisi nPenghuni data penghuni
F.S.: Jika ada data kamar dan nomor kamar valid (ditemukan, tidak terisi, tidak tercatat di penghuni),

	elemen dihapus dengan pergeseran kiri dan *nKamar berkurang 1; jika tidak, pengguna diminta ulang
*/
func hapusKamar(T *tabKamar, nKamar *int, P tabPenghuni, nPenghuni int) {
	var target string
	var i, j, idx int
	var adaPenghuni, selesai bool

	if *nKamar == 0 {
		fmt.Println("Tidak ada data kamar untuk dihapus.")
		return
	}

	selesai = false
	for !selesai {
		target = bacaTeks("Masukkan nomor kamar yang akan dihapus (atau 0 untuk batal): ")

		if target == "0" {
			fmt.Println("Penghapusan kamar dibatalkan.")
			return
		}

		// FIX: Pake seqSearchKamar yang udah ada
		idx = seqSearchKamar(*T, *nKamar, target)

		if idx == -1 {
			fmt.Printf("Kamar %s tidak ditemukan. Silakan coba lagi.\n", target)
			continue
		}

		// FIX: Ganti "terisi" jadi "Terisi" (konsisten dengan data awal)
		if (*T)[idx].status == "Terisi" {
			fmt.Printf("Kamar %s tidak bisa dihapus karena sedang terisi. Pilih kamar lain.\n", target)
			continue
		}

		adaPenghuni = false
		for i = 0; i < nPenghuni; i++ {
			if P[i].nomorKamar == target {
				adaPenghuni = true
			}
		}
		if adaPenghuni {
			fmt.Printf("Kamar %s tidak bisa dihapus karena masih tercatat pada data penghuni. Pilih kamar lain.\n", target)
			continue
		}

		for j = idx; j < *nKamar-1; j++ {
			(*T)[j] = (*T)[j+1]
		}
		*nKamar = *nKamar - 1

		fmt.Printf("Kamar %s berhasil dihapus.\n", target)
		selesai = true
	}
}

/*
I.S.: T berisi nKamar data kamar
F.S.: Jika ada data kamar dan nomor kamar ditemukan serta berstatus "Tersedia", status berubah menjadi "Dipesan"
*/
func pesanKamar(T *tabKamar, nKamar int) {
	var target string
	var idx int
	var selesai bool

	if nKamar == 0 {
		fmt.Println("Belum ada data kamar.")
		return
	}

	selesai = false
	for !selesai {
		target = bacaTeks("Masukkan nomor kamar yang akan dipesan (atau 0 untuk batal): ")

		if target == "0" {
			fmt.Println("Pemesanan kamar dibatalkan.")
			return
		}

		idx = seqSearchKamar(*T, nKamar, target)

		if idx == -1 {
			fmt.Printf("Kamar %s tidak ditemukan. Silakan coba lagi.\n", target)
			continue
		}

		// FIX: Cuma cek "Tersedia" (kapital), gak perlu cek "tersedia"
		if (*T)[idx].status == "Tersedia" {
			(*T)[idx].status = "Dipesan"
			fmt.Printf("Kamar %s berhasil dipesan (status: Dipesan).\n", target)
			selesai = true
		} else {
			fmt.Printf("Kamar %s tidak dapat dipesan (status saat ini: %s). Pilih kamar lain.\n", target, (*T)[idx].status)
		}
	}
}

/*
I.S.: T berisi nKamar data kamar
F.S.: Jika nomor kamar ditemukan dan berstatus "Dipesan", status berubah kembali menjadi "Tersedia"
*/
func batalPesanKamar(T *tabKamar, nKamar int) {
	var target string
	var idx int
	var selesai bool

	if nKamar == 0 {
		fmt.Println("Belum ada data kamar.")
		return
	}

	selesai = false
	for !selesai {
		target = bacaTeks("Masukkan nomor kamar yang akan dibatalkan pesanannya (atau 0 untuk batal): ")

		if target == "0" {
			fmt.Println("Pembatalan pesanan dibatalkan.")
			return
		}

		idx = seqSearchKamar(*T, nKamar, target)

		if idx == -1 {
			fmt.Printf("Kamar %s tidak ditemukan. Silakan coba lagi.\n", target)
			continue
		}

		// FIX: Cuma cek "Dipesan" (kapital), gak perlu cek "dipesan"
		if (*T)[idx].status == "Dipesan" {
			(*T)[idx].status = "Tersedia"
			fmt.Printf("Pesanan kamar %s berhasil dibatalkan (status: Tersedia).\n", target)
			selesai = true
		} else {
			fmt.Printf("Kamar %s tidak sedang dipesan (status saat ini: %s). Pilih kamar lain.\n", target, (*T)[idx].status)
		}
	}
}

/*
I.S.: T berisi nKamar data kamar
F.S.: Pengguna memilih aksi pesan kamar (1), batal pesan kamar (2), atau kembali ke menu (0)
*/
func pesanAtauBatal(T *tabKamar, nKamar int) {
	var aksi int

	if nKamar == 0 {
		fmt.Println("Belum ada data kamar.")
		return
	}

	fmt.Println("=== KELOLA PEMESANAN KAMAR ===")
	fmt.Println("1. Pesan Kamar")
	fmt.Println("2. Batal Pesan Kamar")
	fmt.Println("0. Kembali ke Menu")

	aksi = bacaAngka("Pilih aksi: ", 0, 2)

	switch aksi {
	case 1:
		pesanKamar(T, nKamar)
	case 2:
		batalPesanKamar(T, nKamar)
	case 0:
		fmt.Println("Kembali ke menu utama.")
	}
}

/*
I.S.: P terdefinisi berisi nPenghuni data penghuni, X sembarang string
F.S.: mengembalikan indeks penghuni dengan identitas X, atau -1 jika tidak ditemukan

	(Sequential Search, ditulis manual tanpa library)
*/
func seqSearchPenghuni(P tabPenghuni, nPenghuni int, X string) int {
	var found int = -1
	var j int = 0
	for j < nPenghuni && found == -1 {
		if P[j].identitas == X {
			found = j
		}
		j = j + 1
	}
	return found
}

/*
I.S.: T berisi nk data kamar, P berisi np data penghuni
F.S.: penghuni baru ditambahkan di kamar "Tersedia", total = harga × lama,

	status kamar otomatis jadi "Terisi". Ditolak jika:
	- array penuh
	- kamar tidak ditemukan / bukan "Tersedia"
	- identitas (NIK) sudah terdaftar
*/
func tambahPenghuni(T *tabKamar, nk int, P *tabPenghuni, np *int) {
	var d Penghuni
	var idxK int

	if *np >= NMAX {
		fmt.Println("Data penghuni penuh, kapasitas maksimal", NMAX)
		return
	}

	// Tampilkan daftar kamar biar user tau pilihan
	tampilTabelKamar(*T, nk)

	d.nomorKamar = bacaTeks("Nomor kamar yang akan dihuni : ")
	idxK = seqSearchKamar(*T, nk, d.nomorKamar)

	if idxK == -1 {
		fmt.Println("Kamar dengan nomor", d.nomorKamar, "tidak ditemukan")
		return
	}

	if (*T)[idxK].status != "Tersedia" {
		fmt.Println("Kamar", d.nomorKamar, "berstatus", (*T)[idxK].status, "- hanya kamar Tersedia yang bisa dihuni")
		return
	}

	d.identitas = bacaTeks("Identitas (NIK, tanpa spasi) : ")
	if seqSearchPenghuni(*P, *np, d.identitas) != -1 {
		fmt.Println("Identitas", d.identitas, "sudah terdaftar sebagai penghuni")
		return
	}

	d.nama = bacaTeks("Nama (tanpa spasi)           : ")
	d.telepon = bacaTeks("Telepon (tanpa spasi)      : ")
	d.alamat = bacaTeks("Alamat (tanpa spasi)       : ")
	d.tglMasuk.hari = bacaAngka("Tanggal masuk (1-31)       : ", 1, 31)
	d.tglMasuk.bulan = bacaAngka("Bulan masuk (1-12)         : ", 1, 12)
	d.tglMasuk.tahun = bacaAngka("Tahun masuk (2000-2100)    : ", 2000, 2100)
	d.lama = bacaAngka("Lama menginap (bulan, 1-60): ", 1, 60)

	// Hitung total biaya
	d.total = (*T)[idxK].harga * d.lama

	// Simpan ke array
	(*P)[*np] = d
	*np = *np + 1

	// Update status kamar
	(*T)[idxK].status = "Terisi"

	fmt.Println("Penghuni", d.nama, "berhasil check-in di kamar", d.nomorKamar)
	fmt.Println("Total biaya sewa:", rupiah(d.total), "(", d.lama, "bulan ×", rupiah((*T)[idxK].harga), ")")
}

/*
I.S.: P berisi np data penghuni, T berisi nk data kamar
F.S.: penghuni dengan identitas X dihapus (elemen digeser), np berkurang 1,

	status kamarnya kembali "Tersedia". Ditolak jika tidak ditemukan.
*/
func hapusPenghuni(P *tabPenghuni, np *int, T *tabKamar, nk int) {
	var id string
	var idx, i int

	id = bacaTeks("Identitas penghuni yang check-out : ")
	idx = seqSearchPenghuni(*P, *np, id)

	if idx == -1 {
		fmt.Println("Penghuni dengan identitas", id, "tidak ditemukan")
		return
	}

	// Kembalikan status kamar jadi "Tersedia"
	idxK := seqSearchKamar(*T, nk, (*P)[idx].nomorKamar)
	if idxK != -1 {
		(*T)[idxK].status = "Tersedia"
		fmt.Println("Kamar", (*P)[idx].nomorKamar, "kembali berstatus Tersedia")
	}

	// Geser elemen array
	for i = idx; i < *np-1; i++ {
		(*P)[i] = (*P)[i+1]
	}
	*np = *np - 1

	fmt.Println("Penghuni", id, "berhasil check-out")
}

// ============================================================
// Searching
// ============================================================

/*
I.S.: T terdefinisi berisi nKamar data kamar (terurut menaik berdasarkan nomor)
F.S.: mengembalikan indeks kamar dengan nomor X menggunakan Binary Search, atau -1 jika tidak ditemukan
*/
func binSearchKamar(T tabKamar, nKamar int, X string) int {
	var kiri, kanan, tengah, found int
	kiri = 0
	kanan = nKamar - 1
	found = -1

	for kiri <= kanan && found == -1 {
		tengah = (kiri + kanan) / 2
		if T[tengah].nomor == X {
			found = tengah
		} else if T[tengah].nomor < X {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return found
}

/*
I.S.: P terdefinisi berisi nPenghuni data penghuni (terurut menaik berdasarkan identitas)
F.S.: mengembalikan indeks penghuni dengan identitas X menggunakan Binary Search, atau -1 jika tidak ditemukan
*/
func binSearchPenghuni(P tabPenghuni, nPenghuni int, X string) int {
	var kiri, kanan, tengah, found int
	kiri = 0
	kanan = nPenghuni - 1
	found = -1

	for kiri <= kanan && found == -1 {
		tengah = (kiri + kanan) / 2
		if P[tengah].identitas == X {
			found = tengah
		} else if P[tengah].identitas < X {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return found
}

/*
I.S.: T terdefinisi berisi nKamar data kamar
F.S.: hasil berisi salinan T[0..nKamar-1]
*/
func salinKamar(T tabKamar, nKamar int) tabKamar {
	var hasil tabKamar
	var i int
	for i = 0; i < nKamar; i++ {
		hasil[i] = T[i]
	}
	return hasil
}

/*
I.S.: P terdefinisi berisi nPenghuni data penghuni
F.S.: hasil berisi salinan P[0..nPenghuni-1]
*/
func salinPenghuni(P tabPenghuni, nPenghuni int) tabPenghuni {
	var hasil tabPenghuni
	var i int
	for i = 0; i < nPenghuni; i++ {
		hasil[i] = P[i]
	}
	return hasil
}

/*
I.S.: T berisi nKamar data kamar
F.S.: T[0..nKamar-1] terurut menaik berdasarkan nomor kamar (Insertion Sort)
*/
func urutkanKamarByNomor(T *tabKamar, nKamar int) {
	var i, j int
	var key Kamar
	for i = 1; i < nKamar; i++ {
		key = (*T)[i]
		j = i - 1
		for j >= 0 && (*T)[j].nomor > key.nomor {
			(*T)[j+1] = (*T)[j]
			j = j - 1
		}
		(*T)[j+1] = key
	}
}

/*
I.S.: P berisi nPenghuni data penghuni
F.S.: P[0..nPenghuni-1] terurut menaik berdasarkan identitas/NIK (Insertion Sort)
*/
func urutkanPenghuniByIdentitas(P *tabPenghuni, nPenghuni int) {
	var i, j int
	var key Penghuni
	for i = 1; i < nPenghuni; i++ {
		key = (*P)[i]
		j = i - 1
		for j >= 0 && (*P)[j].identitas > key.identitas {
			(*P)[j+1] = (*P)[j]
			j = j - 1
		}
		(*P)[j+1] = key
	}
}

/*
I.S.: T berisi nk data kamar, P berisi np data penghuni
F.S.: Pengguna dapat mencari kamar/penghuni dengan Sequential atau Binary Search
*/
func cari(T tabKamar, nk int, P tabPenghuni, np int) {
	var jenis, metode, lanjut int
	var kunci string
	var idx int
	var selesai bool
	var dataKamar tabKamar
	var dataPenghuni tabPenghuni

	selesai = false
	for !selesai {
		fmt.Println()
		fmt.Println("=== CARI DATA ===")
		fmt.Println("1. Cari Kamar (Nomor)")
		fmt.Println("2. Cari Penghuni (Identitas/NIK)")
		fmt.Println("0. Kembali ke Menu")

		jenis = bacaAngka("Pilih jenis data: ", 0, 2)
		if jenis == 0 {
			selesai = true
			continue
		}

		if jenis == 1 {
			if nk == 0 {
				fmt.Println("Belum ada data kamar.")
			} else {
				fmt.Println("1. Sequential Search")
				fmt.Println("2. Binary Search")
				metode = bacaAngka("Pilih metode: ", 1, 2)

				kunci = bacaTeks("Masukkan nomor kamar (contoh K02): ")

				if metode == 1 {
					// Sequential Search
					idx = seqSearchKamar(T, nk, kunci)
					if idx == -1 {
						fmt.Printf("Kamar %s tidak ditemukan.\n", kunci)
					} else {
						tampilDetailKamar(T[idx])
					}
				} else {
					// Binary Search (harus sorted dulu)
					dataKamar = salinKamar(T, nk)
					urutkanKamarByNomor(&dataKamar, nk)

					idx = binSearchKamar(dataKamar, nk, kunci)
					if idx == -1 {
						fmt.Printf("Kamar %s tidak ditemukan.\n", kunci)
					} else {
						tampilDetailKamar(dataKamar[idx])
					}
				}
			}
		} else {
			if np == 0 {
				fmt.Println("Belum ada data penghuni.")
			} else {
				fmt.Println("1. Sequential Search")
				fmt.Println("2. Binary Search")
				metode = bacaAngka("Pilih metode: ", 1, 2)

				kunci = bacaTeks("Masukkan identitas/NIK penghuni: ")

				if metode == 1 {
					// Sequential Search
					idx = seqSearchPenghuni(P, np, kunci)
					if idx == -1 {
						fmt.Printf("Penghuni dengan identitas %s tidak ditemukan.\n", kunci)
					} else {
						tampilDetailPenghuni(P[idx])
					}
				} else {
					// Binary Search (harus sorted dulu)
					dataPenghuni = salinPenghuni(P, np)
					urutkanPenghuniByIdentitas(&dataPenghuni, np)

					idx = binSearchPenghuni(dataPenghuni, np, kunci)
					if idx == -1 {
						fmt.Printf("Penghuni dengan identitas %s tidak ditemukan.\n", kunci)
					} else {
						tampilDetailPenghuni(dataPenghuni[idx])
					}
				}
			}
		}

		fmt.Println()
		fmt.Println("1. Cari data lagi")
		fmt.Println("0. Kembali ke Menu Utama")
		lanjut = bacaAngka("Pilih: ", 0, 1)
		if lanjut == 0 {
			selesai = true
		}
	}
}

/*
I.S.: T berisi nKamar data kamar
F.S.: T terurut berdasarkan harga, membesar jika naik = true (ascending),

	mengecil jika naik = false (descending). Menggunakan Selection Sort.
*/
func selectionSortKamar(T *tabKamar, nKamar int, naik bool) {
	var t Kamar
	var i, j, idx int

	for i = 1; i <= nKamar-1; i++ {
		idx = i - 1
		for j = i; j < nKamar; j++ {
			if (naik && (*T)[idx].harga > (*T)[j].harga) ||
				(!naik && (*T)[idx].harga < (*T)[j].harga) {
				idx = j
			}
		}
		// Tukar
		t = (*T)[idx]
		(*T)[idx] = (*T)[i-1]
		(*T)[i-1] = t
	}
}

/*
I.S.: T berisi nKamar data kamar
F.S.: T terurut berdasarkan nomor kamar, membesar jika naik = true (ascending),

	mengecil jika naik = false (descending). Menggunakan Insertion Sort.
*/
func insertionSortKamarByNomor(T *tabKamar, nKamar int, naik bool) {
	var temp Kamar
	var i, j int

	for i = 1; i < nKamar; i++ {
		temp = (*T)[i]
		j = i
		for j > 0 && ((naik && temp.nomor < (*T)[j-1].nomor) ||
			(!naik && temp.nomor > (*T)[j-1].nomor)) {
			(*T)[j] = (*T)[j-1]
			j = j - 1
		}
		(*T)[j] = temp
	}
}

/*
I.S.: T berisi nKamar data kamar
F.S.: T terurut sesuai pilihan algoritma (Selection/Insertion) dan arah (naik/turun),

	lalu ditampilkan dalam tabel.
*/
func urutkan(T *tabKamar, nKamar int) {
	var algo, arah int

	if nKamar == 0 {
		fmt.Println("Belum ada data kamar untuk diurutkan.")
		return
	}

	fmt.Println()
	fmt.Println("=== URUTKAN DATA KAMAR ===")
	fmt.Println("1. Selection Sort (berdasarkan Harga)")
	fmt.Println("2. Insertion Sort (berdasarkan Nomor Kamar)")
	algo = bacaAngka("Pilih algoritma: ", 1, 2)

	fmt.Println("1. Menaik (Ascending)")
	fmt.Println("2. Menurun (Descending)")
	arah = bacaAngka("Pilih arah: ", 1, 2)

	if algo == 1 {
		selectionSortKamar(T, nKamar, arah == 1)
		fmt.Println("Data kamar berhasil diurutkan dengan Selection Sort.")
	} else {
		insertionSortKamarByNomor(T, nKamar, arah == 1)
		fmt.Println("Data kamar berhasil diurutkan dengan Insertion Sort.")
	}

	// Tampilkan hasil
	tampilTabelKamar(*T, nKamar)
}

/*
I.S.: T berisi nk data kamar, P berisi np data penghuni
F.S.: Menampilkan laporan keterisian kamar dan estimasi pendapatan
*/
func laporan(T tabKamar, nk int, P tabPenghuni, np int) {
	var i int
	var tersedia, dipesan, terisi int
	var pendapatanBulanan, totalKontrak int

	if nk == 0 {
		fmt.Println("Belum ada data kamar.")
		return
	}

	// Hitung status kamar
	for i = 0; i < nk; i++ {
		if T[i].status == "Tersedia" {
			tersedia++
		} else if T[i].status == "Dipesan" {
			dipesan++
		} else if T[i].status == "Terisi" {
			terisi++
			pendapatanBulanan += T[i].harga
		}
	}

	// Hitung total kontrak dari semua penghuni
	for i = 0; i < np; i++ {
		totalKontrak += P[i].total
	}

	// Tampilkan laporan
	fmt.Println()
	fmt.Println("=============================================")
	fmt.Println("         LAPORAN KETERISIAN KOS")
	fmt.Println("=============================================")
	fmt.Printf("Total Kamar          : %d\n", nk)
	fmt.Printf("Tersedia             : %d\n", tersedia)
	fmt.Printf("Dipesan              : %d\n", dipesan)
	fmt.Printf("Terisi               : %d\n", terisi)

	if nk > 0 {
		persen := float64(terisi) / float64(nk) * 100
		fmt.Printf("Tingkat Keterisian   : %.1f%%\n", persen)
	}

	fmt.Println("---------------------------------------------")
	fmt.Printf("Pendapatan per Bulan : %s\n", rupiah(pendapatanBulanan))
	fmt.Printf("Total Nilai Kontrak  : %s\n", rupiah(totalKontrak))
	fmt.Println("=============================================")
}

// ============================================================
// WARNA (kode ANSI)
// ============================================================
const (
	RESET  = "\033[0m"
	TEBAL  = "\033[1m"
	MERAH  = "\033[31m"
	HIJAU  = "\033[32m"
	KUNING = "\033[33m"
	CYAN   = "\033[36m"
)

// ============================================================
// FUNGSI BANTU TAMPILAN
// ============================================================

// mengembalikan warna sesuai status kamar
func warnaStatus(status string) string {
	if status == "Tersedia" {
		return HIJAU
	} else if status == "Dipesan" {
		return KUNING
	}
	return MERAH
}

// memotong teks yang lebih panjang dari n karakter agar tabel tidak bergeser
func potong(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-2]) + ".."
}

// mengubah 1350000 menjadi "Rp 1.350.000" (x >= 0)
func rupiah(x int) string {
	s := fmt.Sprint(x)
	hasil := ""
	for i := 0; i < len(s); i++ {
		if i > 0 && (len(s)-i)%3 == 0 {
			hasil += "."
		}
		hasil += string(s[i])
	}
	return "Rp " + hasil
}

// mencetak garis tabel sesuai lebar tiap kolom
func garisTabel(lebar ...int) {
	fmt.Print(CYAN + "+")
	for _, l := range lebar {
		for i := 0; i < l+2; i++ {
			fmt.Print("-")
		}
		fmt.Print("+")
	}
	fmt.Println(RESET)
}

// mencetak judul di tengah area selebar "lebar"
func judul(teks string, lebar int) {
	fmt.Printf("\n%*s%s%s%s\n", (lebar-len(teks))/2, "", TEBAL+CYAN, teks, RESET)
}

// ============================================================
// TABEL KAMAR
// ============================================================
func tampilTabelKamar(T tabKamar, nKamar int) {
	const baris = "| %3s | %-6s | %-10s | %12s | %-24s | %s%-10s%s |\n"
	garis := func() { garisTabel(3, 6, 10, 12, 24, 10) }

	judul("=== DAFTAR KAMAR KOS ===", 84)
	garis()
	fmt.Printf(baris, "No", "Nomor", "Tipe", "Harga/Bln", "Fasilitas", TEBAL, "Status", RESET)
	garis()

	if nKamar == 0 {
		fmt.Printf("| %-80s |\n", "Belum ada data kamar.")
	}
	for i := 0; i < nKamar; i++ {
		k := T[i]
		fmt.Printf(baris, fmt.Sprint(i+1), potong(k.nomor, 6), potong(k.tipe, 10),
			rupiah(k.harga), potong(k.fasilitas, 24), warnaStatus(k.status), k.status, RESET)
	}

	garis()
	fmt.Printf("Total kamar tercatat: %d\n", nKamar)
}

// ============================================================
// TABEL PENGHUNI
// ============================================================
func tampilTabelPenghuni(P tabPenghuni, nPenghuni int) {
	const baris = "| %3s | %-14s | %-12s | %-13s | %-12s | %-5s | %-10s | %6s | %14s |\n"
	garis := func() { garisTabel(3, 14, 12, 13, 12, 5, 10, 6, 14) }

	judul("=== DAFTAR PENGHUNI KOS ===", 117)
	garis()
	fmt.Printf(baris, "No", "Nama", "Identitas", "Telepon", "Alamat", "Kamar", "Tgl Masuk", "Lama", "Total")
	garis()

	if nPenghuni == 0 {
		fmt.Printf("| %-113s |\n", "Belum ada data penghuni.")
	}
	for i := 0; i < nPenghuni; i++ {
		p := P[i]
		tgl := fmt.Sprintf("%02d/%02d/%04d", p.tglMasuk.hari, p.tglMasuk.bulan, p.tglMasuk.tahun)
		fmt.Printf(baris, fmt.Sprint(i+1), potong(p.nama, 14), potong(p.identitas, 12),
			potong(p.telepon, 13), potong(p.alamat, 12), potong(p.nomorKamar, 5), tgl,
			fmt.Sprintf("%d bln", p.lama), rupiah(p.total))
	}

	garis()
	fmt.Printf("Total penghuni aktif: %d\n", nPenghuni)
}

// ============================================================
// KARTU DETAIL
// ============================================================
func barisDetail(label, isi, warna string) {
	fmt.Printf("| %-16s | %s%-36s%s |\n", label, warna, potong(isi, 36), RESET)
}

func tampilDetailKamar(k Kamar) {
	judul("=== DETAIL KAMAR ===", 59)
	garisTabel(16, 36)
	barisDetail("Nomor Kamar", k.nomor, "")
	barisDetail("Tipe", k.tipe, "")
	barisDetail("Harga / Bulan", rupiah(k.harga), "")
	barisDetail("Fasilitas", k.fasilitas, "")
	barisDetail("Status", k.status, warnaStatus(k.status))
	garisTabel(16, 36)
}

func tampilDetailPenghuni(p Penghuni) {
	judul("=== DETAIL PENGHUNI ===", 59)
	garisTabel(16, 36)
	barisDetail("Nama", p.nama, "")
	barisDetail("Identitas (NIK)", p.identitas, "")
	barisDetail("Telepon", p.telepon, "")
	barisDetail("Alamat", p.alamat, "")
	barisDetail("Nomor Kamar", p.nomorKamar, "")
	barisDetail("Tanggal Masuk", fmt.Sprintf("%02d/%02d/%04d",
		p.tglMasuk.hari, p.tglMasuk.bulan, p.tglMasuk.tahun), "")
	barisDetail("Lama Menginap", fmt.Sprintf("%d bulan", p.lama), "")
	barisDetail("Total Biaya", rupiah(p.total), HIJAU)
	garisTabel(16, 36)
}

// ============================================================
// UBAH PENGHUNI
// ============================================================

// mengembalikan nilai lama jika pengguna mengetik "-"
func bacaBaru(label, lama string) string {
	s := bacaTeks(fmt.Sprintf("%-8s [%s] : ", label, lama))
	if s == "-" {
		return lama
	}
	return s
}

/*
I.S.: P berisi np data penghuni, T berisi nk data kamar
F.S.: nama, telepon, alamat, dan lama penghuni diperbarui jika pengguna

	mengonfirmasi; total dihitung ulang. Jika batal, data tetap.
*/
func ubahPenghuni(P *tabPenghuni, np int, T tabKamar, nk int) {
	if np == 0 {
		fmt.Println(KUNING + "Belum ada data penghuni." + RESET)
		return
	}

	tampilTabelPenghuni(*P, np)

	id := bacaTeks("\nNIK penghuni yang diubah (0 = batal) : ")
	if id == "0" {
		fmt.Println("Perubahan dibatalkan.")
		return
	}
	idx := seqSearchPenghuni(*P, np, id)
	if idx == -1 {
		fmt.Println(MERAH+"Penghuni dengan identitas", id, "tidak ditemukan."+RESET)
		return
	}

	// perubahan disimpan di salinan dulu
	baru := P[idx]
	tampilDetailPenghuni(baru)
	fmt.Println(KUNING + "Ketik - untuk mempertahankan data lama." + RESET)

	baru.nama = bacaBaru("Nama", baru.nama)
	baru.telepon = bacaBaru("Telepon", baru.telepon)
	baru.alamat = bacaBaru("Alamat", baru.alamat)
	lama := bacaAngka(fmt.Sprintf("Lama dalam bulan [%d], 0 = tetap : ", baru.lama), 0, 60)
	if lama != 0 {
		baru.lama = lama
		idxK := seqSearchKamar(T, nk, baru.nomorKamar)
		if idxK != -1 {
			baru.total = T[idxK].harga * lama
		}
	}

	if baru == P[idx] {
		fmt.Println("Tidak ada data yang berubah.")
		return
	}

	tampilDetailPenghuni(baru)
	if bacaAngka("Simpan perubahan? (1 = ya, 0 = tidak) : ", 0, 1) == 0 {
		fmt.Println("Perubahan dibatalkan.")
		return
	}

	P[idx] = baru
	fmt.Println(HIJAU+"Data penghuni", id, "berhasil diubah."+RESET)
}

// ============================================================
// MENU
// ============================================================
func tampilMenu() {
	garis := CYAN + "+=================================================+" + RESET
	fmt.Println(garis)
	fmt.Printf("|%14s%s%-35s%s|\n", "", TEBAL+CYAN, "SISTEM MANAJEMEN KOS", RESET)
	fmt.Println(garis)
	fmt.Printf("| %-24s %-22s |\n", "1. Tambah Kamar", "7. Check-out Penghuni")
	fmt.Printf("| %-24s %-22s |\n", "2. Ubah Kamar", "8. Cari Data")
	fmt.Printf("| %-24s %-22s |\n", "3. Hapus Kamar", "9. Urutkan Kamar")
	fmt.Printf("| %-24s %-22s |\n", "4. Pesan/Batal Pesan", "10. Tampilkan Data")
	fmt.Printf("| %-24s %-22s |\n", "5. Check-in Penghuni", "11. Laporan")
	fmt.Printf("| %-24s %-22s |\n", "6. Ubah Penghuni", "0. Keluar")
	fmt.Println(garis)
}

// ============================================================
// MAIN
// ============================================================

// menahan layar sampai pengguna siap kembali ke menu
func tunggu() {
	bacaTeks("\nKetik 0 lalu Enter untuk kembali ke menu: ")
}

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
		pilih = bacaAngka("Pilih menu: ", 0, 11)

		switch pilih {
		case 1:
			tambahKamar(&K, &nk)
		case 2:
			ubahKamar(&K, nk)
		case 3:
			hapusKamar(&K, &nk, P, np)
		case 4:
			pesanAtauBatal(&K, nk)
		case 5:
			tambahPenghuni(&K, nk, &P, &np)
		case 6:
			ubahPenghuni(&P, np, K, nk)
		case 7:
			hapusPenghuni(&P, &np, &K, nk)
		case 8:
			cari(K, nk, P, np)
		case 9:
			urutkan(&K, nk) // ← UNCOMMENT
			tunggu() // func agar tidak langsung menampilkan tabel menu
		case 10:
			tampilTabelKamar(K, nk)
			tampilTabelPenghuni(P, np)
			tunggu() // func agar tidak langsung menampilkan tabel menu
		case 11:
			laporan(K, nk, P, np) // ← TAMBAH BARU
			tunggu() // func agar tidak langsung menampilkan tabel menu
		case 0:
			fmt.Println("Terima kasih.")
		default:
			fmt.Println("Menu tidak valid.")
		}
	}
}