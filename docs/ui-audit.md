# Kiểm tra giao diện croc-desktop (5/12/2026)

Chụp ở cửa sổ rộng 1100 px, giao diện sáng, chế độ `?preview=1` (dữ liệu mẫu). Ảnh trong `docs/images/audit/`.

## Vấn đề chung

| # | Vấn đề | Thấy ở |
|---|---|---|
| 1 | `styles.css` và `mission.css` cùng định nghĩa `.btn-primary`, `.segmented`, `.chips`, `.segment-active` | mọi màn hình |
| 2 | Nút chính kéo giãn hết chiều ngang; khi `disabled` trông như ô nhập | Gửi, Nhận, Relay, Cài đặt |
| 3 | Ba kiểu chip/badge khác nhau; nhãn mono viết hoa dùng khắp nơi | Gửi, Giám sát, Benchmark |
| 4 | Định dạng ngày khác nhau: "Dec 5, 2026, 2:27 AM" (Lịch sử) và "12/05, 02:24 AM" (Giám sát) | Lịch sử, Giám sát |
| 5 | Chữ tiếng Anh lẫn trong giao diện tiếng Việt: "Browse...", "Info+", "Warn+" | Cài đặt, Nhật ký |
| 6 | Ba nơi cùng chạy "so sánh/chạy thử": Gửi › So sánh, Benchmark › Chạy thử ngay, Giám sát | Gửi, Benchmark, Giám sát |
| 7 | Cùng một dữ liệu lịch sử xuất hiện ở hai nơi: tab Lịch sử và bảng "Các lần chạy đã lưu" trong Giám sát | Lịch sử, Giám sát |

## Từng màn hình

- **Tổng quan:** gọn nhất. Tiêu đề "Đường truyền" lặp với nhãn nhỏ "ĐƯỜNG TRUYỀN" ngay bên dưới.
- **Gửi:** nút "Gửi file" nằm cuối trang sau ~1100 px; hai nút nổi bật ("Chạy so sánh", "Gửi file"); danh sách 5 kỹ thuật chiếm ~330 px; khối So sánh (nâng cao) nằm trong luồng chính.
- **Nhận:** "Lưu mã" đứng lẻ dưới ô nhập; câu hướng dẫn QR chèn nút giữa câu; ba cỡ nút trong một hàng.
- **Giám sát:** trang dài ~3000 px với 8 mục đánh số; bảng "Các lần chạy" bị cắt cột bên phải (phải kéo ngang); mục 3 "Xuất file" (các lần chạy đã lưu) và mục 8 "Xuất dữ liệu" (lần truyền hiện tại) dễ bị nhầm là một; nút đỏ "Xóa tất cả" nằm cùng hàng với nút xuất; mục 4–8 khi chưa có dữ liệu là năm thẻ gần như trống ("Chưa có dữ liệu").
- **Cách hoạt động:** 8 thẻ dài ~3700 px cùng một khuôn; cặp nhãn/giá trị ở "Tham số" bị xuống dòng khó đọc ("Các codec", "Trao đổi khóa"); "Xem trong Giám sát →" lặp 7 lần; huy hiệu "CHƯA DÙNG LÚC NÀY" lặp ở cả 8 thẻ; mục lục 8 chip khác kiểu chip ở nơi khác.
- **Lịch sử:** sạch. Chỉ lệch định dạng ngày (mục 4) và nút "Xóa lịch sử" cần kiểm tra xem có xác nhận không.
- **Benchmark:** khá gọn nhưng nút "Chạy thử" căn giữa (khác kiểu kéo giãn ở màn khác); biểu đồ "Kỹ thuật từ các bài báo" có thanh cuộn ngang và nhãn bị cắt ở mép phải; hai huy hiệu "ĐÃ ĐO" lặp.
- **Nhật ký:** khi trống chỉ có một dòng chữ nhỏ ở giữa, không có khung hay gợi ý; bộ lọc "Info+/Warn+" là thuật ngữ tiếng Anh. Chưa kiểm tra lúc có nhật ký thật (nút sao chép/xoá nếu có).
- **Cài đặt:** 15 trường xếp phẳng không nhóm, có chỗ trống lệch cột; nút lưu không cố định.
- **Relay:** hai tính năng khác nhau (chạy relay riêng, Tailnet) xếp chồng cùng trọng lượng.

