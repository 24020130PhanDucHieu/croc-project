# Báo cáo benchmark: nén thích ứng theo từng chunk cho croc

## 1. Mục tiêu và đối tượng so sánh

Croc v11.5.4 nén mọi chunk 32 KiB bằng `flate.HuffmanOnly` (chỉ mã hóa entropy, không tìm chuỗi lặp). Nó quyết định nén hay không **một lần cho cả file**, dựa trên 256 KiB đầu, và không xét tốc độ mạng. Bản cải tiến thêm:

1. **Bốn codec cho từng chunk:** không nén, Huffman (cũ), s2 (cỡ LZ4, rất nhanh) và zstd mức nhanh nhất.
2. **Bộ điều khiển** chọn codec cho từng chunk để cực tiểu hóa thời gian ước tính trên mỗi byte: `1/tốc_độ_nén + tỉ_lệ/tốc_độ_mạng` (không nén thì là `1/tốc_độ_mạng`). Tốc độ nén, tỉ lệ nén và tốc độ mạng được đo liên tục (trung bình trượt). Cứ sau 64 chunk không nén, nó thử nén một chunk để cập nhật ước lượng.
3. **Khung chunk có 1 byte codec**, chỉ bật khi cả hai phía cùng khai báo tính năng `adaptive-chunk-compression-v1`. Với croc gốc, hai bên tự lùi về cách cũ nên vẫn truyền được (đã kiểm tra bằng test tương thích với croc chuẩn v11.5.4).

Ba cấu hình được so sánh: **croc gốc**, **croc gốc với `--no-compress`**, **adaptive**.

## 2. Phương pháp đo

- **Mạng giả lập ở mức đường truyền.** Một proxy TCP (Go) đặt giữa croc và relay, giới hạn số **byte thực sự đi qua dây** theo từng hướng, dùng chung cho mọi cổng. Cách này khác `--throttleUpload` của croc, vì cờ đó đếm byte *trước khi nén* nên nén không thể rút ngắn thời gian.
- **Mức mạng:** 1, 10, 50, 500 Mbps.
- **Năm loại dữ liệu:** văn bản, log, ngẫu nhiên (không nén được), zip lưu không nén (không nén được), nửa văn bản rồi nửa ngẫu nhiên. Mỗi loại có kích thước theo tốc độ mạng (khoảng 15 giây ở tốc độ mạng đó, từ 2 MiB đến 100 MiB).
- **Mỗi lượt đo:** chạy relay, proxy, bên gửi và bên nhận; đo từ lúc bên nhận bắt đầu đến khi xong; so SHA-256 của file nhận với file gốc. Lượt nào lệch mã băm hoặc lỗi bị loại.
- **Số lần:** 3 lần mỗi ô (5 lần cho hai ô 500 Mbps không nén được, xem mục 5). Giá trị trong bảng là trung bình.
- **Chỉ số:** thông lượng hữu ích = kích thước file / thời gian (MB/s). Số càng lớn càng tốt.

## 3. Kết quả

