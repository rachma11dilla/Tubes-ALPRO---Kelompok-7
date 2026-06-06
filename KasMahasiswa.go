package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const MaksimalData = 100

type Mahasiswa struct {
	NIM             string
	Nama            string
	TotalDibayar    int
	TotalTunggakan  int
	TanggalBayar    string
	StatusLunas         bool
}

type tabelMahasiswa [MaksimalData]Mahasiswa

func initDataDummy(A *tabelMahasiswa, jumlahData *int) {
	A[0] = Mahasiswa{"1301210001", "Budi Santoso", 50000, 100000, "01-06-2026", false}
	A[1] = Mahasiswa{"1301210002", "Siti Aminah", 150000, 0, "02-06-2026", true}
	A[2] = Mahasiswa{"1301210003", "Andi Wijaya", 0, 150000, "-", false}
	A[3] = Mahasiswa{"1301210004", "Rina Kumala", 100000, 50000, "03-06-2026", false}
	*jumlahData = 4
}

func main() {
	var data tabelMahasiswa
	var jumlahData int = 0
	var pilihan int

	initDataDummy(&data, &jumlahData)

	for {
		fmt.Println("\n=== APLIKASI INFORMASI KAS MAHASISWA (SIKAS) ===")
		fmt.Println("1. Tambah Data Mahasiswa")
		fmt.Println("2. Ubah Data (Catat Pembayaran)")
		fmt.Println("3. Hapus Data Mahasiswa")
		fmt.Println("4. Tampilkan Semua Mahasiswa")
		fmt.Println("5. Cari Mahasiswa")
		fmt.Println("6. Urutkan Data")
		fmt.Println("7. Lihat Statistik Saldo & Kelunasan")
		fmt.Println("0. Keluar Aplikasi")
		fmt.Print("Pilih menu: ")
		fmt.Scanln(&pilihan)

		if pilihan == 0 {
			fmt.Println("Terima kasih telah menggunakan SIKAS!")
			break
		}

		switch pilihan {
		case 1:
			tambahMahasiswa(&data, &jumlahData)
		case 2:
			ubahMahasiswa(&data, jumlahData)
		case 3:
			hapusMahasiswa(&data, &jumlahData)
		case 4:
			tampilkanSemua(data, jumlahData)
		case 5:
			menuPencarian(data, jumlahData)
		case 6:
			menuPengurutan(&data, jumlahData)
		case 7:
			tampilkanStatistik(data, jumlahData)
		default:
			fmt.Println("Pilihan tidak valid!")
		}
	}
}

func tambahMahasiswa(A *tabelMahasiswa, jumlahData *int) {
	if *jumlahData >= MaksimalData {
		fmt.Println("Kapasitas penyimpanan penuh!")
		return
	}

	var mahasiswa Mahasiswa
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("\n--- Tambah Data Mahasiswa ---")
	fmt.Print("Masukkan NIM: ")
	fmt.Scanln(&mahasiswa.NIM)

	for i := 0; i < *jumlahData; i++ {
		if A[i].NIM == mahasiswa.NIM {
			fmt.Println("NIM sudah terdaftar!")
			return
		}
	}

	fmt.Print("Masukkan Nama (Bisa pakai spasi): ")
	nama, _ := reader.ReadString('\n')
	mahasiswa.Nama = strings.TrimSpace(nama)

	if mahasiswa.Nama == "" {
		nama, _ = reader.ReadString('\n')
		mahasiswa.Nama = strings.TrimSpace(nama)
	}

	fmt.Print("Masukkan Nominal Tunggakan Awal: ")
	fmt.Scanln(&mahasiswa.TotalTunggakan)

	if mahasiswa.TotalTunggakan < 0 {
		fmt.Println("Tunggakan tidak boleh negatif!")
		return
	}

	mahasiswa.TotalDibayar = 0

	if mahasiswa.TotalTunggakan <= 0 {
		mahasiswa.StatusLunas = true
	} else {
		mahasiswa.StatusLunas = false
	}

	mahasiswa.TanggalBayar = "-"

	A[*jumlahData] = mahasiswa
	*jumlahData = *jumlahData + 1

	fmt.Println("Data mahasiswa berhasil ditambahkan!")
}

