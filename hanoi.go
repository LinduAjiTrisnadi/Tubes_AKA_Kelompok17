package main

const NMAX = 40
const NBATAS = 35

type tiang struct {
	isi  [NMAX]int
	atas int
}

type menara [3]tiang

type hasil struct {
	n, langkah, ulang int
	rekNs, iterNs     int
	benar             int
}

type daftarHasil [NBATAS]hasil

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

func pindah(m *menara, dari, ke int) {
	var d int

	m[dari].atas = m[dari].atas - 1
	d = m[dari].isi[m[dari].atas]
	m[ke].isi[m[ke].atas] = d
	m[ke].atas = m[ke].atas + 1
}

func hanoiRekursif(m *menara, n, asal, tujuan, bantu int) int {
	var total int

	if n == 0 {
		return 0
	} else {
		total = hanoiRekursif(m, n-1, asal, bantu, tujuan)
		pindah(m, asal, tujuan)
		total = total + 1
		total = total + hanoiRekursif(m, n-1, bantu, tujuan, asal)
		return total
	}
}

func hitungLangkah(n int) int {
	var i, pangkat int

	pangkat = 1
	for i = 1; i <= n; i++ {
		pangkat = pangkat * 2
	}
	return pangkat - 1
}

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

	if n%2 == 0 {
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
