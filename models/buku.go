package models

// Struct Buku
type Buku struct {
	ID       int
	Judul    string
	Penulis  string
	Status   string // "Tersedia" atau "Dipinjam"
}
