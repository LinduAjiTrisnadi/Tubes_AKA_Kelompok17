package main

import (
	"fmt"
	"net/http"
	"time"
)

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

func handlerUkur(w http.ResponseWriter, r *http.Request) {
	var awal, akhir, step, jumlah, i int
	var metode string
	var d daftarHasil

	fmt.Sscan(r.FormValue("awal"), &awal)
	fmt.Sscan(r.FormValue("akhir"), &akhir)
	fmt.Sscan(r.FormValue("step"), &step)
	metode = r.FormValue("metode")

	if awal < 1 || awal > akhir || akhir > NBATAS || step < 1 {
		http.Error(w, "syarat: 1 <= awal <= akhir <= 35 dan step >= 1", http.StatusBadRequest)
	} else if metode != "rekursif" && metode != "iteratif" && metode != "keduanya" {
		http.Error(w, "metode harus rekursif, iteratif, atau keduanya", http.StatusBadRequest)
	} else {
		ukurSemua(awal, akhir, step, metode, &d, &jumlah)

		fmt.Fprint(w, "[")
		for i = 0; i < jumlah; i++ {
			if i > 0 {
				fmt.Fprint(w, ",")
			}
			fmt.Fprintf(w, "{\"n\":%d,\"langkah\":%d,\"ulang\":%d,\"rek_ns\":%d,\"iter_ns\":%d,\"benar\":%d}",
				d[i].n, d[i].langkah, d[i].ulang, d[i].rekNs, d[i].iterNs, d[i].benar)
		}
		fmt.Fprint(w, "]")
	}
}

func main() {
	http.Handle("/", http.FileServer(http.Dir("static")))
	http.HandleFunc("/api/ukur", handlerUkur)

	fmt.Println("Server berjalan. Buka di browser: http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
