# Đánh giá chế độ "Tự động" chọn kỹ thuật nén

Ngày đo: 5/12/2026. Mã: `autoeval_test.go`, `bench/autoeval/`. Số liệu thô: `bench/results/autoeval{1,2,3}-{runs,choices}.csv`.

## Câu hỏi

Chế độ Tự động (tab Gửi) phân tích mẫu ≤ 1 MiB của file, ước tính tốc độ đường truyền rồi chọn một bộ kỹ thuật. Hai tiêu chí đặt ra trước khi đo:

1. Thời gian truyền của lựa chọn Tự động nằm trong 5% so với preset cố định nhanh nhất.
2. Không chậm hơn croc gốc quá 5% (không gây hại).

## Cách đo

- 13 file thật (`D:\croc-test`) × 3 tốc độ đường truyền (1, 10, 100 Mbit/s) = 39 ô.
- Mỗi ô gửi cùng dữ liệu bằng 3 preset cố định (`toi-uu`, `croc-goc`, `chi-s2`) qua relay nội bộ bị giới hạn băng thông, 3 lần lặp, thứ tự xoay vòng để không preset nào luôn chạy trước. Lấy trung vị. Mỗi lần chạy đều kiểm SHA-256 nơi nhận.
- Tự động được hỏi một lần (đã biết giới hạn upload). Kết quả của nó là số đo của preset có bộ kỹ thuật trùng với lựa chọn của nó, nên nhiễu đo không thể làm Tự động trông tốt hơn.
- Kích thước dữ liệu mỗi ô = tốc độ × 20 giây ở mức không nén, kẹp trong [2 MiB, 24 MiB]. Ở 100 Mbit/s mọi file đều bị cắt còn 24 MiB đầu, nên mỗi lần truyền chỉ kéo dài khoảng 0,1–2 giây.
- Tổng: 351 lần truyền (39 ô × 3 preset × 3 lần), 0 lần sai hash.

## Kết quả

Trong 39 ô (tệp × tốc độ), chế độ Tự động nằm trong 5% của preset nhanh nhất ở 34/39 ô.

