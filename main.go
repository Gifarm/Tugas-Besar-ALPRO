package main

import (
	"fmt"
	"os"
)

const NMAX int = 100

// ============================================================
// TIPE DATA BENTUKAN & ALIAS
// ============================================================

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

// ============================================================
// KONSTANTA WARNA ANSI & FORMAT TAMPILAN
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
// HELPER INPUT & UTILITAS
// [VALIDASI INPUT MANUAL] - Parsing string ke integer tanpa library strconv
// ============================================================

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

// memotong teks yang lebih panjang dari n karakter agar tabel tidak bergeser
func potong(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-2]) + ".."
}

// mengubah int menjadi format Rupiah "Rp 1.350.000"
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

// mengembalikan nilai lama jika pengguna mengetik "-"
func bacaBaru(label, lama string) string {
	s := bacaTeks(fmt.Sprintf("%-8s [%s] : ", label, lama))
	if s == "-" {
		return lama
	}
	return s
}

// menahan layar sampai pengguna siap kembali ke menu
func tunggu() {
	bacaTeks("\nKetik 0 lalu Enter untuk kembali ke menu: ")
}

// ============================================================
// DATA AWAL (DUMMY DATA)
// ============================================================

/* I.S.: T dan nKamar sembarang
   F.S.: T terisi 6 data awal kamar, nKamar = 6 */
func isiDataAwalKamar(T *tabKamar, nKamar *int) {
	T[0] = Kamar{"K01", "Standard", "Kasur,Lemari,WiFi", "Terisi", 900000}
	T[1] = Kamar{"K02", "Standard", "Kasur,Lemari,WiFi", "Tersedia", 900000}
	T[2] = Kamar{"K03", "AC", "AC,Kasur,Meja,WiFi", "Dipesan", 1350000}
	T[3] = Kamar{"K04", "AC", "AC,Kasur,Meja,WiFi", "Terisi", 1350000}
	T[4] = Kamar{"K05", "VIP", "AC,KamarMandiDalam,TV", "Tersedia", 1850000}
	T[5] = Kamar{"K06", "Standard", "Kasur,Lemari", "Tersedia", 850000}
	*nKamar = 6
}

/* I.S.: P dan nPenghuni sembarang
   F.S.: P terisi 2 data awal penghuni, nPenghuni = 2 */
func isiDataAwalPenghuni(P *tabPenghuni, nPenghuni *int) {
	P[0] = Penghuni{"Raka", "32730101", "0812345601", "Bandung", "K01",
		Tanggal{1, 8, 2026}, 5, 900000 * 5}
	P[1] = Penghuni{"Sinta", "32730102", "0812345602", "Cimahi", "K04",
		Tanggal{15, 9, 2026}, 3, 1350000 * 3}
	*nPenghuni = 2
}

// ============================================================
// PENCARIAN DATA (SEARCHING)
// [SEQUENTIAL SEARCH] - Linear scan manual tanpa library
// ============================================================

/* I.S.: T berisi nKamar data, X sembarang
   F.S.: return indeks kamar bernomor X, atau -1 jika tidak ada */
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

/* I.S.: P berisi nPenghuni data, X sembarang
   F.S.: return indeks penghuni beridentitas X, atau -1 jika tidak ada */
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

// ============================================================
// PENCARIAN DATA LANJUTAN
// [BINARY SEARCH] - Divide & conquer pada array terurut
// ============================================================

/* I.S.: T terurut menaik berdasarkan nomor kamar
   F.S.: return indeks kamar bernomor X via Binary Search, atau -1 */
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

/* I.S.: P terurut menaik berdasarkan identitas
   F.S.: return indeks penghuni beridentitas X via Binary Search, atau -1 */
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

// ============================================================
// PENGURUTAN DATA (SORTING)
// [INSERTION SORT] - Stable sort, efisien untuk data kecil/semi-terurut
// ============================================================

/* I.S.: T berisi nKamar data kamar
   F.S.: T terurut berdasarkan nomor kamar (naik=true: asc, naik=false: desc) */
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

/* I.S.: P berisi nPenghuni data penghuni
   F.S.: P terurut berdasarkan identitas (naik=true: asc, naik=false: desc) */
