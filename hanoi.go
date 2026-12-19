package main

import "time"

const NMAX = 40   // jumlah piringan maksimum yang muat di array tiang
const NBATAS = 35 // n maksimum yang boleh diminta dari web

// satu tiang = tumpukan piringan (stack) dari array
type tiang struct {
	isi  [NMAX]int
	atas int // jumlah piringan yang ada di tiang ini
}

// tiga tiang: indeks 0 = A, 1 = B, 2 = C
type menara [3]tiang

// satu baris hasil pengukuran untuk satu nilai n
type hasil struct {
	n, langkah, ulang int
	rekNs, iterNs     int // total waktu semua pengulangan (nanodetik)
	benar             int // 1 = hasil benar, 0 = hasil salah
}

type daftarHasil [NBATAS]hasil

// siapkan tiang A berisi n piringan (n paling bawah, 1 paling atas)
func siapkan(m *menara, n int) {
	var i int

	for i = 0; i < 3; i++ {
		m[i].atas = 0
	}
	for i = 0; i < n; i++ {
		m[0].isi[i] = n - i
	}
	m[0].atas = n
}

// pindahkan piringan teratas dari tiang "dari" ke tiang "ke"
func pindah(m *menara, dari, ke int) {
	var d int

	m[dari].atas = m[dari].atas - 1
	d = m[dari].isi[m[dari].atas]
	m[ke].isi[m[ke].atas] = d
	m[ke].atas = m[ke].atas + 1
}

// ---------------------------------------------------------
// ALGORITMA REKURSIF
// T(n) = 2T(n-1) + 1  -->  2^n - 1  -->  O(2^n)
// Fungsi mengembalikan jumlah langkah yang dikerjakannya.
// ---------------------------------------------------------
func hanoiRekursif(m *menara, n, asal, tujuan, bantu int) int {
	var total int

	if n == 0 { // kasus dasar: tidak ada yang dipindah
		return 0
	} else {
		total = hanoiRekursif(m, n-1, asal, bantu, tujuan)
		pindah(m, asal, tujuan)
		total = total + 1
		total = total + hanoiRekursif(m, n-1, bantu, tujuan, asal)
		return total
	}
}

// ---------------------------------------------------------
// ALGORITMA ITERATIF (pakai loop, tanpa memanggil diri sendiri)
// Loop 2^n - 1 kali, tiap putaran O(1)  -->  O(2^n)
// ---------------------------------------------------------

// pindahkan piringan secara legal antara tiang x dan y
func pindahLegal(m *menara, x, y int) {
	if m[x].atas == 0 {
		pindah(m, y, x)
	} else if m[y].atas == 0 {
		pindah(m, x, y)
	} else if m[x].isi[m[x].atas-1] < m[y].isi[m[y].atas-1] {
		pindah(m, x, y)
	} else {
		pindah(m, y, x)
	}
}

func hanoiIteratif(m *menara, n int) int {
	var asal, tujuan, bantu, temp, i, total, langkah int

	asal = 0
	tujuan = 2
	bantu = 1

	if n%2 == 0 { // jika n genap, tukar tujuan dan bantu
		temp = tujuan
		tujuan = bantu
		bantu = temp
	}

	langkah = 0
	total = hitungLangkah(n)
	for i = 1; i <= total; i++ {
		if i%3 == 1 {
			pindahLegal(m, asal, tujuan)
		} else if i%3 == 2 {
			pindahLegal(m, asal, bantu)
		} else {
			pindahLegal(m, bantu, tujuan)
		}
		langkah = langkah + 1
	}
	return langkah
}

// ---------------------------------------------------------
// FUNGSI BANTU
// ---------------------------------------------------------

// hitung 2^n - 1
func hitungLangkah(n int) int {
	var i, pangkat int

	pangkat = 1
	for i = 1; i <= n; i++ {
		pangkat = pangkat * 2
	}
	return pangkat - 1
}

// cek hasil: tiang A dan B kosong, tiang C berisi n..1,
// dan jumlah langkah = 2^n - 1
func cekHasil(m *menara, n, langkah int) bool {
	var i int
	var benar bool

	benar = true
	if langkah != hitungLangkah(n) {
		benar = false
	}
	if m[0].atas != 0 || m[1].atas != 0 || m[2].atas != n {
		benar = false
	}
	for i = 0; i < n && benar; i++ {
		if m[2].isi[i] != n-i {
			benar = false
		}
	}
	return benar
}

// berapa kali satu algoritma diulang untuk satu nilai n.
// Tujuannya: total pekerjaan sekitar 2 juta langkah, sehingga waktu yang
// diukur cukup besar dan tidak terpengaruh ketelitian jam komputer.
func jumlahUlang(n int) int {
	var ulang int

	ulang = 2000000 / hitungLangkah(n)
	if ulang < 1 {
		ulang = 1
	}
	if ulang > 100000 {
		ulang = 100000
	}
	return ulang
}

// ukur waktu untuk n = awal, awal+step, awal+2*step, ... sampai akhir.
// metode: "rekursif", "iteratif", atau "keduanya"
//
// Cara ukur: seluruh pengulangan dibungkus SATU kali start-stop.
// Menyiapkan tiang (siapkan) ikut terhitung, tetapi sama untuk kedua
// algoritma sehingga perbandingannya tetap adil.
func ukurSemua(awal, akhir, step int, metode string, d *daftarHasil, jumlah *int) {
	var n, r, ulang, langkah int
	var m menara
	var mulai time.Time
	var h hasil

	*jumlah = 0
	for n = awal; n <= akhir; n = n + step {
		ulang = jumlahUlang(n)
		h.n = n
		h.langkah = hitungLangkah(n)
		h.ulang = ulang
		h.rekNs = 0
		h.iterNs = 0
		h.benar = 1

		if metode != "iteratif" {
			mulai = time.Now()
			for r = 0; r < ulang; r++ {
				siapkan(&m, n)
				langkah = hanoiRekursif(&m, n, 0, 2, 1)
			}
			h.rekNs = int(time.Since(mulai).Nanoseconds())
			if !cekHasil(&m, n, langkah) {
				h.benar = 0
			}
		}
		if metode != "rekursif" {
			mulai = time.Now()
			for r = 0; r < ulang; r++ {
				siapkan(&m, n)
				langkah = hanoiIteratif(&m, n)
			}
			h.iterNs = int(time.Since(mulai).Nanoseconds())
			if !cekHasil(&m, n, langkah) {
				h.benar = 0
			}
		}

		d[*jumlah] = h
		*jumlah = *jumlah + 1
	}
}
