package dompet

import "errors"

var ErrDataPenggunaTidakValid = errors.New("data pengguna tidak valid")

// Pengguna menyimpan identitas pemilik dompet.
type Pengguna struct {
	id    string
	nama  string
	email string
}

// NewPengguna membuat pengguna setelah memeriksa data awal.
func NewPengguna(id, nama, email string) (*Pengguna, error) {
	if id == "" || nama == "" || email == "" {
		return nil, ErrDataPenggunaTidakValid
	}

	return &Pengguna{
		id:    id,
		nama:  nama,
		email: email,
	}, nil
}

func (p *Pengguna) ID() string {
	return p.id
}

func (p *Pengguna) Nama() string {
	return p.nama
}

func (p *Pengguna) Email() string {
	return p.email
}
