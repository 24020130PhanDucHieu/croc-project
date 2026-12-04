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

## Hai máy ở xa nhau: Tailnet tích hợp (không cần cài Tailscale)

Tab **Relay** có mục **Tailnet**: app tự tham gia một mạng riêng Tailscale bằng thư viện `tsnet`,
nên người test chỉ cần mở `croc-desktop.exe`.

1. **Người quản lý tailnet** (máy chạy relay): vào trang admin của Tailscale → *Settings → Keys* →
   tạo **auth key**. Nên chọn *Ephemeral*, đặt hạn ngắn, gắn tag và đặt ACL để máy test chỉ chạm
   được máy relay. Gửi key riêng tư cho từng người test.
2. **Máy A (relay):** tab Relay → dán key → *Kết nối tailnet* → bật *Bật relay*. App hiện địa chỉ
   dạng `100.x.x.x:9009`; bấm *Sao chép địa chỉ relay*.
3. **Máy B:** tab Relay → dán key → *Kết nối tailnet*. Vào **Cài đặt**, đặt *Địa chỉ relay* là địa
   chỉ vừa sao chép (cùng mật khẩu relay), rồi gửi/nhận như bình thường.

Lưu ý: app không lưu auth key (chỉ lưu danh tính tailnet trong thư mục cấu hình để lần sau tự
vào lại); máy A phải mở app và bật relay khi máy B test; **thu hồi key** sau khi test xong. Chỉ các
đích trong tailnet (`100.64.0.0/10`, `*.ts.net`) mới đi qua kênh này, relay công cộng vẫn đi
thẳng. Tính năng chưa được kiểm chứng trên hai máy thật trong repo này.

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