func insertionSortPenghuniByIdentitas(P *tabPenghuni, nPenghuni int, naik bool) {
	var temp Penghuni
	var i, j int
	for i = 1; i < nPenghuni; i++ {
		temp = (*P)[i]
		j = i
		for j > 0 && ((naik && temp.identitas < (*P)[j-1].identitas) ||
			(!naik && temp.identitas > (*P)[j-1].identitas)) {
			(*P)[j] = (*P)[j-1]
			j = j - 1
		}
		(*P)[j] = temp
	}
}

// [SELECTION SORT] - Cari min/max per pass, tukar ke posisi target
/* I.S.: T berisi nKamar data kamar
   F.S.: T terurut berdasarkan harga (naik=true: asc, naik=false: desc) */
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
		t = (*T)[idx]
		(*T)[idx] = (*T)[i-1]
		(*T)[i-1] = t
	}
}

// ============================================================
// CRUD KAMAR
// ============================================================

/* I.S.: T berisi nKamar data
   F.S.: tambah 1 kamar baru berstatus Tersedia; tolak jika penuh/duplikat */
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

/* I.S.: T berisi nKamar data
   F.S.: ubah tipe/harga/fasilitas kamar; tolak jika nomor tidak ditemukan */
func ubahKamar(T *tabKamar, nKamar int) {
	var nomor string
	var idx int
	nomor = bacaTeks("Nomor kamar yang diubah : ")
	idx = seqSearchKamar(*T, nKamar, nomor)
	if idx == -1 {
		fmt.Println("Kamar dengan nomor", nomor, "tidak ditemukan")
		return
	}
	fmt.Println("Data lama:", T[idx].tipe, "-", T[idx].harga, "-", T[idx].fasilitas)
	T[idx].tipe = bacaTeks("Tipe baru                  : ")
	T[idx].harga = bacaAngka("Harga baru (Rp)            : ", 1, 100000000)
	T[idx].fasilitas = bacaTeks("Fasilitas baru             : ")
	fmt.Println("Data kamar", nomor, "berhasil diubah")
}

/* I.S.: T berisi nKamar, P berisi nPenghuni
   F.S.: hapus kamar (geser array); tolak jika terisi/ada penghuni aktif */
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
		idx = seqSearchKamar(*T, *nKamar, target)
		if idx == -1 {
			fmt.Printf("Kamar %s tidak ditemukan. Silakan coba lagi.\n", target)
			continue
		}
		if (*T)[idx].status == "Terisi" {
			fmt.Printf("Kamar %s sedang terisi. Lakukan check-out dulu.\n", target)
			continue
		}
		adaPenghuni = false
		for i = 0; i < nPenghuni; i++ {
			if P[i].nomorKamar == target {
				adaPenghuni = true
			}
		}
		if adaPenghuni {
			fmt.Printf("Kamar %s masih tercatat pada data penghuni.\n", target)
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

/* I.S.: T berisi nKamar data
   F.S.: toggle status Tersedia <-> Dipesan; tolak jika Terisi */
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
			fmt.Printf("Kamar %s tidak ditemukan.\n", target)
			continue
		}
		if (*T)[idx].status == "Tersedia" {
			(*T)[idx].status = "Dipesan"
			fmt.Printf("Kamar %s berhasil dipesan.\n", target)
			selesai = true
		} else {
			fmt.Printf("Kamar %s tidak dapat dipesan (status: %s).\n", target, (*T)[idx].status)
		}
	}
}

/* I.S.: T berisi nKamar data
   F.S.: toggle status Dipesan -> Tersedia; tolak jika bukan Dipesan */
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
		target = bacaTeks("Masukkan nomor kamar yang akan dibatalkan (atau 0 untuk batal): ")
		if target == "0" {
			fmt.Println("Pembatalan pesanan dibatalkan.")
			return
		}
		idx = seqSearchKamar(*T, nKamar, target)
		if idx == -1 {
			fmt.Printf("Kamar %s tidak ditemukan.\n", target)
			continue
		}
		if (*T)[idx].status == "Dipesan" {
			(*T)[idx].status = "Tersedia"
			fmt.Printf("Pesanan kamar %s berhasil dibatalkan.\n", target)
			selesai = true
		} else {
			fmt.Printf("Kamar %s tidak sedang dipesan (status: %s).\n", target, (*T)[idx].status)
		}
	}
}

