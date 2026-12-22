# Prompt Langkah B – Implementasi kode

Berdasarkan hasil pemodelan Langkah A, buat implementasi Go untuk aplikasi dompet digital dengan ketentuan:
- module tetap `praktikum`;
- package terpisah bernama `dompet`;
- semua field data menggunakan huruf kecil agar tidak diekspor;
- sediakan constructor `NewPengguna` dan `NewDompet` untuk validasi data awal;
- sediakan getter untuk membaca data yang diperlukan;
- method `TopUp` dan `Bayar` menggunakan pointer receiver;
- pembayaran harus ditolak jika nominal tidak valid atau saldo tidak cukup;
- saldo tidak boleh berubah jika transaksi gagal;
- gunakan standard library saja;
- sertakan `main.go` yang memperlihatkan satu pembayaran berhasil dan satu pembayaran ditolak;
- sertakan unit test untuk aturan bisnis.

Jangan gunakan interface, embedding, inheritance, atau fitur materi pertemuan berikutnya. Tampilkan nama file dan isi setiap file secara terpisah.