func ubahMahasiswa(A *tabelMahasiswa, jumlahData int) {
	var cariNIM string
	fmt.Println("\n--- Catat Pembayaran Kas ---")
	fmt.Print("Masukkan NIM Mahasiswa: ")
	fmt.Scanln(&cariNIM)

	indeks := -1
	for i := 0; i < jumlahData; i++ {
		if A[i].NIM == cariNIM {
			indeks = i
		}
	}

	if indeks == -1 {
		fmt.Println("Data mahasiswa tidak ditemukan!")
		return
	}

	if A[indeks].StatusLunas {
		fmt.Println("Mahasiswa sudah lunas.")
		return
	}

	var nominal int

	fmt.Printf("Mahasiswa %s memiliki tunggakan Rp%d.\n", A[indeks].Nama, A[indeks].TotalTunggakan)
	fmt.Print("Masukkan nominal pembayaran: Rp")
	fmt.Scanln(&nominal)

	if nominal <= 0 {
	fmt.Println("Nominal harus lebih dari 0!")
	return
}

	fmt.Print("Masukkan tanggal pembayaran (dd-mm-yyyy): ")
	fmt.Scanln(&A[indeks].TanggalBayar)

	A[indeks].TotalDibayar += nominal
	A[indeks].TotalTunggakan -= nominal

	if A[indeks].TotalTunggakan <= 0 {
		A[indeks].TotalTunggakan = 0
		A[indeks].StatusLunas = true
		fmt.Println("Pembayaran berhasil! Status mahasiswa kini LUNAS.")
	} else {
		fmt.Printf("Pembayaran berhasil! Sisa tunggakan: Rp%d\n", A[indeks].TotalTunggakan)
	}
}

func hapusMahasiswa(A *tabelMahasiswa, jumlahData *int) {
	var cariNIM string
	fmt.Println("\n--- Hapus Data Mahasiswa ---")
	fmt.Print("Masukkan NIM Mahasiswa yang akan dihapus: ")
	fmt.Scanln(&cariNIM)

	indeks := -1
	for i := 0; i < *jumlahData; i++ {
		if A[i].NIM == cariNIM {
			indeks = i
		}
	}

	if indeks == -1 {
		fmt.Println("Data mahasiswa tidak ditemukan!")
		return
	}

	for i := indeks; i < *jumlahData-1; i++ {
		A[i] = A[i+1]
	}
	*jumlahData = *jumlahData - 1
	fmt.Println("Data mahasiswa berhasil dihapus!")
}

func tampilkanSemua(A tabelMahasiswa, jumlahData int) {
	fmt.Println("\n--- Daftar Mahasiswa ---")
	if jumlahData == 0 {
		fmt.Println("Belum ada data mahasiswa.")
		return
	}
	for i := 0; i < jumlahData; i++ {
		status := "Belum Lunas"
		if A[i].StatusLunas {
			status = "Lunas"
		}
		fmt.Printf("%d. NIM: %s | Nama: %s | Bayar: Rp%d | Tunggakan: Rp%d | Tgl Bayar: %s | Status: %s\n",
	i+1,
	A[i].NIM,
	A[i].Nama,
	A[i].TotalDibayar,
	A[i].TotalTunggakan,
	A[i].TanggalBayar,
	status)
	}
}