| Loại file | Mạng (Mbps) | croc gốc | --no-compress | adaptive | adaptive / gốc | Byte trên dây (adaptive / gốc) | Số lần đo (gốc / adaptive) |
|---|---:|---:|---:|---:|---:|---:|---:|
| Văn bản | 1 | 0.21 | 0.12 | 0.28 | 1.36× | 0.75 | 3 / 3 |
| Văn bản | 10 | 2.04 | 1.18 | 3.26 | 1.60× | 0.61 | 3 / 3 |
| Văn bản | 50 | 10.02 | 5.12 | 16.66 | 1.66× | 0.58 | 3 / 3 |
| Văn bản | 500 | 42.76 | 33.87 | 119.20 | 2.79× | 0.59 | 3 / 3 |
| Log | 1 | 0.19 | 0.12 | 0.45 | 2.31× | 0.43 | 3 / 3 |
| Log | 10 | 1.86 | 1.18 | 4.05 | 2.17× | 0.39 | 3 / 3 |
| Log | 50 | 8.30 | 5.99 | 31.18 | 3.76× | 0.26 | 3 / 3 |
| Log | 500 | 65.69 | 42.00 | 136.78 | 2.08× | 0.28 | 3 / 3 |
| Ngẫu nhiên | 1 | 0.12 | 0.12 | 0.12 | 1.00× | 1.00 | 3 / 3 |
| Ngẫu nhiên | 10 | 1.19 | 1.15 | 1.16 | 0.98× | 1.00 | 3 / 3 |
| Ngẫu nhiên | 50 | 5.73 | 6.02 | 5.86 | 1.02× | 1.00 | 3 / 3 |
| Ngẫu nhiên | 500 | 46.79 | 47.48 | 48.01 | 1.03× | 1.00 | 5 / 5 |
| Zip (không nén được) | 1 | 0.12 | 0.12 | 0.12 | 1.05× | 1.00 | 3 / 3 |
| Zip (không nén được) | 10 | 1.20 | 1.21 | 1.20 | 1.00× | 1.00 | 4 / 3 |
| Zip (không nén được) | 50 | 5.63 | 6.01 | 5.88 | 1.04× | 1.00 | 3 / 3 |
| Zip (không nén được) | 500 | 47.04 | 44.64 | 46.45 | 0.99× | 1.00 | 5 / 5 |
| Nửa văn bản, nửa ngẫu nhiên | 1 | 0.15 | 0.12 | 0.14 | 0.92× | 1.07 | 3 / 3 |
| Nửa văn bản, nửa ngẫu nhiên | 10 | 1.46 | 1.21 | 1.54 | 1.05× | 0.90 | 3 / 3 |
| Nửa văn bản, nửa ngẫu nhiên | 50 | 7.13 | 5.95 | 8.65 | 1.21× | 0.85 | 3 / 3 |
| Nửa văn bản, nửa ngẫu nhiên | 500 | 55.49 | 42.11 | 54.81 | 0.99× | 0.91 | 3 / 3 |

Thông lượng tính bằng MB/s. "Byte trên dây" là tổng hai chặng (gửi → relay và relay → nhận), nên chỉ dùng để so sánh tỉ lệ giữa hai cấu hình, không đọc như kích thước một chặng.

Tỉ lệ nén và tốc độ của từng codec trên chunk thật (công cụ `bench/codecs`, máy đo):

| Loại | Codec | Tỉ lệ (nhỏ hơn là tốt) | Nén (MB/s) | Giải nén (MB/s) |
|---|---|---:|---:|---:|
| Văn bản | Huffman | 0.596 | 504 | 191 |
| Văn bản | s2 | 0.475 | 431 | 1289 |
| Văn bản | zstd | 0.338 | 183 | 942 |
| Log | Huffman | 0.643 | 451 | 153 |
| Log | s2 | 0.275 | 1073 | 2540 |
| Log | zstd | 0.161 | 318 | 1163 |
| Ngẫu nhiên / zip | mọi codec | 1.000 | 1680–3620 | 6500–16700 |

## 4. Nhận xét

