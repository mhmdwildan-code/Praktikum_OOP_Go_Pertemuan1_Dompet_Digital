package dompet_test

import (
	"errors"
	"testing"

	"praktikum/dompet"
)

func TestNewDompetMenolakSaldoNegatif(t *testing.T) {
	_, err := dompet.NewDompet("D001", "P001", -1)
	if !errors.Is(err, dompet.ErrSaldoAwalTidakValid) {
		t.Fatalf("seharusnya saldo awal negatif ditolak, error: %v", err)
	}
}

func TestTopUpBerhasil(t *testing.T) {
	d, err := dompet.NewDompet("D001", "P001", 100000)
	if err != nil {
		t.Fatal(err)
	}

	_, err = d.TopUp(50000)
	if err != nil {
		t.Fatal(err)
	}
	if d.Saldo() != 150000 {
		t.Fatalf("saldo seharusnya 150000, didapat %d", d.Saldo())
	}
}

func TestTopUpMenolakJumlahNolAtauNegatif(t *testing.T) {
	d, _ := dompet.NewDompet("D001", "P001", 100000)

	_, err := d.TopUp(0)
	if !errors.Is(err, dompet.ErrJumlahTidakValid) {
		t.Fatalf("jumlah nol seharusnya ditolak, error: %v", err)
	}
	if d.Saldo() != 100000 {
		t.Fatalf("saldo tidak boleh berubah, didapat %d", d.Saldo())
	}
}

func TestBayarBerhasil(t *testing.T) {
	d, _ := dompet.NewDompet("D001", "P001", 100000)

	_, err := d.Bayar(30000)
	if err != nil {
		t.Fatal(err)
	}
	if d.Saldo() != 70000 {
		t.Fatalf("saldo seharusnya 70000, didapat %d", d.Saldo())
	}
}

func TestBayarMelebihiSaldoDitolakDanSaldoTetap(t *testing.T) {
	d, _ := dompet.NewDompet("D001", "P001", 70000)

	_, err := d.Bayar(100000)
	if !errors.Is(err, dompet.ErrSaldoTidakCukup) {
		t.Fatalf("seharusnya transaksi ditolak karena saldo tidak cukup, error: %v", err)
	}
	if d.Saldo() != 70000 {
		t.Fatalf("saldo harus tetap 70000, didapat %d", d.Saldo())
	}
}

func TestBayarMenolakJumlahNegatif(t *testing.T) {
	d, _ := dompet.NewDompet("D001", "P001", 70000)

	_, err := d.Bayar(-1000)
	if !errors.Is(err, dompet.ErrJumlahTidakValid) {
		t.Fatalf("jumlah negatif seharusnya ditolak, error: %v", err)
	}
	if d.Saldo() != 70000 {
		t.Fatalf("saldo tidak boleh berubah, didapat %d", d.Saldo())
	}
}