| Tệp | Mbit/s | Loại | Tự động chọn | Tự động (s) | Nhanh nhất | (s) | croc gốc (s) | ×nhanh nhất | ×croc gốc | Nhiễu tối đa | Kết luận |
|---|---:|---|---|---:|---|---:|---:|---:|---:|---:|---|
| test-800mb.zip | 1 | incompressible | chi-s2 | 19.89 | croc-goc | 19.87 | 19.87 | 1.00 | 1.00 | 0% | đạt |
| test-800mb.zip | 10 | incompressible | chi-s2 | 20.15 | croc-goc | 20.10 | 20.10 | 1.00 | 1.00 | 0% | đạt |
| test-800mb.zip | 100 | incompressible | chi-s2 | 2.15 | chi-s2 | 2.15 | 2.16 | 1.00 | 1.00 | 4% | đạt |
| test-am-thanh-32mb.wav | 1 | light | toi-uu | 18.45 | croc-goc | 18.26 | 18.26 | 1.01 | 1.01 | 2% | đạt |
| test-am-thanh-32mb.wav | 10 | light | chi-s2 | 18.57 | croc-goc | 18.52 | 18.52 | 1.00 | 1.00 | 0% | đạt |
| test-am-thanh-32mb.wav | 100 | light | chi-s2 | 1.92 | croc-goc | 1.90 | 1.90 | 1.01 | 1.01 | 2% | đạt |
| test-bang-du-lieu-30mb.csv | 1 | compressible | toi-uu | 7.10 | toi-uu | 7.10 | 11.14 | 1.00 | 0.64 | 7% | đạt |
| test-bang-du-lieu-30mb.csv | 10 | compressible | toi-uu | 6.08 | toi-uu | 6.08 | 11.40 | 1.00 | 0.53 | 1% | đạt |
| test-bang-du-lieu-30mb.csv | 100 | compressible | chi-s2 | 0.89 | chi-s2 | 0.89 | 1.24 | 1.00 | 0.72 | 42% | đạt |
| test-hinh-anh-18mb.bmp | 1 | compressible | toi-uu | 6.49 | toi-uu | 6.49 | 15.66 | 1.00 | 0.41 | 4% | đạt |
| test-hinh-anh-18mb.bmp | 10 | compressible | toi-uu | 4.68 | toi-uu | 4.68 | 11.79 | 1.00 | 0.40 | 4% | đạt |
| test-hinh-anh-18mb.bmp | 100 | compressible | chi-s2 | 0.65 | chi-s2 | 0.65 | 1.44 | 1.00 | 0.45 | 17% | đạt |
| test-json-nhat-ky-25mb.json | 1 | compressible | toi-uu | 2.62 | toi-uu | 2.62 | 10.91 | 1.00 | 0.24 | 5% | đạt |
| test-json-nhat-ky-25mb.json | 10 | compressible | toi-uu | 2.28 | toi-uu | 2.28 | 11.23 | 1.00 | 0.20 | 1% | đạt |
| test-json-nhat-ky-25mb.json | 100 | compressible | chi-s2 | 0.39 | chi-s2 | 0.39 | 1.26 | 1.00 | 0.31 | 99% | đạt |
| test-log-50mb.log | 1 | compressible | toi-uu | 5.48 | toi-uu | 5.48 | 12.65 | 1.00 | 0.43 | 3% | đạt |
| test-log-50mb.log | 10 | compressible | toi-uu | 5.27 | toi-uu | 5.27 | 12.93 | 1.00 | 0.41 | 1% | đạt |
| test-log-50mb.log | 100 | compressible | chi-s2 | 0.68 | toi-uu | 0.64 | 1.35 | 1.06 | 0.50 | 134% | không phải tốt nhất |
| test-ma-nguon-20mb.go | 1 | compressible | toi-uu | 1.44 | toi-uu | 1.44 | 12.44 | 1.00 | 0.12 | 65% | đạt |
| test-ma-nguon-20mb.go | 10 | compressible | toi-uu | 0.95 | chi-s2 | 0.87 | 10.67 | 1.09 | 0.09 | 163% | không phải tốt nhất |
| test-ma-nguon-20mb.go | 100 | compressible | toi-uu | 0.15 | chi-s2 | 0.14 | 1.11 | 1.07 | 0.14 | 7% | không phải tốt nhất |
| test-nhi-phan-thua-24mb.bin | 1 | compressible | toi-uu | 1.48 | toi-uu | 1.48 | 3.19 | 1.00 | 0.46 | 1% | đạt |
| test-nhi-phan-thua-24mb.bin | 10 | compressible | toi-uu | 1.04 | toi-uu | 1.04 | 3.41 | 1.00 | 0.30 | 113% | đạt |
| test-nhi-phan-thua-24mb.bin | 100 | compressible | toi-uu | 0.18 | chi-s2 | 0.17 | 0.39 | 1.06 | 0.46 | 12% | không phải tốt nhất |
| test-sql-dump-30mb.sql | 1 | compressible | toi-uu | 3.21 | toi-uu | 3.21 | 12.81 | 1.00 | 0.25 | 2% | đạt |
| test-sql-dump-30mb.sql | 10 | compressible | toi-uu | 2.66 | toi-uu | 2.66 | 13.07 | 1.00 | 0.20 | 1% | đạt |
| test-sql-dump-30mb.sql | 100 | compressible | toi-uu | 0.37 | chi-s2 | 0.35 | 1.36 | 1.06 | 0.27 | 8% | không phải tốt nhất |
| test-trang-web-15mb.html | 1 | compressible | toi-uu | 1.90 | toi-uu | 1.90 | 11.64 | 1.00 | 0.16 | 8% | đạt |
| test-trang-web-15mb.html | 10 | compressible | toi-uu | 0.95 | toi-uu | 0.95 | 7.50 | 1.00 | 0.13 | 4% | đạt |
| test-trang-web-15mb.html | 100 | compressible | toi-uu | 0.14 | toi-uu | 0.14 | 0.80 | 1.00 | 0.18 | 14% | đạt |
| test-video-40mb.mp4 | 1 | incompressible | chi-s2 | 19.72 | croc-goc | 19.69 | 19.69 | 1.00 | 1.00 | 0% | đạt |
| test-video-40mb.mp4 | 10 | incompressible | chi-s2 | 20.05 | chi-s2 | 20.05 | 20.05 | 1.00 | 1.00 | 0% | đạt |
| test-video-40mb.mp4 | 100 | incompressible | chi-s2 | 2.09 | croc-goc | 2.06 | 2.06 | 1.01 | 1.01 | 1% | đạt |
| test-video-da-nen-40mb.bin | 1 | incompressible | chi-s2 | 19.82 | chi-s2 | 19.82 | 19.82 | 1.00 | 1.00 | 0% | đạt |
| test-video-da-nen-40mb.bin | 10 | incompressible | chi-s2 | 20.06 | chi-s2 | 20.06 | 20.06 | 1.00 | 1.00 | 0% | đạt |
| test-video-da-nen-40mb.bin | 100 | incompressible | chi-s2 | 2.06 | chi-s2 | 2.06 | 2.06 | 1.00 | 1.00 | 1% | đạt |
| test-xen-ke-48mb.bin | 1 | compressible | toi-uu | 12.04 | toi-uu | 12.04 | 15.63 | 1.00 | 0.77 | 8% | đạt |
| test-xen-ke-48mb.bin | 10 | compressible | toi-uu | 12.67 | toi-uu | 12.67 | 16.48 | 1.00 | 0.77 | 1% | đạt |
| test-xen-ke-48mb.bin | 100 | compressible | chi-s2 | 1.52 | chi-s2 | 1.52 | 1.78 | 1.00 | 0.85 | 15% | đạt |

