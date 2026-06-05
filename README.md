# PoC: MinIO + RabbitMQ Event-Driven Processing

ระบบ event-driven ที่ MinIO ส่ง bucket notification ผ่าน RabbitMQ ไปยัง Go worker

## Architecture

```
MinIO ──AMQP──▶ RabbitMQ ──▶ Go Worker
                                ├── image (.jpg/.png/...) ──▶ thumbnail 200x200 → bucket: thumbs/
                                ├── PDF (.pdf)            ──▶ แปลงทุกหน้าเป็น PNG → bucket: pdf-pages/
                                ├── result-* (ชื่อขึ้นต้น) ──▶ POST JSON → mock-backend :8080
                                └── deleted object        ──▶ log cleanup
```

## Services

| Service | Port | URL |
|---------|------|-----|
| MinIO API | 9000 | — |
| MinIO Console | 9001 | http://localhost:9001 |
| RabbitMQ AMQP | 5672 | — |
| RabbitMQ UI | 15672 | http://localhost:15672 |
| Mock Backend | 8080 | http://localhost:8080/notify |

## เริ่มต้นใช้งาน

### 1. รัน services

```bash
docker compose up --build
```

รอจนเห็น log ประมาณนี้:

```
mc-init-1   | Bucket notifications configured.
worker-1    | Worker ready, waiting for events...
```

### 2. ติดตั้ง mc (MinIO client) บนเครื่อง

```bash
# macOS
brew install minio/stable/mc

# หรือ download binary
curl -O https://dl.min.io/client/mc/release/darwin-arm64/mc
chmod +x mc && sudo mv mc /usr/local/bin/
```

### 3. ตั้ง alias

```bash
mc alias set local http://localhost:9000 minioadmin minioadmin
```

---

## ทดสอบแต่ละ use case

### Upload image → สร้าง thumbnail

```bash
mc cp /path/to/photo.jpg local/uploads/photo.jpg
```

ตรวจผล:

```bash
mc ls local/thumbs/
# จะเห็น photo_thumb.png
```

### Upload PDF → แปลงเป็น PNG ทีละหน้า

```bash
mc cp /path/to/document.pdf local/uploads/document.pdf
```

ตรวจผล:

```bash
mc ls local/pdf-pages/document/
# จะเห็น page-1.png, page-2.png, ...
```

### Upload result file → notify backend

ไฟล์ที่ชื่อขึ้นต้นด้วย `result-` จะถูก POST ไปที่ mock-backend

```bash
echo '{"score": 99, "status": "pass"}' > /tmp/result-run01.json
mc cp /tmp/result-run01.json local/uploads/result-run01.json
```

ดู log ของ mock-backend:

```bash
docker compose logs mock-backend
# mock-backend-1 | [mock-backend] received: map[bucket:uploads event:s3:ObjectCreated:Put key:result-run01.json]
```

### Delete object → cleanup log

```bash
mc rm local/uploads/photo.jpg
```

ดู log ของ worker:

```bash
docker compose logs worker
# worker-1 | [cleanup] object deleted: uploads/photo.jpg — metadata cleanup would run here
```

---

## ดู logs

```bash
# ทุก service
docker compose logs -f

# เฉพาะ worker
docker compose logs -f worker

# เฉพาะ mock-backend
docker compose logs -f mock-backend
```

## หยุด / ลบ

```bash
# หยุด
docker compose down

# ลบ data ด้วย (MinIO + RabbitMQ)
docker compose down && rm -rf data/
```

---

## Environment Variables (.env)

| Variable | Default | ความหมาย |
|----------|---------|----------|
| `MINIO_ROOT_USER` | `minioadmin` | MinIO username |
| `MINIO_ROOT_PASSWORD` | `minioadmin` | MinIO password |
| `SOURCE_BUCKET` | `uploads` | bucket ต้นทาง |
| `THUMB_BUCKET` | `thumbs` | bucket เก็บ thumbnail |
| `PDF_BUCKET` | `pdf-pages` | bucket เก็บ PDF pages |
| `NOTIFY_URL` | `http://mock-backend:8080/notify` | endpoint รับ result notification |
| `RESULT_PREFIX` | `result-` | prefix ของไฟล์ที่จะ notify |
| `THUMBNAIL_SIZE` | `200` | ขนาด thumbnail (px) |
