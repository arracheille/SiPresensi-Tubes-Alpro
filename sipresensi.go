package main

import "fmt"

type Kehadiran struct {
	Pertemuan int
	Status    string
}

type Mahasiswa struct {
	NIM       string
	Nama      string
	Kelas     string
	Kehadiran []Kehadiran
}

var absensi []Mahasiswa

func main() {
	var mhs Mahasiswa
	for {
		fmt.Scan(&mhs.NIM, &mhs.Nama, &mhs.Kelas, &mhs.Kehadiran)
		if mhs.NIM == "selesai" {
			break
		}
	}
}