### Vi phạm

- test-log-50mb.log ở 100 Mbit/s: không phải tốt nhất; Tự động chọn chi-s2 (0.68 s), nhanh nhất là toi-uu (0.64 s), croc gốc 1.35 s. Lý do đã ghi: Dữ liệu nén tốt (S2 còn ~36%, zstd mạnh còn ~23%). Băng thông ~12.5 MB/s: zstd mạnh (59 MB/s) không lợi hơn S2 nên tắt để đỡ tốn CPU. (băng thông lấy từ: giới hạn upload)
- test-ma-nguon-20mb.go ở 10 Mbit/s: không phải tốt nhất; Tự động chọn toi-uu (0.95 s), nhanh nhất là chi-s2 (0.87 s), croc gốc 10.67 s. Lý do đã ghi: Dữ liệu nén tốt (S2 còn ~8%, zstd mạnh còn ~2%). Băng thông ~1.2 MB/s đủ chậm nên zstd mạnh nhanh hơn ~65%: bật đủ kỹ thuật. (băng thông lấy từ: giới hạn upload)
- test-ma-nguon-20mb.go ở 100 Mbit/s: không phải tốt nhất; Tự động chọn toi-uu (0.15 s), nhanh nhất là chi-s2 (0.14 s), croc gốc 1.11 s. Lý do đã ghi: Dữ liệu nén tốt (S2 còn ~8%, zstd mạnh còn ~2%). Băng thông ~12.5 MB/s đủ chậm nên zstd mạnh nhanh hơn ~9%: bật đủ kỹ thuật. (băng thông lấy từ: giới hạn upload)
- test-nhi-phan-thua-24mb.bin ở 100 Mbit/s: không phải tốt nhất; Tự động chọn toi-uu (0.18 s), nhanh nhất là chi-s2 (0.17 s), croc gốc 0.39 s. Lý do đã ghi: Dữ liệu nén tốt (S2 còn ~8%, zstd mạnh còn ~4%). Băng thông ~12.5 MB/s đủ chậm nên zstd mạnh nhanh hơn ~34%: bật đủ kỹ thuật. (băng thông lấy từ: giới hạn upload)
- test-sql-dump-30mb.sql ở 100 Mbit/s: không phải tốt nhất; Tự động chọn toi-uu (0.37 s), nhanh nhất là chi-s2 (0.35 s), croc gốc 1.36 s. Lý do đã ghi: Dữ liệu nén tốt (S2 còn ~20%, zstd mạnh còn ~12%). Băng thông ~12.5 MB/s đủ chậm nên zstd mạnh nhanh hơn ~11%: bật đủ kỹ thuật. (băng thông lấy từ: giới hạn upload)

## Đọc kết quả

Theo từng nhóm: ở 1 Mbit/s đạt 13/13 ô, ở 10 Mbit/s 12/13, ở 100 Mbit/s 9/13. Theo loại dữ liệu: file không nén được 9/9, file nén được 22/27, loại "ít nén" 3/3. So với croc gốc, Tự động nhanh hơn rõ ở mọi file nén được (×0,09–×0,85 thời gian của croc gốc) và bằng croc gốc ở file không nén được.

