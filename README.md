# croc-project — croc-desktop với nén thích ứng theo từng chunk

Ứng dụng gửi/nhận file dựa trên croc, thêm bộ điều khiển nén thích ứng theo từng chunk
(chọn codec theo tốc độ nén, tỉ lệ nén và tốc độ đường truyền), chế độ giải nén rồi nén lại
thông minh cho file zip/Office (mặc định tắt; chế độ Tự động chỉ bật khi tiết kiệm ≥ 15% và
giảm thời gian truyền; hai máy cần cùng phiên bản mới và file khôi phục mở bình thường nhưng
không giống hệt từng byte file gốc), giao diện tiếng Việt,
theo dõi trực tiếp từng chunk và so sánh các kỹ thuật ngay trong tab Gửi.

## Chạy ngay (Windows 10/11)

1. Tải repo này (**Code → Download ZIP**) rồi giải nén.
2. Vào thư mục [`release/`](release/), bấm đúp **`mo-croc-desktop.bat`** (hoặc `croc-desktop.exe`).
3. Nếu Windows hiện cảnh báo "Windows protected your PC": bấm **More info → Run anyway**
   (file chưa được ký số).

Cần Microsoft Edge WebView2 (Windows 11 có sẵn). Hướng dẫn dùng chi tiết: [`release/HUONG-DAN.txt`](release/HUONG-DAN.txt).

Hai máy gặp nhau qua một relay: dùng relay công cộng mặc định (cần internet), hoặc bật relay
trong tab **Relay** trên một máy và nhập địa chỉ LAN của nó vào **Cài đặt** trên máy kia.

## Hai máy ở xa nhau: relay trên server

Chạy relay trên một server có IP công cộng (VM Azure/VPS...), cả hai máy trỏ vào đó.

1. **Server:** build `croc-desktop/cmd/crocrelay` cho Linux (`GOOS=linux GOARCH=amd64 go build -o crocrelay ./cmd/crocrelay`),
   chạy `crocrelay -ports 8080,8081,8082,8083,8084 -pass <mật-khẩu>` (nên đặt thành dịch vụ systemd).
2. **Mở cổng:** cho phép TCP 8080-8084 ở cả firewall của nhà cung cấp (Azure NSG...) và trên máy (`ufw allow 8080:8084/tcp`).
3. **Hai máy:** vào **Cài đặt**, đặt *Địa chỉ relay* là `<ip-server>:8080` và *Mật khẩu relay* như đã đặt, rồi gửi/nhận như bình thường.

Lưu ý: đừng đưa IP/mật khẩu relay vào repo; file khóa (`*.pem`, `*.key`) đã nằm trong `.gitignore`.
Tab **Relay** trong app vẫn dùng để chạy relay trong mạng LAN.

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