/* I.S.: T berisi nKamar data
   F.S.: submenu pilih aksi pesan/batal pesan */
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

// ============================================================
// CRUD PENGHUNI
// ============================================================

/* I.S.: T berisi nk kamar, P berisi np penghuni
   F.S.: check-in penghuni baru; update status kamar jadi Terisi */
func tambahPenghuni(T *tabKamar, nk int, P *tabPenghuni, np *int) {
	var d Penghuni
	var idxK int
	if *np >= NMAX {
		fmt.Println("Data penghuni penuh, kapasitas maksimal", NMAX)
		return
	}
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
	d.total = (*T)[idxK].harga * d.lama
	(*P)[*np] = d
	*np = *np + 1
	(*T)[idxK].status = "Terisi"
	fmt.Println("Penghuni", d.nama, "berhasil check-in di kamar", d.nomorKamar)
	fmt.Println("Total biaya sewa:", rupiah(d.total), "(", d.lama, "bulan ×", rupiah((*T)[idxK].harga), ")")
}

/* I.S.: P berisi np penghuni, T berisi nk kamar
   F.S.: edit data penghuni + recalculate total; konfirmasi sebelum simpan */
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

/* I.S.: P berisi np penghuni, T berisi nk kamar
   F.S.: check-out penghuni (geser array); kembalikan status kamar jadi Tersedia */
func hapusPenghuni(P *tabPenghuni, np *int, T *tabKamar, nk int) {
	var id string
	var idx, i int
	id = bacaTeks("Identitas penghuni yang check-out : ")
	idx = seqSearchPenghuni(*P, *np, id)
	if idx == -1 {
		fmt.Println("Penghuni dengan identitas", id, "tidak ditemukan")
		return
	}
	idxK := seqSearchKamar(*T, nk, (*P)[idx].nomorKamar)
	if idxK != -1 {
		(*T)[idxK].status = "Tersedia"
		fmt.Println("Kamar", (*P)[idx].nomorKamar, "kembali berstatus Tersedia")
	}
	for i = idx; i < *np-1; i++ {
		(*P)[i] = (*P)[i+1]
	}
	*np = *np - 1
	fmt.Println("Penghuni", id, "berhasil check-out")
}

// ============================================================
// FITUR CARI DATA (SEARCH MENU)
// [SEQUENTIAL + BINARY SEARCH] - Pilih metode pencarian secara dinamis
// ============================================================

/* I.S.: T berisi nk kamar, P berisi np penghuni
   F.S.: cari kamar/penghuni via Sequential atau Binary Search dengan detail view */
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
					idx = seqSearchKamar(T, nk, kunci)
					if idx == -1 {
						fmt.Printf("Kamar %s tidak ditemukan.\n", kunci)
					} else {
						tampilDetailKamar(T[idx])
					}
				} else {
					dataKamar = T // Go copy array by value otomatis
					insertionSortKamarByNomor(&dataKamar, nk, true)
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
					idx = seqSearchPenghuni(P, np, kunci)
					if idx == -1 {
						fmt.Printf("Penghuni dengan identitas %s tidak ditemukan.\n", kunci)
					} else {
						tampilDetailPenghuni(P[idx])
					}
				} else {
					dataPenghuni = P // Go copy array by value otomatis
					insertionSortPenghuniByIdentitas(&dataPenghuni, np, true)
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

// ============================================================
// FITUR URUTKAN DATA (SORT MENU)
// [SELECTION + INSERTION SORT] - Pilih algoritma & arah sorting
// ============================================================

/* I.S.: T berisi nKamar data
   F.S.: urutkan kamar via Selection/Insertion Sort lalu tampilkan tabel */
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
	tampilTabelKamar(*T, nKamar)
}

// ============================================================
// LAPORAN STATISTIK
// [AGREGASI DATA] - Hitung ringkasan keterisian & pendapatan
// ============================================================

/* I.S.: T berisi nk kamar, P berisi np penghuni
   F.S.: tampilkan statistik keterisian kamar dan estimasi pendapatan */
