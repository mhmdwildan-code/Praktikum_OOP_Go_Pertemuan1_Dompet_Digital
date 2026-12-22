package main

import (
	"fmt"
	"log"

	"praktikum/dompet"
)

func main() {
	// Membuat data pemilik dompet.
	pemilik, err := dompet.NewPengguna("P001", "Wildan", "wildan@email.com")
	if err != nil {
		log.Fatal(err)
	}

	// Membuat dompet dengan saldo awal Rp100.000.
	d, err := dompet.NewDompet("D001", pemilik.ID(), 100000)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("===== APLIKASI DOMPET DIGITAL =====")
	fmt.Println("Pemilik :", pemilik.Nama())
	fmt.Println("Saldo awal:", rupiah(d.Saldo()))

	// Contoh transaksi berhasil.
	transaksi, err := d.Bayar(30000)
	if err != nil {
		fmt.Println("Pembayaran gagal:", err)
	} else {
		fmt.Println("Pembayaran berhasil:", rupiah(transaksi.Jumlah()))
		fmt.Println("Saldo sekarang:", rupiah(d.Saldo()))
	}

	// Contoh transaksi ditolak karena saldo tidak cukup.
	_, err = d.Bayar(100000)
	if err != nil {
		fmt.Println("Pembayaran kedua ditolak:", err)
	}
	fmt.Println("Saldo setelah transaksi ditolak:", rupiah(d.Saldo()))

	// Contoh top-up berhasil.
	topUp, err := d.TopUp(50000)
	if err != nil {
		fmt.Println("Top-up gagal:", err)
	} else {
		fmt.Println("Top-up berhasil:", rupiah(topUp.Jumlah()))
		fmt.Println("Saldo akhir:", rupiah(d.Saldo()))
	}
}

func rupiah(jumlah int64) string {
	return fmt.Sprintf("Rp%d", jumlah)
}
