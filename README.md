# croc-project — croc-desktop với nén thích ứng theo từng chunk

Ứng dụng gửi/nhận file dựa trên croc, thêm bộ điều khiển nén thích ứng theo từng chunk
(chọn codec theo tốc độ nén, tỉ lệ nén và tốc độ đường truyền), giao diện tiếng Việt,
theo dõi trực tiếp từng chunk và so sánh các kỹ thuật ngay trong tab Gửi.

## Chạy ngay (Windows 10/11)

1. Tải repo này (**Code → Download ZIP**) rồi giải nén.
2. Vào thư mục [`release/`](release/), bấm đúp **`mo-croc-desktop.bat`** (hoặc `croc-desktop.exe`).
3. Nếu Windows hiện cảnh báo "Windows protected your PC": bấm **More info → Run anyway**
   (file chưa được ký số).

Cần Microsoft Edge WebView2 (Windows 11 có sẵn). Hướng dẫn dùng chi tiết: [`release/HUONG-DAN.txt`](release/HUONG-DAN.txt).

Hai máy gặp nhau qua một relay: dùng relay công cộng mặc định (cần internet), hoặc bật relay
trong tab **Relay** trên một máy và nhập địa chỉ LAN của nó vào **Cài đặt** trên máy kia.

## Tự build từ mã nguồn

Cần Go và Node.js. Trong thư mục `croc-desktop`:

```
cd frontend
npm ci
npm run build
cd ..
go build -o croc-desktop.exe .
```

## Tài liệu

- `docs/oracle-regret-findings.md` — kết quả đo, so sánh các kỹ thuật, mô phỏng block theo entropy.
- `docs/superpowers/plans/` — các kế hoạch thực hiện.
- `croc-desktop/bench/` — công cụ benchmark (proxy giới hạn băng thông, bộ dữ liệu, mô phỏng).
- `croc-desktop/design.md` — hệ thiết kế giao diện.
