
package main

import "fmt"

func main() {


    var gender string
    var berat, tinggi float64
    var usia int
    var bmi, tinggiMeter float64
    var pilihan string

    // PERULANGAN MAKSIMAL 5 KALI
    for i := 1; i <= 5; i++ {

        fmt.Printf("\nPerhitungan ke-%d dari 5\n", i)

        fmt.Println("===================================")
        fmt.Println("       PROGRAM BERAT BADAN")
        fmt.Println("===================================")

        // INPUT GENDER
        fmt.Print("Masukkan gender (pria/wanita): ")
        fmt.Scan(&gender)

        if gender != "pria" && gender != "wanita" {
            fmt.Println("Gender tidak valid")

        } else {

            // INPUT USIA
            fmt.Print("Masukkan usia: ")
            fmt.Scan(&usia)

            if usia <= 0 || usia > 100 {
                fmt.Println("Usia tidak valid")

            } else if usia < 18 {
                fmt.Println("Program ini menggunakan klasifikasi BMI dewasa.")
                fmt.Println("Untuk remaja, evaluasi BMI harus memperhatikan")
                fmt.Println("usia dan kurva pertumbuhan.")
                fmt.Println("Silakan konsultasikan dengan tenaga kesehatan.")

            } else {

                // INPUT BERAT BADAN
                fmt.Print("Masukkan berat badan (kg): ")
                fmt.Scan(&berat)

                if berat <= 0 || berat > 200 {
                    fmt.Println("Berat badan tidak valid")

                } else {

                    // INPUT TINGGI BADAN
                    fmt.Print("Masukkan tinggi badan (cm): ")
                    fmt.Scan(&tinggi)

                    if tinggi <= 0 || tinggi > 200 {
                        fmt.Println("Tinggi badan tidak valid")

                    } else {

                        // PERHITUNGAN BMI
                        tinggiMeter = tinggi / 100
                        bmi = berat / (tinggiMeter * tinggiMeter)

                        fmt.Println("===================================")
                        fmt.Println("          HASIL PERHITUNGAN")
                        fmt.Println("===================================")

                        fmt.Printf("Gender : %s\n", gender)
                        fmt.Printf("Usia   : %d tahun\n", usia)
                        fmt.Printf("Berat  : %.2f kg\n", berat)
                        fmt.Printf("Tinggi : %.2f cm\n", tinggi)

                        fmt.Println("===================================")
                        fmt.Println("          HASIL BMI")
                        fmt.Println("===================================")

                        fmt.Printf("BMI : %.2f\n", bmi)

                        // KATEGORI BMI
                        if bmi < 18.5 {
                            fmt.Println("Kategori: Berat badan kurang")
                            fmt.Println("Saran yang harus dilakukan:")
                            fmt.Println("1. Penuhi kebutuhan nutrisi secara seimbang")
                            fmt.Println("2. Lakukan latihan kekuatan sesuai kemampuan")
                            fmt.Println("3. Penuhi kebutuhan protein harian")
                            fmt.Println("4. Konsultasikan kebutuhan nutrisi dengan tenaga kesehatan")
                            fmt.Println("Saran olahraga:")
                            fmt.Println("- GYM dengan latihan progressive overload")
                            fmt.Println("- Melakukan Calisthenics")

                        } else if bmi < 25 {
                            fmt.Println("Kategori: Rentang normal")
                            fmt.Println("Pertahankan kebiasaan hidup sehat.")
                            fmt.Println("Saran mempertahankan:")
                            fmt.Println("1. GYM atau Calisthenics gerakan Compound")
                            fmt.Println("2. Lakukan kardio sesuai kemampuan")
                            fmt.Println("3. Tetap penuhi kebutuhan nutrisi")

                        } else if bmi < 30 {
                            fmt.Println("Kategori: Berat badan berlebih")
                            fmt.Println("Saran yang harus dilakukan:")
                            fmt.Println("1. Terapkan pola makan bergizi seimbang")
                            fmt.Println("2. Lakukan olahraga kardio sesuai kemampuan")
                            fmt.Println("3. Atur pola makan harian")
                            fmt.Println("4. Konsultasikan kebutuhan kesehatan jika diperlukan")
                            fmt.Println("Saran olahraga:")
                            fmt.Println("- Jogging atau jalan cepat")
                            fmt.Println("- Bersepeda")
                            fmt.Println("- Gym dengan latihan sesuai kemampuan")

                        } else {
                            fmt.Println("Kategori: Obesitas")
                            fmt.Println("Saran: Konsultasikan kondisi kesehatan")
                            fmt.Println("dengan tenaga kesehatan.")
                        }
                    }
                }
            }
        }

        // PILIHAN MENGULANG PROGRAM
        if i < 5 {

            for {
                fmt.Print("Apakah ingin menghitung kembali? (ya/tidak): ")
                fmt.Scan(&pilihan)

                if pilihan == "ya" {
                    break

                } else if pilihan == "tidak" {
                    fmt.Println("Terima kasih telah menggunakan program!")
                    return

                } else {
                    fmt.Println("Pilihan tidak valid. Masukkan ya atau tidak.")
                }
            }

        } else {
            fmt.Println("Batas maksimal 5 kali perhitungan telah tercapai.")
            fmt.Println("Terima kasih telah menggunakan program!")
        }
    }
}


