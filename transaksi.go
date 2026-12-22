package dompet

import "time"

// Transaksi menyimpan informasi satu aktivitas pada dompet.
type Transaksi struct {
	id        string
	jenis     string
	jumlah    int64
	waktu     time.Time
}

// ID mengembalikan identitas transaksi.
func (t *Transaksi) ID() string {
	return t.id
}

// Jenis mengembalikan jenis transaksi.
func (t *Transaksi) Jenis() string {
	return t.jenis
}

// Jumlah mengembalikan nominal transaksi.
func (t *Transaksi) Jumlah() int64 {
	return t.jumlah
}

// Waktu mengembalikan waktu transaksi.
func (t *Transaksi) Waktu() time.Time {
	return t.waktu
}