1. **File dễ nén (văn bản, log): adaptive nhanh hơn rõ ràng ở mọi mức mạng,** từ 1,36× đến 3,76× so với croc gốc, và byte trên dây giảm còn 26–75%. Phần lớn lợi ích đến từ việc thay Huffman bằng s2/zstd, vì Huffman chỉ đạt tỉ lệ 0,60–0,64 còn zstd đạt 0,16–0,34.
2. **File không nén được (ngẫu nhiên, zip): adaptive không chậm hơn.** Ở cả bốn mức mạng, adaptive nằm trong khoảng 0,98–1,05 lần croc gốc và `--no-compress`, trong phạm vi nhiễu đo. Bộ điều khiển nhận ra dữ liệu không nén được và gửi thẳng.
3. **Mạng rất nhanh (500 Mbps):** với file không nén được mọi cấu hình đều quanh 45–48 MB/s. Đó là trần đường truyền giả lập (500 Mbps = 62,5 MB/s) cộng khoảng 0,5 giây chi phí cố định mỗi lần truyền (kết nối, bắt tay, băm file), **không phải do CPU**: đo riêng cho thấy mỗi bên chỉ dùng khoảng 0,3–0,4 lõi (xem `docs/oracle-regret-findings.md`). *Bản trước của báo cáo ghi nhầm là "bị giới hạn bởi CPU", đã sửa.* Với file dễ nén, adaptive vượt cả giới hạn đường truyền (119 và 137 MB/s hữu ích) nhờ byte trên dây ít hơn.
4. **File hỗn hợp (nửa nén được, nửa không): lợi ích khiêm tốn và chưa chắc chắn.** Con số là 1,05–1,21× ở 10 và 50 Mbps, bằng croc gốc ở 500 Mbps. Với 3 lần đo mỗi ô, mức chênh này chưa đủ để coi là có ý nghĩa thống kê. Đây đúng là trường hợp mà quyết định theo từng chunk lẽ ra có ích nhất, nhưng bằng chứng hiện có chưa chứng minh được điều đó.

## 5. Hạn chế và những điểm chưa đạt

- **Chậm hơn một chút ở ô hỗn hợp 1 Mbps (0,92×, thêm 7% byte trên dây).** Nguyên nhân khả dĩ nhất (chưa kiểm chứng riêng): bộ điều khiển ước lượng tốc độ mạng từ thời gian của lệnh gửi. Lệnh này chỉ bị chặn khi bộ đệm TCP đầy. File chỉ 2 MiB nên có thể nằm gọn trong bộ đệm, khiến tốc độ mạng bị đánh giá cao và codec nhanh nhưng nén kém được chọn. Cùng cơ chế này có thể giải thích vì sao văn bản ở 1 Mbps chỉ được 1,36× so với 2,3–3,8× của log.
- **Mô phỏng, không phải mạng thật.** Proxy giới hạn băng thông nhưng không có độ trễ dao động, mất gói hay nghẽn như wifi. Tất cả chạy trên một máy (relay, proxy, bên gửi và bên nhận chia sẻ CPU), dù đo CPU cho thấy chưa có bên nào chạm giới hạn. Chưa có đo trên hai máy thật.
- **Đồng hồ Windows và ước lượng tốc độ mạng (đã xử lý).** `time.Now()` của Go trên máy này chỉ chính xác khoảng 0,5 ms, nên bản adaptive ban đầu vô tình bỏ qua các lần gửi cực ngắn. Khi thay bằng đồng hồ chính xác mà chưa sửa gì khác, kết quả tệ đi rõ rệt (80–98% dữ liệu bị gửi không nén), vì các lần gửi bị bộ đệm TCP nuốt làm ước lượng tốc độ mạng nhảy lên khoảng 4.000 lần giá trị thật. Mình đã sửa cách ước lượng (tổng byte chia tổng thời gian trên cửa sổ suy giảm, có chặn trên). Đo lại: bản mới ngang bản ban đầu (0,99–1,04×) và nhanh hơn croc gốc 1,22–3,41× với file dễ nén, nên các số trong bảng trên vẫn dùng được và không còn phụ thuộc vào độ thô của đồng hồ. Chưa chạy thử trên Linux hoặc macOS. Chi tiết ở `docs/oracle-regret-findings.md`.
- **Nhiễu ở 500 Mbps.** Cùng croc gốc nhưng hai lần đo cách nhau cho thông lượng lệch tới 1,9 lần ở một số ô. Lần đo đầu cho `random` 500 Mbps ra adaptive chậm hơn `--no-compress` 25%, nhưng đo lại 5 lần xen kẽ cả ba cấu hình thì adaptive 48,0, `--no-compress` 47,5, gốc 46,8 MB/s, nên kết quả ban đầu là nhiễu. Bảng dùng số đo lại cho hai ô này (`random` và `zip` ở 500 Mbps).
- **Cột `--no-compress` đo ở một đợt khác** (đợt baseline), còn croc gốc và adaptive đo xen kẽ trong cùng đợt. So sánh với `--no-compress` kém chặt hơn so với so sánh giữa gốc và adaptive. Riêng các ô 500 Mbps có thể lệch đáng kể.
- **Cỡ mẫu nhỏ:** 3 lần mỗi ô (5 lần ở hai ô được đo lại). Chưa tính khoảng tin cậy.
- **Lỗi thỉnh thoảng ở bước bắt tay (lỗi có sẵn của relay croc, không do bản nén).** Khoảng 3–6% lượt đo gặp `flate: corrupt input before offset 6` hoặc `EOF` ngay lúc kết nối (chỉ khoảng 10 KB đi qua), kể cả với croc gốc và kể cả sau khi nâng giới hạn vào phòng của relay. Mình đã loại các lượt đó và chạy lại.
  Một reviewer độc lập đã tái hiện lỗi trên croc gốc v11.5.4 (không có code adaptive, không có proxy): chạy 4 truyền song song qua relay cục bộ thì thấy khoảng 3% lỗi (2/60 và 2/80 lượt). Cơ chế, mình đã đọc lại code để xác nhận: ở `src/tcp/tcp.go:477-495`, relay chờ khung "room" của client chỉ 5 ms. Nếu phần đầu khung đến nhưng phần thân đến trễ vài ms, `comm.go:296-312` trả về bộ đệm đã cấp phát nhưng mới đọc dở, kèm lỗi timeout. `tcp.go` bỏ qua timeout nhưng vẫn giải mã bộ đệm dở dang (vì chỉ kiểm tra `len(earlyRoom) > 0`), giải mã thất bại và relay đóng kết nối, nên client thấy reset hoặc EOF. Nhật ký relay ở các lượt lỗi có chuỗi `i/o timeout` rồi `message authentication failed`.
  Biến thể chính xác `flate: corrupt input before offset 6` thì **chưa được tái hiện riêng**, nên việc nó là hệ quả của cùng lỗi này (giống lỗi từng xuất hiện trong GUI) mới chỉ là khả năng cao. Lỗi chưa được sửa trong bản này. Cách sửa gợi ý: chỉ dùng hạn chót ngắn cho 8 byte đầu của khung và cho phần thân hạn chót đầy đủ, hoặc để client tự thử lại. Bài toán nén không phụ thuộc vào lỗi này.