func menuPencarian(A tabelMahasiswa, jumlahData int) {
	var pilihanCari int
	fmt.Println("\n--- MENU PENCARIAN ---")
	fmt.Println("1. Cari status pembayaran berdasarkan NIM (Sequential Search)")
	fmt.Println("2. Cari status pembayaran berdasarkan NIM (Binary Search)")
	fmt.Print("Pilih metode pencarian: ")
	fmt.Scanln(&pilihanCari)

	if pilihanCari == 1 {
		var targetNIM string
		fmt.Print("\nMasukkan NIM yang dicari: ")
		fmt.Scanln(&targetNIM)

		i := 0
		ditemukan := -1

		for i < jumlahData && ditemukan == -1 {
			if A[i].NIM == targetNIM {
				ditemukan = i
			}
			i++
		}

		if ditemukan != -1 {
			status := "Belum Lunas"
			if A[ditemukan].StatusLunas {
				status = "Lunas"
			}
			fmt.Printf("\nData Ditemukan!\nNama: %s\nTunggakan: Rp%d\nStatus: %s\n", A[ditemukan].Nama, A[ditemukan].TotalTunggakan, status)
		} else {
			fmt.Println("\nData mahasiswa tidak ditemukan.")
		}

	} else if pilihanCari == 2 {
		var targetNIM string
		fmt.Print("\nMasukkan NIM yang dicari: ")
		fmt.Scanln(&targetNIM)

		for pass := 1; pass < jumlahData; pass++ {
			temp := A[pass]
			j := pass
			for j > 0 && temp.NIM < A[j-1].NIM {
				A[j] = A[j-1]
				j--
			}
			A[j] = temp
		}

		kiri := 0
		kanan := jumlahData - 1
		ditemukan := -1

		for ditemukan == -1 && kiri <= kanan {
			tengah := (kiri + kanan) / 2
			if targetNIM == A[tengah].NIM {
				ditemukan = tengah
			} else if targetNIM < A[tengah].NIM {
				kanan = tengah - 1
			} else {
				kiri = tengah + 1
			}
		}

		if ditemukan != -1 {
			status := "Belum Lunas"
			if A[ditemukan].StatusLunas {
				status = "Lunas"
			}
			fmt.Printf("\nData Ditemukan!\nNama: %s\nTunggakan: Rp%d\nStatus: %s\n", A[ditemukan].Nama, A[ditemukan].TotalTunggakan, status)
		} else {
			fmt.Println("\nData mahasiswa tidak ditemukan.")
		}
	} else {
		fmt.Println("Pilihan tidak valid.")
	}
}

func menuPengurutan(A *tabelMahasiswa, jumlahData int) {
	var pilihanSort int
	fmt.Println("\n--- MENU PENGURUTAN ---")
	fmt.Println("1. Urutkan berdasarkan Nama (Selection Sort)")
	fmt.Println("2. Urutkan berdasarkan Total Tunggakan Tertinggi (Insertion Sort)")
	fmt.Print("Pilih metode pengurutan: ")
	fmt.Scanln(&pilihanSort)

	if pilihanSort == 1 {

		for pass := 0; pass < jumlahData-1; pass++ {
			indeksMinimum := pass
			for i := pass + 1; i < jumlahData; i++ {
				if A[i].Nama < A[indeksMinimum].Nama {
					indeksMinimum = i
				}
			}
			temp := A[pass]
			A[pass] = A[indeksMinimum]
			A[indeksMinimum] = temp
		}
		fmt.Println("\nData berhasil diurutkan berdasarkan Nama (A-Z). Silakan cek Menu 4.")

	} else if pilihanSort == 2 {

		for pass := 1; pass < jumlahData; pass++ {
			temp := A[pass]
			i := pass
			for i > 0 && temp.TotalTunggakan > A[i-1].TotalTunggakan {
				A[i] = A[i-1]
				i--
			}
			A[i] = temp
		}
		fmt.Println("\nData berhasil diurutkan berdasarkan Tunggakan Tertinggi. Silakan cek Menu 4.")
	} else {
		fmt.Println("Pilihan tidak valid.")
	}
}

func tampilkanStatistik(A tabelMahasiswa, jumlahData int) {
	totalSaldo := 0
	jumlahLunas := 0

	for i := 0; i < jumlahData; i++ {
		totalSaldo += A[i].TotalDibayar
		if A[i].StatusLunas {
			jumlahLunas++
		}
	}

	fmt.Println("\n--- STATISTIK KAS KELAS ---")
	fmt.Printf("Total Saldo Kas Terkumpul : Rp%d\n", totalSaldo)
	fmt.Printf("Jumlah Mahasiswa Lunas    : %d orang\n", jumlahLunas)
}