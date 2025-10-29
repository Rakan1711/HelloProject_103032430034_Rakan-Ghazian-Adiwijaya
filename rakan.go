package main

import "fmt"

const MAXDATA int = 100

type Item struct {
	Nama  string
	Harga int
}

type Keranjang [MAXDATA]Item

var cart Keranjang
var totalItem int

func main() {
	var pilihan int
	for pilihan != 4 {
		menuPilihan()
		fmt.Scan(&pilihan)
		if pilihan == 1 {
			tampilkanBarang()
		} else if pilihan == 2 {
			beliBarang()
		} else if pilihan == 3 {
			menuKeranjang()
		} else if pilihan == 4 {
			fmt.Println("Thanks for coming :)")
		} else {
			fmt.Println("Pilihan tidak valid")
		}
	}
}

func menuPilihan() {
	fmt.Println("================================")
	fmt.Println("   Rakan Audrey Clothing Shop   ")
	fmt.Println("   1. Lihat Barang")
	fmt.Println("   2. Beli Barang")
	fmt.Println("   3. Lihat Keranjang")
	fmt.Println("   4. Keluar")
	fmt.Println("================================")
	fmt.Print("Pilih menu (1/2/3/4): ")
}

func tampilkanBarang() {
	fmt.Println("\nDaftar Barang yang Dijual:")
	daftar := DaftarBarang()
	for i := 0; i < jumlahBarang(); i++ {
		fmt.Printf("%d. %s - Rp%d\n", i+1, daftar[i].Nama, daftar[i].Harga)
	}
}

func DaftarBarang() [9]Item {
	return [9]Item{
		{"Black_Shirt", 100000},
		{"White_Shirt", 100000},
		{"Beige_Shirt", 100000},
		{"Denim_Jacket", 400000},
		{"Blazers", 500000},
		{"Corduroy_Jacket", 300000},
		{"Black_Pants", 200000},
		{"White_Pants", 200000},
		{"Biege_Pants", 200000},
	}
}

func jumlahBarang() int {
	return 9
}

func beliBarang() {
	var nama string
	var jumlah int

	fmt.Print("Nama barang yang ingin dibeli: ")
	fmt.Scan(&nama)
	fmt.Print("Jumlah: ")
	fmt.Scan(&jumlah)

	harga := cariHargaBarang(nama)
	if harga == -1 {
		fmt.Println("Barang tidak ditemukan.")
		return
	}

	cart[totalItem] = Item{Nama: nama, Harga: harga * jumlah}
	totalItem++
	fmt.Println("Barang berhasil ditambahkan ke keranjang.")
}

func cariHargaBarang(nama string) int {
	daftar := DaftarBarang()
	for i := 0; i < jumlahBarang(); i++ {
		if daftar[i].Nama == nama {
			return daftar[i].Harga
		}
	}
	return -1
}

func menuKeranjang() {
	if totalItem == 0 {
		fmt.Println("\nKeranjang kosong.")
		return
	}

	fmt.Println("\nIsi Keranjang:")
	tampilkanKeranjang()

	fmt.Println("\nPilih Operasi:")
	fmt.Println("1. Cari berdasarkan harga (Sequential Search)")
	fmt.Println("2. Cari berdasarkan nama (Binary Search)")
	fmt.Println("3. Urutkan berdasarkan nama (Ascending)")
	fmt.Println("4. Urutkan berdasarkan harga (Descending)")
	fmt.Print("Pilihan: ")
	var pilih int
	fmt.Scan(&pilih)

	if pilih == 1 {
		fmt.Print("Masukkan harga: ")
		var h int
		fmt.Scan(&h)
		idx := sequentialSearchHarga(h)
		if idx != -1 {
			fmt.Printf("Ditemukan: %s - Rp%d\n", cart[idx].Nama, cart[idx].Harga)
		} else {
			fmt.Println("Data tidak ditemukan.")
		}
	} else if pilih == 2 {
		selectionSortNama()
		fmt.Print("Masukkan nama barang: ")
		var s string
		fmt.Scan(&s)
		idx := binarySearchNama(s)
		if idx != -1 {
			fmt.Printf("Ditemukan: %s - Rp%d\n", cart[idx].Nama, cart[idx].Harga)
		} else {
			fmt.Println("Data tidak ditemukan.")
		}
	} else if pilih == 3 {
		selectionSortNama()
		tampilkanKeranjang()
	} else if pilih == 4 {
		insertionSortHarga()
		tampilkanKeranjang()
	} else {
		fmt.Println("Pilihan tidak valid")
	}
}

func tampilkanKeranjang() {
	for i := 0; i < totalItem; i++ {
		fmt.Printf("%d. %s - Rp%d\n", i+1, cart[i].Nama, cart[i].Harga)
	}
}

func sequentialSearchHarga(harga int) int {
	for i := 0; i < totalItem; i++ {
		if cart[i].Harga == harga {
			return i
		}
	}
	return -1
}

func binarySearchNama(nama string) int {
	left := 0
	right := totalItem - 1
	for left <= right {
		mid := (left + right) / 2
		if cart[mid].Nama == nama {
			return mid
		} else if nama < cart[mid].Nama {
			right = mid - 1
		} else {
			left = mid + 1
		}
	}
	return -1
}

func selectionSortNama() {
	for i := 0; i < totalItem-1; i++ {
		minIdx := i
		for j := i + 1; j < totalItem; j++ {
			if cart[j].Nama < cart[minIdx].Nama {
				minIdx = j
			}
		}
		cart[i], cart[minIdx] = cart[minIdx], cart[i]
	}
}

func insertionSortHarga() {
	for i := 1; i < totalItem; i++ {
		key := cart[i]
		j := i - 1
		for j >= 0 && cart[j].Harga < key.Harga {
			cart[j+1] = cart[j]
			j--
		}
		cart[j+1] = key
	}
}
