# Langkah C – Eksperimen enkapsulasi

## Percobaan 1: akses field dari package berbeda

1. Buka `main.go`.
2. Di dalam fungsi `main`, setelah dompet berhasil dibuat, tambahkan sementara:
   ```go
   d.saldo = -50000
   ```
3. Jalankan:
   ```bash
   docker compose run --rm app go run .
   ```
4. Prediksi: kompilasi gagal karena `saldo` adalah field tidak diekspor dari package `dompet`.
5. Pesan compiler Go umumnya berbentuk:
   ```text
   d.saldo undefined (cannot refer to unexported field saldo)
   ```
   Catat pesan aktual yang muncul pada perangkat sendiri karena nomor baris atau redaksi dapat berbeda menurut versi Go.
6. Hapus baris percobaan tersebut dan jalankan ulang program.

## Percobaan 2: field huruf kecil dalam package yang sama

Buat file sementara `eksperimen_satu_package.go` di folder root dengan isi:

```go
package main

import "fmt"

type DompetUji struct {
    saldo int64
}

func main() {
    d := DompetUji{saldo: 100000}
    d.saldo = -50000
    fmt.Println("Saldo setelah diubah:", d.saldo)
}
```

Untuk mencoba percobaan ini, simpan atau pindahkan sementara `main.go` utama ke luar folder proyek (agar tidak ada dua fungsi main), lalu jalankan:
```bash
docker compose run --rm app go run eksperimen_satu_package.go
```

Hasilnya akan menampilkan saldo negatif. Ini menunjukkan huruf kecil membatasi akses lintas package, bukan membatasi akses dari semua kode dalam package yang sama.

Setelah selesai, hapus file eksperimen dan kembalikan `main.go` utama.

## Kesimpulan
Di Go, aturan ekspor berlaku pada tingkat package. Field huruf kecil tidak dapat diakses dari package lain. Kode dalam package yang sama tetap dapat mengaksesnya, sehingga seluruh kode dalam package tersebut harus menjaga aturan data dengan baik.
