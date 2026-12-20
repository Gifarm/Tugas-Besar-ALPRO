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

/*
 I.S.: T dan nKamar sembarang
 F.S.: T terisi 6 data awal kamar, nKamar = 6
*/
func isiDataAwalKamar(T *tabKamar, nKamar *int) {
	T[0].nomor = "K01"
	T[0].tipe = "Standard"
	T[0].fasilitas = "Kasur,Lemari,WiFi"
	T[0].status = "terisi"
	T[0].harga = 900000

	T[1].nomor = "K02"
	T[1].tipe = "Standard"
	T[1].fasilitas = "Kasur,Lemari,WiFi"
	T[1].status = "tersedia"
	T[1].harga = 900000

	T[2].nomor = "K03"
	T[2].tipe = "AC"
	T[2].fasilitas = "AC,Kasur,Meja,WiFi"
	T[2].status = "dipesan"
	T[2].harga = 1350000

	T[3].nomor = "K04"
	T[3].tipe = "AC"
	T[3].fasilitas = "AC,Kasur,Meja,WiFi"
	T[3].status = "terisi"
	T[3].harga = 1350000

	T[4].nomor = "K05"
	T[4].tipe = "VIP"
	T[4].fasilitas = "AC,KamarMandiDalam,TV"
	T[4].status = "tersedia"
	T[4].harga = 1850000

	T[5].nomor = "K06"
	T[5].tipe = "Standard"
	T[5].fasilitas = "Kasur,Lemari"
	T[5].status = "tersedia"
	T[5].harga = 850000

	*nKamar = 6
}


/*
// I.S.: P dan nPenghuni sembarang
// F.S.: P terisi 2 data awal penghuni, nPenghuni = 2
*/
func isiDataPenghuni(P *tabPenghuni, nPenghuni *int) {
	P[0].nama = "Raka"
	P[0].identitas = "32730101"
	P[0].telepon = "0812345601"
	P[0].alamat = "Bandung"
	P[0].nomorKamar = "K01"
	P[0].tglMasuk.hari = 1
	P[0].tglMasuk.bulan = 8
	P[0].tglMasuk.tahun = 2026
	P[0].lama = 5
	P[0].total = 900000 * 5

	P[1].nama = "Sinta"
	P[1].identitas = "32730102"
	P[1].telepon = "0812345602"
	P[1].alamat = "Cimahi"
	P[1].nomorKamar = "K04"
	P[1].tglMasuk.hari = 15
	P[1].tglMasuk.bulan = 9
	P[1].tglMasuk.tahun = 2026
	P[1].lama = 3
	P[1].total = 1350000 * 3

	*nPenghuni = 2
}

/*
 I.S.: T terdefinisi berisi nKamar data kamar, 0 akan menampilkan pesan dalam tabel
 F.S.: Tabel data kamar ditampilkan dan ringkasan jumlah data
*/
func tampilTabelKamar(T tabKamar, nKamar int) {
	var i int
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
			fmt.Printf("| %-3d | %-6s | %-10s | %12d | %-24s | %-10s |\n",
				i+1,
				T[i].nomor,
				T[i].tipe,
				T[i].harga,
				T[i].fasilitas,
				T[i].status,
			)
		}
	}

	fmt.Println(garis)
	fmt.Printf("Total kamar tercatat: %d\n", nKamar)
}
/*
I.S.: P terdefinisi berisi nPenghuni data penghuni, 0 akan menampilkan pesan dalam tabel
F.S.: Tabel data penghuni tercetak dengan format tanggal DD/MM/YYYY dan ringkasan jumlah data
*/
func tampilTabelPenghuni(P tabPenghuni, nPenghuni int) {
	var i int
	const garis = "+-----+----------------+--------------+--------------+--------------+--------+------------+------+--------------+"

	fmt.Println()
	fmt.Println("                              === DAFTAR PENGHUNI KOS ===")
	fmt.Println(garis)
	fmt.Printf("| %-3s | %-14s | %-12s | %-12s | %-12s | %-6s | %-10s | %4s | %12s |\n",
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
	
	isiDataAwalKamar(&K, &nk)
	isiDataPenghuni(&P, &np)
	
	pilih = -1
	for pilih != 0 {
		fmt.Println()
		tampilMenu()
		fmt.Print("Pilih menu: ")
		fmt.Scan(&pilih)
		// switch-case dikasih di progres 1.2
		
		switch pilih {
		case 1:
			//tambahKamar(&K, &nk)
		case 2:
			//hapusKamar(&K, &nk, P, np)
		case 3:
			tampilTabelKamar(K, nk)
			tampilTabelPenghuni(P, np)
		case 0:
			fmt.Println("Terima kasih.")
		default:
			fmt.Println("Menu tidak valid. Silakan coba lagi.")
		}
	}
	
}