- Chưa đo **chi phí CPU phía nhận** một cách riêng (Huffman giải nén chỉ khoảng 150–190 MB/s, chậm hơn s2 và zstd). Bộ điều khiển chỉ mô hình hóa tốc độ nén của bên gửi.
- **Văn bản và log trong bài đo là dữ liệu tổng hợp** (từ ngẫu nhiên có cấu trúc), không phải tài liệu thật, nên tỉ lệ nén thật có thể khác.
- Một số test có sẵn của croc/app fail trên máy này (5 test của `src/croc` và `src/tcp`, 4 test của app) **y hệt trên bản gốc chưa sửa**, nên không phải do thay đổi này.

## 6. Cách chạy lại

Từ thư mục `croc-desktop`:

```powershell
go build -o ..\tools\croc-adaptive.exe .\bench\croc
go run .\bench\run -variants "stock=..\tools\croc11.exe,nocompress=..\tools\croc11.exe:--no-compress,adaptive=..\tools\croc-adaptive.exe" `
    -rates 1,10,50,500 -kinds all -reps 3 -secs 15 -out bench\results\my-run.csv
go run .\bench\codecs
```

Dữ liệu thô nằm trong `croc-desktop/bench/results/` (`baseline_final.csv`, `adaptive_final.csv`, `rerun_500_incompressible.csv`). Cần khoảng 300 MB trống trên ổ `D:` và để máy cắm sạc, không cho ngủ.