## Chưa kiểm tra được

Các trạng thái đang truyền/lỗi (dữ liệu preview không có). Giao diện tối và cửa sổ 900 px đã kiểm tra sau đó, xem phần Tiến độ.

## Tiến độ sửa (5/12/2026)

Đã sửa: gộp 28 rule CSS trùng; thanh hành động cố định cho Gửi, Nhận, Cài đặt; Gửi (khối kỹ thuật và So sánh thu gọn); Nhận (hàng mã, câu QR); Cài đặt (4 nhóm + Nâng cao thu gọn); Relay (hai thẻ có tiêu đề, nút ở góc thẻ); một định dạng ngày cho Lịch sử và Giám sát; nút "Xóa tất cả" tách khỏi các nút xuất; nhãn bộ lọc Nhật ký bằng tiếng Việt.

Đợt sau:

- **Giám sát:** ẩn các mục 4–8 khi chưa có dữ liệu; bảng "Các lần chạy" vừa khung (ẩn cột nguồn/thời lượng/byte truyền dưới 860 px), không còn thanh cuộn ngang.
- **Cách hoạt động:** huy hiệu "đang dùng" và liên kết "Xem trong Giám sát" chỉ hiện khi mục đó đang chạy; chữ trong sơ đồ frame đi qua i18n (trước đó viết cứng tiếng Việt, tràn khỏi ô); giá trị dài không còn ép nhãn.
- **Benchmark:** nút "Chạy thử" căn trái; biểu đồ bài báo xếp một cột nên hết thanh cuộn ngang; bỏ hai huy hiệu "ĐÃ ĐO" (đã có dòng "Nguồn").
- **Nhật ký:** trạng thái trống có khung và gợi ý; nút xóa đã dịch ("Xóa nhật ký", trước đó là "Clear logs" viết cứng) và có kiểu nguy hiểm.
- **Tổng quan:** bỏ nhãn "Đường truyền" lặp; bốn chỉ số xếp 2+2.
- **Font:** các file font đi kèm (Space Grotesk, Inter, JetBrains Mono) chỉ có chữ Latin, không có chữ Việt nào (0/98 ký tự có dấu), nên mọi chữ có dấu thanh bị trình duyệt lấy từ font hệ thống; đã thêm bản subset tiếng Việt (OFL, từ `@fontsource-variable`). Đây là nguyên nhân thật của "dấu lạ" từng ghi ở mục Đính chính.
- **Cửa sổ 900 px:** các nút ở Giám sát tràn 14 px; `.btn-row` nay tự xuống dòng.
- **Tương phản (WCAG AA 4.5:1 cho chữ thường):** đo toàn bộ chữ trong 10 màn hình, giao diện sáng và tối, ở 900 px. Ba chỗ chưa đạt ở giao diện sáng (số mục 4,23; công thức 3,92; mũi tên 4,36) đã sửa; sau đó không còn chỗ nào dưới ngưỡng (thấp nhất 4,56 sáng, 5,64 tối). Chưa đo tương phản thành phần không phải chữ (viền, biểu tượng).

Chưa làm: gom chip ba kiểu và `btn-secondary` về một hệ; trạng thái đang truyền/lỗi (dữ liệu preview không có); Giám sát với dữ liệu truyền thật.

Đính chính: dấu lạ sau chữ "Biểu đồ" trong ảnh trước đó KHÔNG phải do font hiển thị dấu "bình thường": font đi kèm không chứa chữ Việt nên trình duyệt trộn hai font. Đã sửa ở mục Font phía trên.