func laporan(T tabKamar, nk int, P tabPenghuni, np int) {
	var i int
	var tersedia, dipesan, terisi int
	var pendapatanBulanan, totalKontrak int
	if nk == 0 {
		fmt.Println("Belum ada data kamar.")
		return
	}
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
	for i = 0; i < np; i++ {
		totalKontrak += P[i].total
	}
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
// FUNGSI TAMPILAN (VIEW)
// [FORMAT TABLE & CARD] - Render ANSI color, dynamic border, truncation
// ============================================================

func warnaStatus(status string) string {
	if status == "Tersedia" {
		return HIJAU
	} else if status == "Dipesan" {
		return KUNING
	}
	return MERAH
}

func garisTabel(lebar []int) {
	fmt.Print(CYAN + "+")
	for idx := 0; idx < len(lebar); idx++ {
		lebarKolom := lebar[idx]
		for i := 0; i < lebarKolom+2; i++ {
			fmt.Print("-")
		}
		fmt.Print("+")
	}
	fmt.Println(RESET)
}

func judul(teks string, lebar int) {
	fmt.Printf("\n%*s%s%s%s\n", (lebar-len(teks))/2, "", TEBAL+CYAN, teks, RESET)
}

func barisDetail(label, isi, warna string) {
	fmt.Printf("| %-16s | %s%-36s%s |\n", label, warna, potong(isi, 36), RESET)
}

/* I.S.: T berisi nKamar data
   F.S.: tampilkan tabel kamar dengan warna status ANSI */
func tampilTabelKamar(T tabKamar, nKamar int) {
	const baris = "| %3s | %-6s | %-10s | %12s | %-24s | %s%-10s%s |\n"
	garis := func() { garisTabel([]int{3, 6, 10, 12, 24, 10}) }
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

/* I.S.: P berisi nPenghuni data
   F.S.: tampilkan tabel penghuni dengan format tanggal DD/MM/YYYY */
func tampilTabelPenghuni(P tabPenghuni, nPenghuni int) {
	const baris = "| %3s | %-14s | %-12s | %-13s | %-12s | %-5s | %-10s | %6s | %14s |\n"
	garis := func() { garisTabel([]int{3, 14, 12, 13, 12, 5, 10, 6, 14}) }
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

/* I.S.: k berisi data kamar valid
   F.S.: tampilkan detail kamar dalam format kartu */
func tampilDetailKamar(k Kamar) {
	judul("=== DETAIL KAMAR ===", 59)
	garisTabel([]int{16, 36})
	barisDetail("Nomor Kamar", k.nomor, "")
	barisDetail("Tipe", k.tipe, "")
	barisDetail("Harga / Bulan", rupiah(k.harga), "")
	barisDetail("Fasilitas", k.fasilitas, "")
	barisDetail("Status", k.status, warnaStatus(k.status))
	garisTabel([]int{16, 36})
}

/* I.S.: p berisi data penghuni valid
   F.S.: tampilkan detail penghuni dalam format kartu */
func tampilDetailPenghuni(p Penghuni) {
	judul("=== DETAIL PENGHUNI ===", 59)
	garisTabel([]int{16, 36})
	barisDetail("Nama", p.nama, "")
	barisDetail("Identitas (NIK)", p.identitas, "")
	barisDetail("Telepon", p.telepon, "")
	barisDetail("Alamat", p.alamat, "")
	barisDetail("Nomor Kamar", p.nomorKamar, "")
	barisDetail("Tanggal Masuk", fmt.Sprintf("%02d/%02d/%04d",
		p.tglMasuk.hari, p.tglMasuk.bulan, p.tglMasuk.tahun), "")
	barisDetail("Lama Menginap", fmt.Sprintf("%d bulan", p.lama), "")
	barisDetail("Total Biaya", rupiah(p.total), HIJAU)
	garisTabel([]int{16, 36})
}

// ============================================================
// MENU UTAMA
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
// MAIN ENTRY POINT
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
			urutkan(&K, nk)
			tunggu()
		case 10:
			tampilTabelKamar(K, nk)
			tampilTabelPenghuni(P, np)
			tunggu()
		case 11:
			laporan(K, nk, P, np)
			tunggu()
		case 0:
			fmt.Println("Terima kasih.")
		default:
			fmt.Println("Menu tidak valid.")
		}
	}
}