Năm ô không đạt, tất cả là chênh lệch nhỏ:

- Năm ô là Tự động chậm hơn preset tốt nhất 6–9% (`test-log` 100 Mbit/s, `test-ma-nguon` 10 và 100 Mbit/s, `test-nhi-phan-thua` 100 Mbit/s, `test-sql-dump` 100 Mbit/s). Cả năm đều là lần truyền ngắn (0,15–0,95 giây), và cột "Nhiễu tối đa" của chính các ô đó là 7–163%. Chênh 6–9% nằm trong nhiễu; số liệu này không chứng minh Tự động chọn sai, cũng không chứng minh nó chọn đúng.
- Tiêu chí "không gây hại" không bị vi phạm ở ô nào. Ô `test-am-thanh` ở 100 Mbit/s từng đo 2,13 giây so với croc gốc 1,97 giây (chậm hơn 8%, 3 lần lặp); đo lại với 10 lần lặp trên máy rảnh cho Tự động (`chi-s2`) 1,92 giây so với croc gốc 1,90 giây (×1,01, nhiễu 2%), nên lần đo 8% là nhiễu. Số liệu thô ở `autoeval3`; lần đo lại thay thế ô cũ.

Hai tiêu chí chỉ có ý nghĩa thống kê ở 1 và 10 Mbit/s (truyền 1–20 giây; nhiễu dưới 10% ở 23/26 ô, ba ô còn lại 65–163%). Ở đó Tự động đạt 25/26 ô và không có ô nào chậm hơn croc gốc quá 1% (tối đa ×1,01).

## Hạn chế (cần biết trước khi trích số)

1. **File ảnh gốc bị xóa nhầm rồi tạo lại.** Lần chạy đầu của harness xóa `test-hinh-anh-18mb.bmp` vì coi bản sao tạm là file gốc. File được tạo lại bằng đúng trình sinh ban đầu (cùng kích thước và thống kê, nhưng nhiễu khác), nên số liệu của ô ảnh không so sánh trực tiếp được với các lần đo cũ. Lỗi đã sửa (harness không bao giờ xóa file nguồn) và có thể chạy tiếp bằng `AUTOEVAL_SKIP`.
2. **Chạy song song với việc khác.** Trong lúc đo phần 2, máy còn chạy trình duyệt kiểm thử, dev server và vitest từng đợt ngắn. Vì thứ tự preset được xen kẽ nên trôi chung ảnh hưởng đều các preset, nhưng nhiễu vẫn tăng, nhất là ở các lần truyền dưới 1 giây.
3. **Dữ liệu bị cắt.** Mọi file lớn hơn 24 MiB chỉ được gửi phần đầu (không phải toàn bộ 800 MB hay 50 MB). Tốc độ nén của phần đầu có thể khác phần còn lại.
4. **Một máy, đường truyền giả lập.** Relay nội bộ giới hạn băng thông bằng bộ điều tốc; không có mất gói, độ trễ hay máy thật hai đầu.
5. **Tolerance 5% cố định** chọn trước khi đo; không được chỉnh sau khi thấy kết quả.
6. **Cách báo tốc độ cho Tự động đã đổi sau lần đo 1–2.** Lúc đó harness báo tốc độ đường truyền giả lập qua ô "giới hạn upload", nên cột lý do trong `autoeval{1,2}-choices.csv` ghi "băng thông lấy từ: giới hạn upload". Giới hạn upload thật được croc tính trên dữ liệu gốc (không phải tốc độ đường truyền), nên bản hiện tại báo tốc độ trực tiếp (`autoeval3` ghi "đường truyền giả lập"). Lựa chọn của Tự động ở cùng một tốc độ không đổi; chỉ cách báo và dòng lý do khác.

## Chạy lại

```
AUTOEVAL=1 AUTOEVAL_DIR=D:\croc-test AUTOEVAL_OUT=bench/results/autoeval go test -run TestAutoEval -v -timeout 5h .
go run ./bench/autoeval/report bench/results/autoeval
```

Nhiều phần (một lần chạy bị dừng giữa chừng) được gộp bằng cách liệt kê nhiều tiền tố; phần sau thay thế phần trước ở cùng cặp (file, tốc độ).
