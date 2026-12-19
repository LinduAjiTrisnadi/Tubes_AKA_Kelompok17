package main

import (
	"fmt"
	"net/http"
)

// Dipanggil oleh halaman web: /api/ukur?awal=1&akhir=30&step=5&metode=keduanya
// Hasilnya ditulis sebagai teks JSON (susunan data yang dibaca JavaScript).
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
	// file di folder static/ (index.html, chart.umd.js, data/) disajikan apa adanya
	http.Handle("/", http.FileServer(http.Dir("static")))
	http.HandleFunc("/api/ukur", handlerUkur)

	fmt.Println("Server berjalan. Buka di browser: http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
