package main

import (
	"bufio" // dipakai untuk membaca input satu baris penuh (boleh berspasi)
	"fmt"   // dipakai untuk mencetak teks dan memformat tabel
	"os"    // dipakai untuk mengambil input keyboard dan menghentikan program
)

const NMAX int = 100 // kapasitas maksimal array kamar dan penghuni

// ============================================================
// TIPE DATA BENTUKAN
// struct menyimpan satu data, array menyimpan banyak data
// ============================================================

type Tanggal struct {
	hari, bulan, tahun int
}

type Kamar struct {
	nomor, tipe, fasilitas, status string // status: Tersedia / Dipesan / Terisi
	harga                          int    // harga sewa per bulan
}

type Penghuni struct {
	nama, identitas, telepon, alamat, nomorKamar string // nomorKamar menghubungkan penghuni dengan kamar
	tglMasuk                                     Tanggal
	lama, total                                  int // lama dalam bulan, total = harga x lama
}

type tabKamar [NMAX]Kamar
type tabPenghuni [NMAX]Penghuni

// ============================================================
// WARNA TEKS (kode escape ANSI, tanpa library tambahan)
// ============================================================

const (
	RESET  = "\033[0m" // mengembalikan warna ke normal
	TEBAL  = "\033[1m"
	MERAH  = "\033[31m"
	HIJAU  = "\033[32m"
	KUNING = "\033[33m"
	CYAN   = "\033[36m"
)

// ============================================================
// INPUT DAN VALIDASI
// Semua input lewat bacaTeks supaya cara bacanya seragam
// ============================================================

var input = bufio.NewScanner(os.Stdin) // bufio.NewScanner: pembaca per baris, os.Stdin: sumbernya keyboard

// membuang spasi di awal dan akhir teks
func rapikan(s string) string {
	awal, akhir := 0, len(s)
	for awal < akhir && s[awal] == ' ' {
		awal++
	}
	for akhir > awal && s[akhir-1] == ' ' {
		akhir--
	}
	return s[awal:akhir] // potongan teks dari indeks awal sampai sebelum akhir
}

// membaca satu baris input, diulang kalau kosong
func bacaTeks(prompt string) string {
	var s string
	for s == "" {
		fmt.Print(prompt)
		if !input.Scan() { // input.Scan (bufio): false kalau input sudah berakhir, misalnya Ctrl+D
			fmt.Println("\nTerima kasih.")
			os.Exit(0) // os.Exit: menghentikan program agar tidak looping terus
		}
		s = rapikan(input.Text()) // input.Text (bufio): mengambil isi baris yang diketik
	}
	return s
}

// membaca angka antara min..max
// teks diubah ke angka secara manual: x = x*10 + digit
func bacaAngka(prompt string, min, max int) int {
	var x int
	var valid bool
	for !valid {
		s := bacaTeks(prompt)
		x = 0
		valid = len(s) <= 9 // dibatasi 9 digit agar angka tidak meluap
		for i := 0; valid && i < len(s); i++ {
			if s[i] < '0' || s[i] > '9' {
				valid = false
			} else {
				x = x*10 + int(s[i]-'0') // s[i]-'0' mengubah karakter '7' menjadi angka 7
			}
		}
		valid = valid && x >= min && x <= max
		if !valid {
			fmt.Printf(MERAH+"Input tidak valid, harus angka %d-%d\n"+RESET, min, max)
		}
	}
	return x
}

// mengubah huruf kecil menjadi besar, jadi k01 sama dengan K01
func hurufBesar(s string) string {
	b := []byte(s)
	for i := 0; i < len(b); i++ {
		if b[i] >= 'a' && b[i] <= 'z' {
			b[i] = b[i] - 'a' + 'A' // menggeser kode karakter ke huruf kapital
		}
	}
	return string(b)
}

func bacaNomorKamar(prompt string) string {
	return hurufBesar(bacaTeks(prompt))
}

// memeriksa apakah semua karakter berupa angka (untuk NIK dan telepon)
func hanyaAngka(s string) bool {
	valid := len(s) > 0
	for i := 0; valid && i < len(s); i++ {
		valid = s[i] >= '0' && s[i] <= '9'
	}
	return valid
}

func bacaDigit(prompt string) string {
	s := bacaTeks(prompt)
	for !hanyaAngka(s) {
		fmt.Println(MERAH + "Hanya boleh berisi angka." + RESET)
		s = bacaTeks(prompt)
	}
	return s
}

