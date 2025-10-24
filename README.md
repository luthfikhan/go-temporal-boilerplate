# Temporal Go Project

Proyek ini adalah boilerplate untuk aplikasi Go menggunakan Temporal Scheduler untuk menjadwalkan workflow.

## Prasyarat
- Go 1.21+
- Temporal Server berjalan di `localhost:7233` (atau sesuaikan dengan host Anda)
- Install dependensi: `go mod tidy`

## Cara Menjalankan
1. Pastikan Temporal Server berjalan.
2. Jalankan aplikasi: `go run cmd/main.go`
3. Worker akan mendengarkan task queue `backup-queue`, dan scheduler akan menjalankan workflow setiap 24 jam.

## Struktur
- `cmd/main.go`: Entry point aplikasi.
- `internal/workflow/`: Definisi workflow.
- `internal/activity/`: Definisi activity.
- `internal/client/`: Koneksi ke Temporal server dan worker.
- `internal/scheduler/`: Penjadwalan workflow.

## Dependensi
- `go.temporal.io/sdk`: SDK Temporal untuk Go.