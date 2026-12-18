# Croc-Adapt và kịch bản đường truyền

Tab **Benchmark** có thêm mục **Kịch bản đường truyền**: chọn một đường truyền giả lập, một loại dữ liệu và các cách gửi muốn so sánh. Mỗi cách gửi cùng dữ liệu qua relay nội bộ phía sau đường truyền đó; kết quả hiện cạnh nhau (thời gian, MB/s, byte trên đường truyền, SHA-256).

## Đường truyền (`GetScenarios`)

| ID | Mô tả |
|---|---|
| `lan` | không giới hạn tốc độ, độ trễ ~0 |
| `100m`, `50m`, `10m`, `1m` | giới hạn băng thông cố định |
| `wan-vn` | 20 Mbps, RTT 40 ms (liên tỉnh) |
| `wan-slow` | 10 Mbps, RTT 100 ms (quốc tế/vệ tinh) |
| `dynamic` | 50 Mbps, tụt xuống 2 Mbps từ giây 1 đến giây 4, rồi hồi phục |

Độ trễ do `bench/proxy` thêm vào mỗi chiều (`Link.SetDelay`, RTT = 2 × trễ một chiều); tốc độ đổi giữa chừng dùng `Link.SetRate`. Chưa mô phỏng mất gói.

## Cách gửi

| ID | Engine |
|---|---|
| `legacy` | croc gốc (nén nguyên file) |
| `desktop` | bộ nén thích ứng sẵn có của ứng dụng (`croc.Technique`) |
| `adapt-v1`, `adapt-v2` | Croc-Adapt (`src/adapt`): ChunkGate, ước lượng mạng, mô hình chi phí, biến đổi cấu trúc |
| `adapt-v2-bundle` | như `adapt-v2`, kèm gộp thư mục nhiều file nhỏ thành một gói |

Dữ liệu `manyfiles` là thư mục khoảng 43 file/MB (4–44 KiB mỗi file); chỉ loại này mới thấy tác dụng của gộp thư mục. Trên `wan-vn`, 4 MB `manyfiles` mất ~31 s khi gửi từng file và ~2 s khi gộp (một lần đo trên máy phát triển, có nhiễu).

## Cách ghép vào mã croc nhúng

- `third_party/croc/src/adapt`, `bundle.go`, `receivefs/filetime_*.go` đến từ Croc-Adapt v2; `croc.go`, `chunk_queue.go`, `utils.go` được ghép ba chiều với bản nén thích ứng của ứng dụng.
- Hai engine **loại trừ nhau trong từng lần truyền**: khi chế độ Croc-Adapt bật thì `adaptiveFeaturesFor` không quảng bá bộ nén của ứng dụng, hai bên thương lượng đúng một engine.
- Cấu hình chọn bằng `croc.Options.Adapt` (nil → đọc biến môi trường `CROC_ADAPT*`, mặc định tắt). Gộp thư mục chọn bằng `croc.WithBundle(ctx)` hoặc `CROC_ADAPT=v2` + `CROC_ADAPT_BUNDLE=on`. Truyền thật trong ứng dụng không đổi hành vi nếu không đặt các biến này.
- Bản gốc `croc` khi nhận gói gộp vẫn hỏi ghi đè từng file nếu thư mục đã tồn tại; bên nhận dùng mã này thì bỏ qua file giống hệt và tôn trọng `--overwrite`.

## Ghi chú bảo trì

- `frontend/bindings/croc-desktop/{app,models}.ts` được viết tay (không có CLI `wails3` trong môi trường này) theo đúng mẫu sinh tự động; ID hàm là FNV-1a 32 bit của `main.App.<Method>`. Nên chạy lại `wails3 generate bindings` khi có máy có CLI.
- `patches/croc-desktop.patch` đã lỗi thời từ trước thay đổi này (lần cập nhật cuối ở v0.10.1) và chưa được tạo lại.
- `go build .` ghi đè `croc-desktop.exe~` (file đang được theo dõi bởi git); dùng `go build -o NUL .` hoặc `git restore` lại nếu chỉ cần kiểm tra biên dịch.
