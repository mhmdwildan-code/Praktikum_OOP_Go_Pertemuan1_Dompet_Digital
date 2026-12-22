# Praktikum OOP Go – Pertemuan 1
## Studi Kasus: Aplikasi Dompet Digital

**Nama:** Muhamad Wildan  
**NIM:** 25260026  
**Program Studi:** Teknik Informatika

## Tujuan
Menerapkan `struct`, `method`, dan enkapsulasi pada Go. Aturan bisnis utama: saldo dompet tidak boleh negatif.

## Struktur folder
```text
.
├── dompet/
│   ├── dompet.go
│   ├── pengguna.go
│   ├── transaksi.go
│   └── dompet_test.go
├── dokumen/
│   ├── prompt-langkah-a.md
│   ├── prompt-langkah-b.md
│   ├── prompt-langkah-c.md
│   └── eksperimen-enkapsulasi.md
├── main.go
├── go.mod
├── compose.yaml
└── README.md
```

## Langkah A – Pemodelan tanpa kode
Terdapat tiga struct:
- `Pengguna`: menyimpan ID, nama, dan email.
- `Dompet`: menyimpan ID dompet, ID pemilik, dan saldo.
- `Transaksi`: menyimpan ID, jenis, jumlah, dan waktu transaksi.

Field yang diawali huruf kecil (`id`, `nama`, `saldo`, dan lainnya) tidak diekspor sehingga package `main` tidak dapat mengubahnya secara langsung. Method getter menyediakan akses baca yang terkontrol.

Aturan yang dijaga:
1. Saldo awal tidak boleh negatif.
2. Nominal top-up dan pembayaran harus lebih dari nol.
3. Pembayaran tidak boleh melebihi saldo.
4. Jika pembayaran ditolak, saldo tidak berubah.

Method `TopUp` dan `Bayar` menjaga aturan saldo. Keduanya menggunakan pointer receiver (`*Dompet`) karena mengubah saldo pada objek dompet yang sama.

`NewDompet` adalah constructor berbentuk fungsi. Fungsi ini memeriksa data awal sebelum mengembalikan objek. Jika data tidak valid, fungsi mengembalikan error dan tidak membuat dompet.

## Langkah B – Implementasi dan menjalankan
Pastikan Docker Desktop berjalan. Buka terminal pada folder proyek, lalu jalankan:

```bash
docker compose run --rm app go run .
```

Untuk menjalankan unit test:

```bash
docker compose run --rm app go test -v ./...
```

Untuk merapikan format dan memeriksa kode:

```bash
docker compose run --rm app go fmt ./...
docker compose run --rm app go vet ./...
```

Output utama yang diharapkan:
- Pembayaran Rp30.000 dari saldo Rp100.000 berhasil, saldo menjadi Rp70.000.
- Pembayaran Rp100.000 ditolak karena saldo tidak cukup, saldo tetap Rp70.000.
- Top-up Rp50.000 berhasil, saldo menjadi Rp120.000.

## Langkah C – Eksperimen enkapsulasi
Ikuti instruksi pada `dokumen/eksperimen-enkapsulasi.md`. Percobaan dilakukan dengan menambahkan sementara akses `d.saldo = -50000` dari `main.go`, menjalankan program, mencatat error compiler, lalu menghapus baris percobaan agar program kembali bisa dijalankan.

Kesimpulan: enkapsulasi Go ditentukan oleh package dan aturan ekspor identifier. Field huruf kecil tidak dapat diakses dari package lain. Jika struct disalin ke package `main`, field huruf kecil dapat diakses oleh kode lain dalam package `main`; karena itu enkapsulasi bukan private-per-object seperti pada Java.

## Catatan desain
Project ini sengaja belum menggunakan interface, embedding, atau inheritance. Fokusnya adalah materi Pertemuan 1. `Transaksi` menjadi data hasil operasi, bukan implementasi composition/embedding.

## Pertanyaan yang harus bisa dijelaskan
1. Mengapa field saldo diawali huruf kecil?
2. Mengapa `Bayar` dan `TopUp` menggunakan pointer receiver?
3. Apa fungsi `NewDompet` dan apa yang terjadi jika saldo awal negatif?
4. Enkapsulasi di Go berlaku berdasarkan apa?
5. Mengapa saldo tidak berubah ketika pembayaran ditolak?
