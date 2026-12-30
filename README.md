# Conduit

Backend REST API cho ứng dụng blog Conduit theo đặc tả [RealWorld](https://github.com/gothinkster/realworld), viết bằng Go, Echo v5, GORM và PostgreSQL.

## Chạy dự án

Cần có Go (phiên bản trong `go.mod`), Docker và CLI [golang-migrate](https://github.com/golang-migrate/migrate):

```bash
go install -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@v4.20.1
```

1. Dựng PostgreSQL:

   ```bash
   docker run -d --name conduit-db -e POSTGRES_USER=conduit \
     -e POSTGRES_PASSWORD=secret -e POSTGRES_DB=conduit \
     -p 5432:5432 postgres:16
   ```

2. Tạo file cấu hình: `cp .env.example .env`. Nếu cổng 5432 hoặc 8080 đã bị chiếm, đổi cổng trong lệnh trên và trong `.env`.

3. Tạo bảng (ứng dụng không tự tạo bảng khi khởi động):

   ```bash
   set -a; . ./.env; set +a
   migrate -path migrations -database "$DATABASE_URL" up
   ```

4. Chạy server và gọi thử:

   ```bash
   go run ./cmd/api
   curl -i localhost:8080/api/ping
   ```

## Biến môi trường

| Biến | Mặc định | Ý nghĩa |
| --- | --- | --- |
| `DATABASE_URL` | bắt buộc | DSN của PostgreSQL |
| `PORT` | `8080` | Cổng HTTP |
| `DB_MAX_OPEN_CONNS` | `25` | Số kết nối tối đa |
| `DB_MAX_IDLE_CONNS` | `10` | Số kết nối rảnh giữ lại |
| `DB_CONN_MAX_LIFETIME` | `30m` | Tuổi thọ tối đa của một kết nối |

Biến môi trường thật được ưu tiên hơn giá trị trong `.env`.

## Migration

```bash
migrate -path migrations -database "$DATABASE_URL" up        # chạy hết
migrate -path migrations -database "$DATABASE_URL" down 1    # lùi 1 bước
migrate -path migrations -database "$DATABASE_URL" version   # xem version
```

## Cấu trúc

```
cmd/api/main.go        nối config → DB → repository → handler → router, chạy server
internal/config/       đọc biến môi trường
internal/models/       struct ánh xạ bảng
internal/repository/   nơi duy nhất truy vấn DB
internal/handlers/     nhận request, gọi repository, trả JSON
internal/router/       middleware và route
migrations/            file SQL up/down của golang-migrate
```

## Route

| Method | Path | Trạng thái |
| --- | --- | --- |
| GET | `/api/ping` | 200 |
| POST | `/api/users` | stub 501 |
| POST | `/api/users/login` | stub 501 |
| GET | `/api/articles` | stub 501 |
| GET | `/api/articles/:slug` | stub 501 |
| GET | `/api/tags` | stub 501 |
| GET | `/api/panic` | tạm, để thử Recover |
| GET | `/api/slow` | tạm, trả 200 sau 5 giây, để thử graceful shutdown |