// tipe dipilih lewat angka supaya isinya selalu konsisten
func bacaTipe() string {
	fmt.Println("Tipe: 1. Standard  2. AC  3. VIP")
	pilih := bacaAngka("Pilih tipe       : ", 1, 3)
	if pilih == 1 {
		return "Standard"
	} else if pilih == 2 {
		return "AC"
	}
	return "VIP"
}

// menghitung jumlah hari dalam satu bulan, termasuk tahun kabisat
func jumlahHari(bulan, tahun int) int {
	if bulan == 2 {
		if tahun%400 == 0 || (tahun%4 == 0 && tahun%100 != 0) {
			return 29
		}
		return 28
	} else if bulan == 4 || bulan == 6 || bulan == 9 || bulan == 11 {
		return 30
	}
	return 31
}

// tahun dan bulan ditanya dulu supaya batas tanggalnya bisa ditentukan
func bacaTanggal() Tanggal {
	var t Tanggal
	t.tahun = bacaAngka("Tahun masuk (2000-2100) : ", 2000, 2100)
	t.bulan = bacaAngka("Bulan masuk (1-12)      : ", 1, 12)
	t.hari = bacaAngka("Tanggal masuk           : ", 1, jumlahHari(t.bulan, t.tahun))
	return t
}

// mengembalikan data lama jika pengguna mengetik "-"
func bacaBaru(label, lama string) string {
	s := bacaTeks(fmt.Sprintf("%-8s [%s] : ", label, lama)) // fmt.Sprintf: menyusun teks tanpa langsung mencetak
	if s == "-" {
		return lama
	}
	return s
}

// menahan layar sebelum kembali ke menu
func tunggu() {
	bacaTeks("\nKetik 0 lalu Enter untuk kembali ke menu: ")
}

// ============================================================
// FORMAT TEKS
// ============================================================

// memotong teks yang terlalu panjang agar tabel tidak bergeser
func potong(s string, n int) string {
	r := []rune(s) // rune: menghitung per karakter, bukan per byte
	if len(r) <= n {
		return s
	}
	return string(r[:n-2]) + ".."
}

// memberi titik setiap 3 digit, contoh 1350000 menjadi Rp 1.350.000
func rupiah(x int) string {
	s := fmt.Sprint(x) // fmt.Sprint: mengubah angka menjadi teks
	hasil := ""
	for i := 0; i < len(s); i++ {
		if i > 0 && (len(s)-i)%3 == 0 { // sisa digit kelipatan 3, sisipkan titik
			hasil += "."
		}
		hasil += string(s[i])
	}
	return "Rp " + hasil
}

// ============================================================
// DATA AWAL (DUMMY)
// Parameter pointer (*) supaya perubahan berlaku pada data asli
// ============================================================

func isiDataAwalKamar(T *tabKamar, nKamar *int) {
	T[0] = Kamar{"K01", "Standard", "Kasur, Lemari, WiFi", "Terisi", 900000}
	T[1] = Kamar{"K02", "Standard", "Kasur, Lemari, WiFi", "Tersedia", 900000}
	T[2] = Kamar{"K03", "AC", "AC, Kasur, Meja, WiFi", "Dipesan", 1350000}
	T[3] = Kamar{"K04", "AC", "AC, Kasur, Meja, WiFi", "Terisi", 1350000}
	T[4] = Kamar{"K05", "VIP", "AC, KM Dalam, TV", "Tersedia", 1850000}
	T[5] = Kamar{"K06", "Standard", "Kasur, Lemari", "Tersedia", 850000}
	*nKamar = 6
}

func isiDataAwalPenghuni(P *tabPenghuni, nPenghuni *int) {
	P[0] = Penghuni{"Raka", "32730101", "0812345601", "Bandung", "K01",
		Tanggal{1, 8, 2026}, 5, 900000 * 5}
	P[1] = Penghuni{"Sinta", "32730102", "0812345602", "Cimahi", "K04",
		Tanggal{15, 9, 2026}, 3, 1350000 * 3}
	*nPenghuni = 2
}

// ============================================================
// SEQUENTIAL SEARCH
// Memeriksa data satu per satu dari depan, data tidak harus urut
// Mengembalikan indeks data, atau -1 jika tidak ada
// ============================================================

func seqSearchKamar(T tabKamar, nKamar int, X string) int {
	found := -1
	j := 0
	for j < nKamar && found == -1 { // berhenti begitu data ketemu
		if T[j].nomor == X {
			found = j
		}
		j++
	}
	return found
}

func seqSearchPenghuni(P tabPenghuni, nPenghuni int, X string) int {
	found := -1
	j := 0
	for j < nPenghuni && found == -1 {
		if P[j].identitas == X {
			found = j
		}
		j++
	}
	return found
}

