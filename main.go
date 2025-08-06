package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

func main() {
    // Buat context untuk operasi Redis
    ctx := context.Background()

    // Hubungkan ke Redis. Alamatnya sama dengan port yang diekspos Docker.
    rdb := redis.NewClient(&redis.Options{
        Addr:     "localhost:6379",
        Password: "", // tidak ada password
        DB:       0,  // DB default
    })

    // Uji koneksi ke Redis
    _, err := rdb.Ping(ctx).Result()
    if err != nil {
        log.Fatalf("Gagal terhubung ke Redis: %v", err)
    }
    fmt.Println("Berhasil terhubung ke Redis!")

    // 1. Menyimpan data (SET)
    // Simpan kunci "mykey" dengan nilai "Hello from Golang"
    // Kedaluwarsa dalam 10 detik
    err = rdb.Set(ctx, "mykey", "Hello from Golang", 10*time.Second).Err()
    if err != nil {
        log.Fatalf("Gagal menyimpan data ke Redis: %v", err)
    }
    fmt.Println("Data berhasil disimpan.")

    // 2. Mengambil data (GET)
    // Ambil nilai dari kunci "mykey"
    val, err := rdb.Get(ctx, "mykey").Result()
    if err == redis.Nil {
        fmt.Println("Kunci tidak ditemukan.")
    } else if err != nil {
        log.Fatalf("Gagal mengambil data dari Redis: %v", err)
    } else {
        fmt.Printf("Data berhasil diambil: %s\n", val)
    }

    // Ambil lagi setelah 11 detik (harus sudah kedaluwarsa)
    fmt.Println("Menunggu 11 detik...")
    time.Sleep(11 * time.Second)

    valExpired, err := rdb.Get(ctx, "mykey").Result()
    if err == redis.Nil {
        fmt.Println("Kunci sudah kedaluwarsa (berhasil).")
    } else if err != nil {
        log.Fatalf("Gagal mengambil data setelah kedaluwarsa: %v", err)
    } else {
        fmt.Printf("Data masih ada: %s (gagal)\n", valExpired)
    }
}