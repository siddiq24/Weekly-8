package main

import (
	"fmt"
	"log"
	"sync"

	task1 "github.com/siddiq24/Weekly-8-GO/Task1"
	task2 "github.com/siddiq24/Weekly-8-GO/Task2"
	task3 "github.com/siddiq24/Weekly-8-GO/Task3"
	task4 "github.com/siddiq24/Weekly-8-GO/Task4"
)

func main() {
	Title("TASK 1")
	func() {
		var sliceNil []int
		sliceKosong := make([]int, 0)
		sliceBenar := []int{2, 4, 3, 5}
		allSlice := map[int][]int{
			1: sliceNil,
			2: sliceKosong,
			3: sliceBenar,
		}
		for _, slice := range allSlice {
			result, err := task1.ProcessNumber(slice)
			if err != nil {
				fmt.Println(err)
				continue
			}
			fmt.Println(result)
		}

	}()

	Title("TASK 2")
	func() {
		var wg sync.WaitGroup
		var wait sync.WaitGroup

		urls := []string{
			"https://MaviaTickitz.com/database1",
			"https://MaviaTickitz.com/database2",
			"https://MaviaTickitz.com/database3",
			"https://MaviaTickitz.com/database4",
			"https://MaviaTickitz.com/database5",
		}

		resultChan := make(chan string, len(urls))

		wait.Add(1)
		go func() {
			defer wait.Done()
			for result := range resultChan {
				log.Println(result)
			}
			log.Println("Selesai fetching!")
		}()

		for _, url := range urls {
			wg.Add(1)
			go task2.WebFetcher(url, resultChan, &wg)
		}
		wg.Wait()

		close(resultChan)
		wait.Wait()
	}()

	Title("TASK 3")
	func() {
		userManager := task3.NewUserManager()
		fmt.Println("Sistem berhasil diinisialisasi")

		// ii. Menambahkan user
		fmt.Println("\nMenambahkan user...")
		userManager.AddUser(1, "Atan")
		userManager.AddUser(2, "Bobi")
		userManager.AddUser(3, "Cenayang")

		// Tampilkan semua user
		userManager.DisplayUsers()

		// iii. Coba tambahkan user dengan id yang sudah tersedia
		fmt.Println("Mencoba menambahkan user dengan ID yang sudah ada...")
		err := userManager.AddUser(6, "Dadang")
		if err != nil {
			CekError(err)
		}

		// iv. Ambil data user dengan id yang ada dan tidak ada
		fmt.Println("\nMengambil data user...")

		// Ambil user yang ada
		user, err := userManager.GetUser(1)
		if err != nil {
			fmt.Println(err)
		} else {
			fmt.Printf("User ditemukan: ID %d, Nama: %s\n", user.ID, user.Name)
		}

		// Ambil user yang tidak ada
		user, err = userManager.GetUser(5)
		if err != nil {
			fmt.Println(err)
		} else {
			fmt.Printf("User ditemukan: ID %d, Nama: %s\n", user.ID, user.Name)
		}
	}()

	Title("TASK 4")
	func ()  {
		shapes := []task4.GeometricShape{
			task4.Circle{Radius: 5},
			task4.Rectangle{Width: 4, Height: 6},
			task4.Triangle{Width: 2, Height: 8},
		}
	
		// Menghitung total area
		totalArea := task4.CalculateTotalArea(shapes)
		fmt.Printf("Total area dari semua bentuk: %.2f\n\n", totalArea)
	
		// Menampilkan area masing-masing bentuk
		for i, shape := range shapes {
			switch s := shape.(type) {
			case task4.Circle:
				fmt.Printf("Bentuk %d: Circle (Radius: %.1f)\n>> Luas: %.2f\n", i+1, s.Radius, s.Area())
			case task4.Rectangle:
				fmt.Printf("Bentuk %d: Rectangle (Width: %.1f, Height: %.1f)\n>> Luas: %.2f\n", i+1, s.Width, s.Height, s.Area())
			case task4.Triangle:
				fmt.Printf("Bentuk %d: Triangle (Width: %.1f, Height: %.1f)\n>> Luas: %.2f\n", i+1, s.Width, s.Height, s.Area())
			}
		}
	
	}()
}

func Title(title string) {
	fmt.Printf("\n%s |===========================\n", title)
}

func CekError(err error) {
	fmt.Println(err)
}