// ============================================================
// BINARY SEARCH
// Data WAJIB sudah urut menaik. Setiap langkah, area pencarian
// dibagi dua dengan membandingkan data di tengah
// ============================================================

func binSearchKamar(T tabKamar, nKamar int, X string) int {
	kiri, kanan, found := 0, nKamar-1, -1
	for kiri <= kanan && found == -1 {
		tengah := (kiri + kanan) / 2
		if T[tengah].nomor == X {
			found = tengah
		} else if T[tengah].nomor < X {
			kiri = tengah + 1 // yang dicari ada di sebelah kanan
		} else {
			kanan = tengah - 1 // yang dicari ada di sebelah kiri
		}
	}
	return found
}

func binSearchPenghuni(P tabPenghuni, nPenghuni int, X string) int {
	kiri, kanan, found := 0, nPenghuni-1, -1
	for kiri <= kanan && found == -1 {
		tengah := (kiri + kanan) / 2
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
// INSERTION SORT
// Mengambil satu data, menggeser data yang lebih besar (atau lebih
// kecil jika menurun), lalu menyisipkannya di posisi yang pas
// ============================================================

func insertionSortKamarByNomor(T *tabKamar, nKamar int, naik bool) {
	for i := 1; i < nKamar; i++ {
		temp := T[i] // data yang akan disisipkan
		j := i
		for j > 0 && ((naik && temp.nomor < T[j-1].nomor) ||
			(!naik && temp.nomor > T[j-1].nomor)) {
			T[j] = T[j-1] // geser ke kanan
			j--
		}
		T[j] = temp
	}
}

func insertionSortPenghuniByIdentitas(P *tabPenghuni, nPenghuni int, naik bool) {
	for i := 1; i < nPenghuni; i++ {
		temp := P[i]
		j := i
		for j > 0 && ((naik && temp.identitas < P[j-1].identitas) ||
			(!naik && temp.identitas > P[j-1].identitas)) {
			P[j] = P[j-1]
			j--
		}
		P[j] = temp
	}
}

// ============================================================
// SELECTION SORT
// Setiap putaran mencari nilai terkecil (atau terbesar jika
// menurun), lalu menukarnya ke posisi paling depan yang belum urut
// ============================================================

func selectionSortKamarByHarga(T *tabKamar, nKamar int, naik bool) {
	for i := 0; i < nKamar-1; i++ {
		idx := i // indeks data terpilih sementara
		for j := i + 1; j < nKamar; j++ {
			if (naik && T[j].harga < T[idx].harga) ||
				(!naik && T[j].harga > T[idx].harga) {
				idx = j
			}
		}
		T[i], T[idx] = T[idx], T[i] // tukar posisi
	}
}

func selectionSortPenghuniByTotal(P *tabPenghuni, nPenghuni int, naik bool) {
	for i := 0; i < nPenghuni-1; i++ {
		idx := i
		for j := i + 1; j < nPenghuni; j++ {
			if (naik && P[j].total < P[idx].total) ||
				(!naik && P[j].total > P[idx].total) {
				idx = j
			}
		}
		P[i], P[idx] = P[idx], P[i]
	}
}

// ============================================================
// CRUD KAMAR
// Tambah, ubah, hapus, pesan, dan batal pesan kamar
// ============================================================

// menambah kamar di posisi paling belakang array
func tambahKamar(T *tabKamar, nKamar *int) {
	var d Kamar
	if *nKamar >= NMAX { // validasi kapasitas array
		fmt.Println(MERAH+"Data kamar penuh, kapasitas maksimal", NMAX, RESET)
		return
	}
	d.nomor = bacaNomorKamar("Nomor kamar (contoh K07, 0 = batal) : ")
	if d.nomor == "0" {
		fmt.Println("Penambahan dibatalkan.")
		return
	}
	if len(d.nomor) > 6 {
		fmt.Println(MERAH + "Nomor kamar maksimal 6 karakter." + RESET)
		return
	}
	if seqSearchKamar(*T, *nKamar, d.nomor) != -1 { // nomor kamar tidak boleh kembar
		fmt.Println(MERAH+"Nomor kamar", d.nomor, "sudah terdaftar."+RESET)
		return
	}
	d.tipe = bacaTipe()
	d.fasilitas = bacaTeks("Fasilitas        : ")
	d.harga = bacaAngka("Harga per bulan  : ", 1, 100000000)
	d.status = "Tersedia" // kamar baru selalu kosong
	T[*nKamar] = d
	*nKamar++
	fmt.Println(HIJAU+"Kamar", d.nomor, "berhasil ditambahkan."+RESET)
}

// mengubah tipe, harga, dan fasilitas kamar yang ditemukan
func ubahKamar(T *tabKamar, nKamar int) {
	nomor := bacaNomorKamar("Nomor kamar yang diubah (0 = batal) : ")
	if nomor == "0" {
		fmt.Println("Perubahan dibatalkan.")
		return
	}
	idx := seqSearchKamar(*T, nKamar, nomor) // cari indeksnya dulu
	if idx == -1 {
		fmt.Println(MERAH+"Kamar", nomor, "tidak ditemukan."+RESET)
		return
	}
	tampilDetailKamar(T[idx])
	T[idx].tipe = bacaTipe()
	T[idx].harga = bacaAngka("Harga baru       : ", 1, 100000000)
	T[idx].fasilitas = bacaTeks("Fasilitas baru   : ")
	fmt.Println(HIJAU+"Data kamar", nomor, "berhasil diubah."+RESET)
}

// menghapus kamar dengan menggeser elemen array ke kiri lalu mengurangi jumlah data
func hapusKamar(T *tabKamar, nKamar *int, P tabPenghuni, nPenghuni int) {
	if *nKamar == 0 {
		fmt.Println("Belum ada data kamar.")
		return
	}
	target := bacaNomorKamar("Nomor kamar yang dihapus (0 = batal) : ")
	if target == "0" {
		fmt.Println("Penghapusan dibatalkan.")
		return
	}
	idx := seqSearchKamar(*T, *nKamar, target)
	if idx == -1 {
		fmt.Println(MERAH+"Kamar", target, "tidak ditemukan."+RESET)
		return
	}
	if T[idx].status != "Tersedia" { // kamar Terisi atau Dipesan tidak boleh dihapus
		fmt.Println(MERAH+"Kamar", target, "berstatus", T[idx].status, "sehingga tidak bisa dihapus."+RESET)
		return
	}
	for i := 0; i < nPenghuni; i++ { // jaga-jaga: pastikan tidak ada penghuni di kamar ini
		if P[i].nomorKamar == target {
			fmt.Println(MERAH + "Kamar masih tercatat pada data penghuni." + RESET)
			return
		}
	}
	if bacaAngka("Yakin hapus? (1 = ya, 0 = tidak) : ", 0, 1) == 0 {
		fmt.Println("Penghapusan dibatalkan.")
		return
	}
	for j := idx; j < *nKamar-1; j++ {
		T[j] = T[j+1] // geser ke kiri untuk menimpa data yang dihapus
	}
	*nKamar--
	fmt.Println(HIJAU+"Kamar", target, "berhasil dihapus."+RESET)
}

// mengganti status kamar dari asal ke tujuan, dipakai oleh pesan dan batal pesan
func ubahStatusKamar(T *tabKamar, nKamar int, asal, tujuan string) {
	target := bacaNomorKamar("Nomor kamar (0 = batal) : ")
	if target == "0" {
		fmt.Println("Aksi dibatalkan.")
		return
	}
	idx := seqSearchKamar(*T, nKamar, target)
	if idx == -1 {
		fmt.Println(MERAH+"Kamar", target, "tidak ditemukan."+RESET)
	} else if T[idx].status != asal {
		fmt.Println(MERAH+"Gagal, status kamar", target, "adalah", T[idx].status+RESET)
	} else {
		T[idx].status = tujuan
		fmt.Println(HIJAU+"Status kamar", target, "sekarang", tujuan+RESET)
	}
}

// submenu pemesanan
func pesanAtauBatal(T *tabKamar, nKamar int) {
	if nKamar == 0 {
		fmt.Println("Belum ada data kamar.")
		return
	}
	tampilTabelKamar(*T, nKamar)
	fmt.Println("1. Pesan Kamar")
	fmt.Println("2. Batal Pesan Kamar")
	fmt.Println("0. Kembali ke Menu")
	switch bacaAngka("Pilih aksi: ", 0, 2) {
	case 1:
		ubahStatusKamar(T, nKamar, "Tersedia", "Dipesan")
	case 2:
		ubahStatusKamar(T, nKamar, "Dipesan", "Tersedia")
	}
}

// ============================================================
// CRUD PENGHUNI
// Check-in, ubah data, dan check-out penghuni
// ============================================================

// check-in: hanya untuk kamar Tersedia, total dihitung otomatis
func tambahPenghuni(T *tabKamar, nk int, P *tabPenghuni, np *int) {
	var d Penghuni
	if *np >= NMAX {
		fmt.Println(MERAH+"Data penghuni penuh, kapasitas maksimal", NMAX, RESET)
		return
	}
	tampilTabelKamar(*T, nk)
	d.nomorKamar = bacaNomorKamar("Nomor kamar yang akan dihuni (0 = batal) : ")
	if d.nomorKamar == "0" {
		fmt.Println("Check-in dibatalkan.")
		return
	}
	idxK := seqSearchKamar(*T, nk, d.nomorKamar)
	if idxK == -1 {
		fmt.Println(MERAH+"Kamar", d.nomorKamar, "tidak ditemukan."+RESET)
		return
	}
	if T[idxK].status != "Tersedia" {
		fmt.Println(MERAH+"Kamar", d.nomorKamar, "berstatus", T[idxK].status+RESET)
		return
	}
	d.identitas = bacaDigit("NIK                     : ")
	if seqSearchPenghuni(*P, *np, d.identitas) != -1 { // NIK tidak boleh kembar
		fmt.Println(MERAH+"NIK", d.identitas, "sudah terdaftar."+RESET)
		return
	}
	d.nama = bacaTeks("Nama                    : ")
	d.telepon = bacaDigit("Telepon                 : ")
	d.alamat = bacaTeks("Alamat                  : ")
	d.tglMasuk = bacaTanggal()
	d.lama = bacaAngka("Lama (1-60 bulan)       : ", 1, 60)
	d.total = T[idxK].harga * d.lama
	P[*np] = d
	*np++
	T[idxK].status = "Terisi" // status kamar otomatis diperbarui
	fmt.Println(HIJAU+d.nama, "berhasil check-in. Total sewa:", rupiah(d.total)+RESET)
}

// perubahan ditampung dulu di variabel "baru", disimpan setelah dikonfirmasi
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
		fmt.Println(MERAH+"Penghuni dengan NIK", id, "tidak ditemukan."+RESET)
		return
	}
	baru := P[idx] // salinan data lama
	tampilDetailPenghuni(baru)
	fmt.Println(KUNING + "Ketik - untuk mempertahankan data lama." + RESET)
	baru.nama = bacaBaru("Nama", baru.nama)
	baru.telepon = bacaBaru("Telepon", baru.telepon)
	for !hanyaAngka(baru.telepon) {
		fmt.Println(MERAH + "Telepon hanya boleh angka." + RESET)
		baru.telepon = bacaBaru("Telepon", P[idx].telepon)
	}
	baru.alamat = bacaBaru("Alamat", baru.alamat)
	lama := bacaAngka(fmt.Sprintf("Lama dalam bulan [%d], 0 = tetap : ", baru.lama), 0, 60)
	if lama != 0 {
		baru.lama = lama
		idxK := seqSearchKamar(T, nk, baru.nomorKamar)
		if idxK != -1 {
			baru.total = T[idxK].harga * lama // total dihitung ulang
		}
	}
	if baru == P[idx] { // struct bisa dibandingkan langsung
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

// check-out: kamar dikosongkan lalu data penghuni digeser ke kiri
func hapusPenghuni(P *tabPenghuni, np *int, T *tabKamar, nk int) {
	if *np == 0 {
		fmt.Println("Belum ada data penghuni.")
		return
	}
	tampilTabelPenghuni(*P, *np)
	id := bacaTeks("NIK penghuni yang check-out (0 = batal) : ")
	if id == "0" {
		fmt.Println("Check-out dibatalkan.")
		return
	}
	idx := seqSearchPenghuni(*P, *np, id)
	if idx == -1 {
		fmt.Println(MERAH+"Penghuni dengan NIK", id, "tidak ditemukan."+RESET)
		return
	}
	tampilDetailPenghuni(P[idx])
	if bacaAngka("Yakin check-out? (1 = ya, 0 = tidak) : ", 0, 1) == 0 {
		fmt.Println("Check-out dibatalkan.")
		return
	}
	idxK := seqSearchKamar(*T, nk, P[idx].nomorKamar)
	if idxK != -1 {
		T[idxK].status = "Tersedia"
	}
	for i := idx; i < *np-1; i++ {
		P[i] = P[i+1]
	}
	*np--
	fmt.Println(HIJAU+"Penghuni", id, "berhasil check-out."+RESET)
}


// MENU CARI DATA
// Cari kamar, penghuni, atau kamar berdasarkan keterisian

// sequential search yang mengumpulkan SEMUA kamar dengan status tertentu
func cariKamarByStatus(T tabKamar, nk int) {
	var hasil tabKamar
	var n int
	status := "Tersedia"
	fmt.Println("1. Tersedia  2. Dipesan  3. Terisi")
	pilih := bacaAngka("Pilih keterisian: ", 1, 3)
	if pilih == 2 {
		status = "Dipesan"
	} else if pilih == 3 {
		status = "Terisi"
	}
	for i := 0; i < nk; i++ {
		if T[i].status == status {
			hasil[n] = T[i] // kamar yang cocok disalin ke array hasil
			n++
		}
	}
	if n == 0 {
		fmt.Println("Tidak ada kamar berstatus", status)
		return
	}
	tampilTabelKamar(hasil, n)
}

// T dan P dikirim sebagai salinan, jadi pengurutan untuk binary search tidak mengubah data asli
func cariKamarByNomor(T tabKamar, nk int) {
	var idx int
	fmt.Println("1. Sequential Search  2. Binary Search")
	metode := bacaAngka("Pilih metode: ", 1, 2)
	kunci := bacaNomorKamar("Nomor kamar (contoh K02): ")
	if metode == 1 {
		idx = seqSearchKamar(T, nk, kunci)
	} else {
		insertionSortKamarByNomor(&T, nk, true) // syarat binary search: data urut
		idx = binSearchKamar(T, nk, kunci)
	}
	if idx == -1 {
		fmt.Println(MERAH+"Kamar", kunci, "tidak ditemukan."+RESET)
	} else {
		tampilDetailKamar(T[idx])
	}
}

func cariPenghuni(P tabPenghuni, np int) {
	var idx int
	if np == 0 {
		fmt.Println("Belum ada data penghuni.")
		return
	}
	fmt.Println("1. Sequential Search  2. Binary Search")
	metode := bacaAngka("Pilih metode: ", 1, 2)
	kunci := bacaTeks("NIK penghuni: ")
	if metode == 1 {
		idx = seqSearchPenghuni(P, np, kunci)
	} else {
		insertionSortPenghuniByIdentitas(&P, np, true)
		idx = binSearchPenghuni(P, np, kunci)
	}
	if idx == -1 {
		fmt.Println(MERAH+"Penghuni dengan NIK", kunci, "tidak ditemukan."+RESET)
	} else {
		tampilDetailPenghuni(P[idx])
	}
}

func cari(T tabKamar, nk int, P tabPenghuni, np int) {
	jenis := -1
	for jenis != 0 { // tetap di submenu sampai memilih 0
		fmt.Println("\n=== CARI DATA ===")
		fmt.Println("1. Cari Kamar (Nomor)")
		fmt.Println("2. Cari Penghuni (NIK)")
		fmt.Println("3. Cari Kamar (Keterisian)")
		fmt.Println("0. Kembali ke Menu")
		jenis = bacaAngka("Pilih jenis pencarian: ", 0, 3)
		switch jenis {
		case 1:
			cariKamarByNomor(T, nk)
		case 2:
			cariPenghuni(P, np)
		case 3:
			cariKamarByStatus(T, nk)
		}
	}
}

// ============================================================
// MENU URUTKAN DATA
// Kamar dan penghuni, masing-masing bisa naik atau turun
// ============================================================

// true berarti menaik, false berarti menurun
func bacaArah() bool {
	fmt.Println("1. Menaik  2. Menurun")
	return bacaAngka("Pilih arah: ", 1, 2) == 1
}

func urutkanKamar(T *tabKamar, nk int) {
	fmt.Println("1. Harga (Selection Sort)")
	fmt.Println("2. Nomor Kamar (Insertion Sort)")
	pilih := bacaAngka("Urutkan berdasarkan: ", 1, 2)
	naik := bacaArah()
	if pilih == 1 {
		selectionSortKamarByHarga(T, nk, naik)
	} else {
		insertionSortKamarByNomor(T, nk, naik)
	}
	tampilTabelKamar(*T, nk)
}

func urutkanPenghuni(P *tabPenghuni, np int) {
	fmt.Println("1. Total Biaya (Selection Sort)")
	fmt.Println("2. NIK (Insertion Sort)")
	pilih := bacaAngka("Urutkan berdasarkan: ", 1, 2)
	naik := bacaArah()
	if pilih == 1 {
		selectionSortPenghuniByTotal(P, np, naik)
	} else {
		insertionSortPenghuniByIdentitas(P, np, naik)
	}
	tampilTabelPenghuni(*P, np)
}

func urutkan(T *tabKamar, nk int, P *tabPenghuni, np int) {
	fmt.Println("\n=== URUTKAN DATA ===")
	fmt.Println("1. Data Kamar")
	fmt.Println("2. Data Penghuni")
	fmt.Println("0. Kembali ke Menu")
	switch bacaAngka("Pilih data: ", 0, 2) {
	case 1:
		urutkanKamar(T, nk)
		tunggu()
	case 2:
		urutkanPenghuni(P, np)
		tunggu()
	}
}

// ============================================================
// LAPORAN
// Menghitung keterisian kamar dan pendapatan
// ============================================================

func laporan(T tabKamar, nk int, P tabPenghuni, np int) {
	var tersedia, dipesan, terisi, bulanan, kontrak int
	if nk == 0 {
		fmt.Println("Belum ada data kamar.")
		return
	}
	for i := 0; i < nk; i++ {
		if T[i].status == "Tersedia" {
			tersedia++
		} else if T[i].status == "Dipesan" {
			dipesan++
		} else {
			terisi++
			bulanan += T[i].harga // pendapatan hanya dari kamar terisi
		}
	}
	for i := 0; i < np; i++ {
		kontrak += P[i].total
	}
	persen := float64(terisi) / float64(nk) * 100 // float64 agar hasil bagi punya desimal
	fmt.Println("\n=============================================")
	fmt.Println("          LAPORAN KETERISIAN KOS")
	fmt.Println("=============================================")
	fmt.Printf("Total Kamar          : %d\n", nk)
	fmt.Printf("Tersedia             : %d\n", tersedia)
	fmt.Printf("Dipesan              : %d\n", dipesan)
	fmt.Printf("Terisi               : %d\n", terisi)
	fmt.Printf("Tingkat Keterisian   : %.1f%%\n", persen)
	fmt.Println("---------------------------------------------")
	fmt.Printf("Pendapatan per Bulan : %s\n", rupiah(bulanan))
	fmt.Printf("Total Nilai Kontrak  : %s\n", rupiah(kontrak))
	fmt.Println("=============================================")
}

// ============================================================
// TAMPILAN TABEL DAN KARTU
// %-10s = rata kiri selebar 10, %10s = rata kanan
// ============================================================

func warnaStatus(status string) string {
	if status == "Tersedia" {
		return HIJAU
	} else if status == "Dipesan" {
		return KUNING
	}
	return MERAH
}

// membuat garis tabel sesuai daftar lebar kolom ([]int = daftar angka)
func garisTabel(lebar []int) {
	fmt.Print(CYAN + "+")
	for k := 0; k < len(lebar); k++ {
		for i := 0; i < lebar[k]+2; i++ { // +2 untuk spasi kiri dan kanan
			fmt.Print("-")
		}
		fmt.Print("+")
	}
	fmt.Println(RESET)
}

func judul(teks string, lebar int) {
	// %*s mencetak spasi sebanyak angka yang diberikan, agar judul di tengah
	fmt.Printf("\n%*s%s%s%s\n", (lebar-len(teks))/2, "", TEBAL+CYAN, teks, RESET)
}

func barisDetail(label, isi, warna string) {
	fmt.Printf("| %-16s | %s%-36s%s |\n", label, warna, potong(isi, 36), RESET)
}

func tampilTabelKamar(T tabKamar, nKamar int) {
	const baris = "| %3s | %-6s | %-10s | %12s | %-24s | %s%-10s%s |\n"
	lebar := []int{3, 6, 10, 12, 24, 10}
	judul("=== DAFTAR KAMAR KOS ===", 84)
	garisTabel(lebar)
	fmt.Printf(baris, "No", "Nomor", "Tipe", "Harga/Bln", "Fasilitas", TEBAL, "Status", RESET)
	garisTabel(lebar)
	if nKamar == 0 {
		fmt.Printf("| %-80s |\n", "Belum ada data kamar.")
	}
	for i := 0; i < nKamar; i++ {
		k := T[i]
		fmt.Printf(baris, fmt.Sprint(i+1), potong(k.nomor, 6), k.tipe,
			rupiah(k.harga), potong(k.fasilitas, 24), warnaStatus(k.status), k.status, RESET)
	}
	garisTabel(lebar)
	fmt.Printf("Total kamar: %d\n", nKamar)
}

func formatTanggal(t Tanggal) string {
	return fmt.Sprintf("%02d/%02d/%04d", t.hari, t.bulan, t.tahun) // %02d: tambah 0 di depan jika 1 digit
}

func tampilTabelPenghuni(P tabPenghuni, nPenghuni int) {
	const baris = "| %3s | %-14s | %-16s | %-13s | %-12s | %-6s | %-10s | %6s | %14s |\n"
	lebar := []int{3, 14, 16, 13, 12, 6, 10, 6, 14}
	judul("=== DAFTAR PENGHUNI KOS ===", 122)
	garisTabel(lebar)
	fmt.Printf(baris, "No", "Nama", "NIK", "Telepon", "Alamat", "Kamar", "Tgl Masuk", "Lama", "Total")
	garisTabel(lebar)
	if nPenghuni == 0 {
		fmt.Printf("| %-118s |\n", "Belum ada data penghuni.")
	}
	for i := 0; i < nPenghuni; i++ {
		p := P[i]
		fmt.Printf(baris, fmt.Sprint(i+1), potong(p.nama, 14), potong(p.identitas, 16),
			potong(p.telepon, 13), potong(p.alamat, 12), potong(p.nomorKamar, 6),
			formatTanggal(p.tglMasuk), fmt.Sprintf("%d bln", p.lama), rupiah(p.total))
	}
	garisTabel(lebar)
	fmt.Printf("Total penghuni aktif: %d\n", nPenghuni)
}

func tampilDetailKamar(k Kamar) {
	lebar := []int{16, 36}
	judul("=== DETAIL KAMAR ===", 59)
	garisTabel(lebar)
	barisDetail("Nomor Kamar", k.nomor, "")
	barisDetail("Tipe", k.tipe, "")
	barisDetail("Harga / Bulan", rupiah(k.harga), "")
	barisDetail("Fasilitas", k.fasilitas, "")
	barisDetail("Status", k.status, warnaStatus(k.status))
	garisTabel(lebar)
}

func tampilDetailPenghuni(p Penghuni) {
	lebar := []int{16, 36}
	judul("=== DETAIL PENGHUNI ===", 59)
	garisTabel(lebar)
	barisDetail("Nama", p.nama, "")
	barisDetail("NIK", p.identitas, "")
	barisDetail("Telepon", p.telepon, "")
	barisDetail("Alamat", p.alamat, "")
	barisDetail("Nomor Kamar", p.nomorKamar, "")
	barisDetail("Tanggal Masuk", formatTanggal(p.tglMasuk), "")
	barisDetail("Lama Menginap", fmt.Sprintf("%d bulan", p.lama), "")
	barisDetail("Total Biaya", rupiah(p.total), HIJAU)
	garisTabel(lebar)
}

// ============================================================
// LAYAR PEMBUKA DAN MENU UTAMA
// ============================================================

// logo ASCII; tanda ` membuat teks dicetak apa adanya
func tampilLogo() {
	fmt.Println(CYAN + `
        /\
       /  \      K O S A N
      / [] \     Kelola kamar & penghuni
     |  __  |
     |_|  |_|` + RESET)
}

func tampilMenu() {
	garis := CYAN + "+=================================================+" + RESET
	fmt.Println(garis)
	fmt.Printf("|%14s%s%-35s%s|\n", "", TEBAL+CYAN, "SISTEM MANAJEMEN KOS", RESET)
	fmt.Println(garis)
	fmt.Printf("| %-24s %-22s |\n", "1. Tambah Kamar", "7. Check-out Penghuni")
	fmt.Printf("| %-24s %-22s |\n", "2. Ubah Kamar", "8. Cari Data")
	fmt.Printf("| %-24s %-22s |\n", "3. Hapus Kamar", "9. Urutkan Data")
	fmt.Printf("| %-24s %-22s |\n", "4. Pesan/Batal Pesan", "10. Tampilkan Data")
	fmt.Printf("| %-24s %-22s |\n", "5. Check-in Penghuni", "11. Laporan")
	fmt.Printf("| %-24s %-22s |\n", "6. Ubah Penghuni", "0. Keluar")
	fmt.Println(garis)
}

// ============================================================
// PROGRAM UTAMA
// Hanya menyiapkan data dan memanggil fungsi sesuai pilihan menu
// ============================================================

func main() {
	var K tabKamar
	var P tabPenghuni
	var nk, np int

	isiDataAwalKamar(&K, &nk) // & mengirim alamat variabel (pointer)
	isiDataAwalPenghuni(&P, &np)
	tampilLogo()

	pilih := -1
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
			urutkan(&K, nk, &P, np)
		case 10:
			tampilTabelKamar(K, nk)
			tampilTabelPenghuni(P, np)
			tunggu()
		case 11:
			laporan(K, nk, P, np)
			tunggu()
		case 0:
			fmt.Println("Terima kasih.")
		}
	}
}