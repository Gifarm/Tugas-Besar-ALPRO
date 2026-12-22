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
			if T[i].status == "Tersedia" || T[i].status == "tersedia" {
				w = "\033[32m" // hijau
			} else if T[i].status == "Dipesan" || T[i].status == "dipesan" {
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
	fmt.Println("Total biaya sewa: Rp", d.total, "(", d.lama, "bulan × Rp", (*T)[idxK].harga, ")")
}

/*
 I.S.: P berisi np data penghuni, T berisi nk data kamar
 F.S.: data penghuni (nama, telepon, alamat, lama) diperbarui,
       total dihitung ulang berdasarkan harga kamar × lama baru.
       Ditolak jika identitas tidak ditemukan.
*/
func ubahPenghuni(P *tabPenghuni, np int, T tabKamar, nk int) {
	var id string
	var idx int

	id = bacaTeks("Identitas penghuni yang diubah : ")
	idx = seqSearchPenghuni(*P, np, id)

	if idx == -1 {
		fmt.Println("Penghuni dengan identitas", id, "tidak ditemukan")
		return
	}

	// Tampilkan data lama
	fmt.Println("Data lama:", (*P)[idx].nama, "-", (*P)[idx].telepon, "-", (*P)[idx].alamat, "-", (*P)[idx].lama, "bulan")

	(*P)[idx].nama = bacaTeks("Nama baru                    : ")
	(*P)[idx].telepon = bacaTeks("Telepon baru                 : ")
	(*P)[idx].alamat = bacaTeks("Alamat baru                  : ")
	(*P)[idx].lama = bacaAngka("Lama menginap baru (bulan)   : ", 1, 60)

	// Hitung ulang total
	idxK := seqSearchKamar(T, nk, (*P)[idx].nomorKamar)
	if idxK != -1 {
		(*P)[idx].total = T[idxK].harga * (*P)[idx].lama
	}

	fmt.Println("Data penghuni", id, "berhasil diubah. Total baru: Rp", (*P)[idx].total)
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
I.S.: k berisi data Kamar yang valid
F.S.: Detail kamar ditampilkan dalam format kartu/tabel rapi dengan warna ANSI status
*/
func tampilDetailKamar(k Kamar) {
	var w string
	const garis = "+--------------------+------------------------------------------+"

	w = "\033[31m" // merah = Terisi
	if k.status == "Tersedia" {
		w = "\033[32m" // hijau
	} else if k.status == "Dipesan" {
		w = "\033[33m" // kuning
	}

	fmt.Println()
	fmt.Println("              === DETAIL KAMAR DITEMUKAN ===")
	fmt.Println(garis)
	fmt.Printf("| %-18s | %-40s |\n", "Nomor Kamar", k.nomor)
	fmt.Printf("| %-18s | %-40s |\n", "Tipe", k.tipe)
	fmt.Printf("| %-18s | Rp %-37d |\n", "Harga / Bulan", k.harga)
	fmt.Printf("| %-18s | %-40s |\n", "Fasilitas", k.fasilitas)
	fmt.Printf("| %-18s | %s%-40s\033[0m |\n", "Status", w, k.status)
	fmt.Println(garis)
}

/*I.S.: p berisi data Penghuni yang valid
F.S.: Detail penghuni ditampilkan dalam format tabel rapi
*/
func tampilDetailPenghuni(p Penghuni) {
	const garis = "+--------------------+------------------------------------------+"

	fmt.Println()
	fmt.Println("            === DETAIL PENGHUNI DITEMUKAN ===")
	fmt.Println(garis)
	fmt.Printf("| %-18s | %-40s |\n", "Nama", p.nama)
	fmt.Printf("| %-18s | %-40s |\n", "Identitas (NIK)", p.identitas)
	fmt.Printf("| %-18s | %-40s |\n", "Telepon", p.telepon)
	fmt.Printf("| %-18s | %-40s |\n", "Alamat", p.alamat)
	fmt.Printf("| %-18s | %-40s |\n", "Nomor Kamar", p.nomorKamar)
	fmt.Printf("| %-18s | %02d/%02d/%04d                               |\n",
		"Tanggal Masuk", p.tglMasuk.hari, p.tglMasuk.bulan, p.tglMasuk.tahun)
	fmt.Printf("| %-18s | %-40s |\n", "Lama Menginap", fmt.Sprintf("%d bulan", p.lama))
	fmt.Printf("| %-18s | Rp %-37d |\n", "Total Biaya", p.total)
	fmt.Println(garis)
}

/*
I.S.: T berisi nk data kamar, P berisi np data penghuni
F.S.: Pengguna dapat mencari kamar/penghuni berulang via Binary Search dan melihat detail rapi
      sebelum memilih cari lagi atau kembali ke menu utama
*/
func cari(T tabKamar, nk int, P tabPenghuni, np int) {
	var jenis, lanjut int
	var kunci string
	var idx int
	var selesai bool
	var dataKamar tabKamar
	var dataPenghuni tabPenghuni

	selesai = false
	for !selesai {
		fmt.Println()
		fmt.Println("=== CARI DATA (BINARY SEARCH) ===")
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
				dataKamar = salinKamar(T, nk)
				urutkanKamarByNomor(&dataKamar, nk)

				kunci = bacaTeks("Masukkan nomor kamar (contoh K02): ")
				idx = binSearchKamar(dataKamar, nk, kunci)
				if idx == -1 {
					fmt.Printf("Kamar %s tidak ditemukan.\n", kunci)
				} else {
					tampilDetailKamar(dataKamar[idx])
				}
			}
		} else {
			if np == 0 {
				fmt.Println("Belum ada data penghuni.")
			} else {
				dataPenghuni = salinPenghuni(P, np)
				urutkanPenghuniByIdentitas(&dataPenghuni, np)

				kunci = bacaTeks("Masukkan identitas/NIK penghuni: ")
				idx = binSearchPenghuni(dataPenghuni, np, kunci)
				if idx == -1 {
					fmt.Printf("Penghuni dengan identitas %s tidak ditemukan.\n", kunci)
				} else {
					tampilDetailPenghuni(dataPenghuni[idx])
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
	fmt.Printf("| %-24s %-22s |\n", "1. Tambah Kamar", "6.  Ubah Penghuni")
	fmt.Printf("| %-24s %-22s |\n", "2. Ubah Kamar", "7.  Check-out Penghuni")
	fmt.Printf("| %-24s %-22s |\n", "3. Hapus Kamar", "8.  Cari Data")
	fmt.Printf("| %-24s %-22s |\n", "4. Pesan/Batal Pesan", "9.  Urutkan Kamar")
	fmt.Printf("| %-24s %-22s |\n", "5. Check-in Penghuni", "10. Tampilkan Data")
	fmt.Printf("| %-24s %-22s |\n", "", "0.  Keluar")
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
			hapusKamar(&K, &nk, P, np)           //← Hari 2 
		case 4:
			pesanAtauBatal(&K, nk)           // ← Hari 2 
		case 5:
			tambahPenghuni(&K, nk, &P, &np) //← Hari 3
		case 6:
			ubahPenghuni(&P, np, K, nk)   //← Hari 3
		case 7:
			hapusPenghuni(&P, &np, &K, nk) //← Hari 3
		case 8:
			cari(K, nk, P, np)           // ← Hari 3 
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