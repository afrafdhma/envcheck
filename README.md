# envcheck

Validator file `.env` terhadap `.env.example` berbasis Go standar. Hanya melaporkan **nama variabel** dan tidak pernah menampilkan nilai rahasia.

## Fitur
- Mendeteksi variabel yang **hilang**, **kosong**, atau **ekstra**.
- **Aman untuk CI/CD**: nilai variabel rahasia tidak pernah dicetak.

## Cara Instal
Pastikan Go 1.21+ sudah terpasang.

```bash
cd 17-envcheck
go build -o envcheck .
```

## Contoh Pakai
```bash
./envcheck -example .env.example -env .env
```

Menjalankan unit test:
```bash
go test -v ./...
```
