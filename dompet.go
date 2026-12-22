package dompet

import (
	"errors"
	"fmt"
	"time"
)

var (
	ErrSaldoAwalTidakValid = errors.New("saldo awal tidak boleh negatif")
	ErrJumlahTidakValid    = errors.New("jumlah transaksi harus lebih dari nol")
	ErrSaldoTidakCukup     = errors.New("saldo tidak mencukupi")
)

// Dompet menyimpan saldo dan identitas pemiliknya.
// Field dibuat huruf kecil agar tidak dapat diubah langsung dari package lain.
type Dompet struct {
	id       string
	pemilikID string
	saldo    int64
}

// NewDompet membuat dompet baru dan memvalidasi saldo awal.
func NewDompet(id, pemilikID string, saldoAwal int64) (*Dompet, error) {
	if id == "" || pemilikID == "" {
		return nil, errors.New("ID dompet dan ID pemilik wajib diisi")
	}
	if saldoAwal < 0 {
		return nil, ErrSaldoAwalTidakValid
	}

	return &Dompet{
		id:        id,
		pemilikID: pemilikID,
		saldo:     saldoAwal,
	}, nil
}

// ID mengembalikan ID dompet.
func (d *Dompet) ID() string {
	return d.id
}

// PemilikID mengembalikan ID pemilik dompet.
func (d *Dompet) PemilikID() string {
	return d.pemilikID
}

// Saldo mengembalikan saldo tanpa memberikan akses untuk mengubahnya.
func (d *Dompet) Saldo() int64 {
	return d.saldo
}

// TopUp menambahkan saldo jika nominalnya valid.
func (d *Dompet) TopUp(jumlah int64) (*Transaksi, error) {
	if jumlah <= 0 {
		return nil, ErrJumlahTidakValid
	}

	d.saldo += jumlah
	return d.transaksiBaru("TOP UP", jumlah), nil
}

// Bayar mengurangi saldo jika nominal valid dan saldo mencukupi.
func (d *Dompet) Bayar(jumlah int64) (*Transaksi, error) {
	if jumlah <= 0 {
		return nil, ErrJumlahTidakValid
	}
	if jumlah > d.saldo {
		return nil, ErrSaldoTidakCukup
	}

	d.saldo -= jumlah
	return d.transaksiBaru("PEMBAYARAN", jumlah), nil
}

func (d *Dompet) transaksiBaru(jenis string, jumlah int64) *Transaksi {
	return &Transaksi{
		id:     fmt.Sprintf("TRX-%d", time.Now().UnixNano()),
		jenis:  jenis,
		jumlah: jumlah,
		waktu:  time.Now(),
	}
}
