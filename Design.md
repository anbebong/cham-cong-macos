# Chấm Công macOS — Design Document

## Tổng quan

Ứng dụng desktop chấm công đơn giản, viết bằng **Go + Fyne**, build ra macOS `.app` từ Windows thông qua **Docker + fyne-cross**.

---

## Công nghệ

| Thành phần | Lựa chọn | Lý do |
|---|---|---|
| Ngôn ngữ | Go 1.24+ | Cross-compile tốt, ecosystem tốt |
| UI Framework | Fyne v2 | Hỗ trợ fyne-cross, widget native-like |
| Build tool | fyne-cross | Cross-compile sang macOS qua Docker |
| Lưu dữ liệu | JSON file (local) | Đơn giản, không cần DB cho giai đoạn 1 |

---

## Giai đoạn 1 — MVP (hiện tại)

### Tính năng
- **1 button Check-in / Check-out** — toggle trạng thái
- Hiển thị thời gian check-in gần nhất
- Hiển thị tổng thời gian làm việc hôm nay
- Lưu log vào file `records.json`

### UI layout

```
┌─────────────────────────────┐
│        Chấm Công            │
│                             │
│   Trạng thái: Chưa vào      │
│                             │
│      [ CHECK IN ]           │
│                             │
│   Hôm nay: 0h 0m            │
└─────────────────────────────┘
```

Khi đã check-in:
```
┌─────────────────────────────┐
│        Chấm Công            │
│                             │
│   Trạng thái: Đang làm việc │
│   Vào lúc: 08:30            │
│                             │
│      [ CHECK OUT ]          │
│                             │
│   Hôm nay: 2h 15m           │
└─────────────────────────────┘
```

### Cấu trúc dữ liệu `records.json`

```json
[
  {
    "date": "2026-05-08",
    "check_in": "2026-05-08T08:30:00+07:00",
    "check_out": "2026-05-08T17:30:00+07:00",
    "duration_minutes": 540
  }
]
```

---

## Cấu trúc thư mục

```
cham-cong-macos/
├── main.go           # Entry point, khởi tạo Fyne app
├── app.go            # Logic UI (button, label, layout)
├── store.go          # Đọc/ghi records.json
├── models.go         # Struct Record
├── go.mod
├── go.sum
└── DESIGN.md
```

---

## Build & Cross-compile

### Dev (Windows)
```bash
go run .
```

### Build macOS (từ Windows, cần Docker)
```bash
# Cài fyne-cross
go install github.com/fyne-io/fyne-cross@latest

# Build cho macOS ARM (M1/M2/M3)
fyne-cross darwin -arch arm64

# Build cho macOS Intel
fyne-cross darwin -arch amd64

# Output tại: fyne-cross/dist/darwin-arm64/ChamCong.app
```

---

## Giai đoạn 2 — Mở rộng (sau này)

- Xem lịch sử theo tuần/tháng
- Tính overtime (> 8h/ngày)
- Export CSV
- System tray icon
- Notification nhắc check-out

---

## Yêu cầu môi trường

- Go 1.24+
- Docker Desktop (để cross-compile macOS)
- fyne-cross

```bash
# Kiểm tra
go version        # >= 1.24
docker version    # Docker Desktop running
fyne-cross help
```
