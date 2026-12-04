# Kết quả đo: bộ điều khiển cách tối ưu bao xa, và CPU có phải nút thắt không

Hai câu hỏi cần trả lời trước khi chọn hướng cải tiến tiếp theo:
1. Bộ điều khiển hiện tại chậm hơn một "oracle" (biết trước chi phí từng chunk) bao nhiêu? (**regret**)
2. Ở mạng nhanh, CPU có phải nút thắt không? (quyết định có nên nén song song)

## 1. Regret của bộ điều khiển so với oracle

**Cách đo.** Công cụ `bench/oracle` nén thử từng chunk 32 KiB bằng cả 4 codec (kích thước và thời gian thật, đo bằng đồng hồ độ phân giải cao). Sau đó chạy **đúng bộ điều khiển thật** (`compress.Controller`) trên một đường truyền mô hình hóa và so với: oracle (chọn codec tốt nhất cho từng chunk khi biết trước mọi chi phí) và các cách cố định một codec. `regret = thời gian bộ điều khiển / thời gian oracle − 1`. Không có bộ đệm thì chi phí các chunk cộng dồn nên oracle đúng là tối ưu. Có bộ đệm thì nén và xả mạng chồng lên nhau, và oracle chỉ là "tốt nhất giữa chọn từng chunk theo chi phí và dùng một codec cố định", tức là cận trên của mức tối ưu thật, nên regret có bộ đệm là cận dưới. Mỗi cấu hình chạy hai lượt: 90 dòng so sánh được, chênh nhau tối đa 8,5 điểm phần trăm, và 3 dòng chênh quá 5 điểm, đều với bộ đệm 256 KiB: văn bản 1000 Mbps (55,3 so với 46,8), văn bản 500 Mbps (12,4 so với 4,4) và xen kẽ 10 Mbps (20,7 so với 13,4). Các bảng dưới đây là lượt 1; dòng nào có bộ đệm và ở mạng nhanh thì nên coi là dao động vài điểm.

**Mô hình.** Một kết nối, mỗi chunk được nén rồi gửi nối tiếp, đường truyền chảy với tốc độ không đổi sau một bộ đệm (0 hoặc 256 KiB). Bộ đệm lớn tái hiện điểm yếu "tốc độ mạng bị đánh giá quá cao khi lệnh gửi chưa bị chặn". Dữ liệu "alt" là các khối 1 MiB xen kẽ văn bản và ngẫu nhiên.

**Regret (%), file 16 MiB.** Cột mạng: 1, 10, 50, 500, 1000 Mbps.

| Dữ liệu | Không bộ đệm | Bộ đệm 256 KiB |
|---|---|---|
| Văn bản | 0,2 / 0,2 / 0,2 / 0,4 / 1,2 | 1,5 / 2,0 / 1,6 / 12,4 / 55,3 |
| Log | 0,7 / 0,7 / 0,5 / 0,3 / 0,5 | 4,8 / 4,7 / 5,8 / 0,2 / 1,2 |
| Ngẫu nhiên | 0,0 / 0,0 / 0,0 / 0,0 / 0,1 | 0,0 / 0,0 / 0,0 / 0,0 / 0,0 |
| Zip | 0,0 / 0,0 / 0,0 / 0,0 / 0,1 | 0,0 / 0,0 / 0,0 / 0,0 / 0,0 |
| Nửa văn bản, nửa ngẫu nhiên | 0,1 / 0,1 / 0,1 / 0,5 / 0,6 | 0,8 / 1,0 / 0,8 / 5,3 / 10,7 |
| Xen kẽ (alt) | 12,1 / 19,0 / 24,1 / 15,2 / 7,1 | 12,8 / 20,7 / 29,0 / 32,2 / 31,0 |

**Regret (%), file nhỏ 0,25 MiB (8 chunk)** ("n/a": oracle dưới 20 ms, không so được):

| Dữ liệu | Không bộ đệm (1 / 10 / 50 Mbps) | Bộ đệm 256 KiB (1 / 10 / 50 Mbps) |
|---|---|---|
| Văn bản | 14,7 / 13,3 / n/a | 41,0 / 40,1 / n/a |
| Log | 46,3 / 43,7 / n/a | 71,7 / 70,8 / n/a |
| Ngẫu nhiên, zip | 0,0 / 0,0 / 0,1 | 0,0 / 0,0 / 0,0 |
| Nửa văn bản, nửa ngẫu nhiên | 7,5 / 7,1 / 5,7 | 10,2 / 10,1 / 9,4 |

Dòng "xen kẽ" bị bỏ vì ở 0,25 MiB bộ dữ liệu này chưa đến một khối 1 MiB nên chỉ là văn bản (trùng dòng văn bản).

**Đọc kết quả:**
- **Dữ liệu đồng nhất, file lớn, ước lượng mạng chính xác: bộ điều khiển gần tối ưu** (regret ≤ 1,2%). Với file không nén được thì bằng 0.
- **Điểm yếu 1, dữ liệu đổi tính chất (xen kẽ): regret 7–32%.** Có hai cơ chế, cả hai mới được quan sát, chưa tách riêng bằng thí nghiệm bỏ từng yếu tố:
  - **Số đo cũ của các codec không được dùng.** Chỉ codec vừa dùng được cập nhật số đo (code: `Observe` chỉ cập nhật `stat[Codec]`, không có suy giảm). Ở 1 Mbps, sau một khối ngẫu nhiên, tỉ lệ nén của zstd rơi về ~1 nên zstd trông tệ, còn Huffman giữ số đo cũ (tốt). Khối văn bản kế tiếp được gửi hoàn toàn bằng Huffman (hoặc hoàn toàn bằng zstd) và zstd không được thử lại trong khối Huffman. Reviewer xem chuỗi từng khối và thấy đúng hành vi này.
  - **Bị kẹt ở chế độ không nén.** Ở 10–50 Mbps (các dòng tệ nhất, 19–24%), bộ điều khiển gửi thẳng 129 trên 512 chunk (10 Mbps) và 257 trên 512 chunk (50 Mbps), kể cả các chunk văn bản. Nó chỉ thử nén lại sau 64 chunk không nén liên tiếp (`ProbeEvery = 64`), trong khi một khối chỉ có 32 chunk, nên nhiều khối văn bản bị gửi không nén. Cách sửa "làm mới số đo cũ" không chữa được cơ chế này, cần rút ngắn chu kỳ thăm dò hoặc thăm dò theo thay đổi của dữ liệu.
- **Điểm yếu 2, file nhỏ: regret 6–72%.** 8 chunk không đủ để bộ điều khiển học: chunk đầu mặc định s2, rồi thử từng codec một lần.
- **Điểm yếu 3, bộ đệm che tốc độ mạng:** với bộ đệm 256 KiB ở mạng nhanh, regret tăng rõ (văn bản: 12,4% ở 500 Mbps và 55,3% ở 1000 Mbps trong lượt 1; lượt 2 ra 4,4% và 46,8%, nên chỉ nên đọc là "vài chục phần trăm, dao động"). Mình viết ở bản trước rằng bộ điều khiển "cứ dùng s2": **sai**. Chuỗi chọn là một hỗn hợp (1000 Mbps: 217 không nén, 171 Huffman, 123 s2; 500 Mbps: 3 không nén, 237 Huffman, 271 s2), và s2 cố định ngang oracle ở đó, nên phần thiệt đến từ việc chọn không nén và Huffman. Cơ chế khả dĩ (chưa tách riêng): lệnh gửi trả về ngay thì `SendDur = 0` và bộ điều khiển bỏ qua mẫu tốc độ mạng đó, nên ước lượng chỉ lấy từ vài lần gửi bị chặn một phần, và vì nén chồng lên xả mạng nên ước lượng tốc độ mạng bị thổi phồng.

## 2. CPU có phải nút thắt không

**Cách đo.** Mỗi lượt truyền thật ghi thêm số giây CPU của tiến trình gửi và nhận (`send_cpu_s`, `recv_cpu_s`). File 100 MiB, 3 lần mỗi ô, mạng 500 Mbps và không giới hạn. Máy có 12 lõi logic. "Mức dùng" = giây CPU / thời gian thực (1,0 = một lõi đầy).

| Dữ liệu | Mạng | Cấu hình | Thời gian (s) | MB/s | CPU gửi (s) | CPU nhận (s) | Mức dùng gửi | Mức dùng nhận |
|---|---|---|---:|---:|---:|---:|---:|---:|
| Văn bản | 500 | croc gốc | 1,97 | 53,1 | 0,78 | 1,78 | 0,39 | 0,90 |
| Văn bản | 500 | adaptive | 1,59 | 65,8 | 0,88 | 0,88 | 0,55 | 0,55 |
| Văn bản | ∞ | croc gốc | 1,83 | 57,4 | 0,75 | 1,78 | 0,41 | 0,97 |
| Văn bản | ∞ | adaptive | 1,20 | 87,4 | 0,91 | 0,83 | 0,76 | 0,69 |
| Log | 500 | croc gốc | 1,91 | 54,9 | 0,87 | 1,99 | 0,46 | 1,04 |
| Log | 500 | adaptive | 1,33 | 79,0 | 1,03 | 0,86 | 0,77 | 0,65 |
| Log | ∞ | croc gốc | 1,68 | 62,3 | 0,77 | 1,86 | 0,46 | 1,11 |
| Log | ∞ | adaptive | 1,07 | 97,7 | 0,84 | 0,68 | 0,78 | 0,63 |
| Ngẫu nhiên | 500 | croc gốc | 2,21 | 47,5 | 0,60 | 0,87 | 0,27 | 0,39 |
| Ngẫu nhiên | 500 | adaptive | 2,25 | 46,5 | 0,61 | 0,90 | 0,27 | 0,40 |
| Ngẫu nhiên | ∞ | croc gốc | 1,07 | 97,7 | 0,60 | 0,79 | 0,56 | 0,74 |
| Ngẫu nhiên | ∞ | adaptive | 1,18 | 88,6 | 0,61 | 0,75 | 0,52 | 0,63 |

**Đọc kết quả:**
- **Ở mạng 500 Mbps với file không nén được, CPU không phải nút thắt:** mỗi bên chỉ dùng khoảng 0,27–0,40 lõi. Mức 46–48 MB/s khớp với trần đường truyền giả lập (500 Mbps = 62,5 MB/s) cộng khoảng 0,5 giây chi phí cố định mỗi lần truyền (kết nối, bắt tay, băm file). Báo cáo trước đó ghi "bị giới hạn bởi CPU" là **sai**, đã sửa.
- **Bên nhận của croc gốc là bên nặng nhất khi dữ liệu dễ nén:** 1,78–1,99 giây CPU, khoảng một lõi đầy (mức dùng 0,90–1,11). Nguyên nhân khả dĩ: giải nén Huffman chậm (khoảng 150–190 MB/s theo công cụ đo codec). **Adaptive giảm CPU bên nhận còn khoảng một nửa** (0,68–0,90 giây), nhưng tăng nhẹ CPU bên gửi (0,84–1,03 so với 0,75–0,87 giây).
- **Mức dùng CPU bên gửi chỉ là cận trên.** Tử số là CPU của tiến trình gửi trong cả đời nó (khởi động, băm file, 1,5 giây chờ trước khi bên nhận chạy, rồi truyền), còn mẫu số chỉ là thời gian bên nhận chạy. Con số "0,27 lõi" vì vậy là cận trên, càng củng cố kết luận. CPU của relay không tính.
- **Không có bên nào chạm nhiều lõi.** Với 12 lõi, mức dùng trung bình ≤ ~1 lõi. Thời gian thực còn gồm khoảng 0,5–1 giây khởi động, nên mức dùng trong đoạn truyền thuần có thể cao hơn các số trên, nhưng bảng này không tách riêng được.

## 3. Kết luận và hướng đi

- **(a) Còn chỗ cải tiến bộ điều khiển: có.** Gần tối ưu ở dữ liệu đồng nhất, nhưng yếu ở dữ liệu đổi tính chất (7–32%), file nhỏ (6–72%) và khi bộ đệm che tốc độ mạng (thêm 5–55%).
- **(b) Nén song song: chưa có bằng chứng.** Với dữ liệu này CPU không chạm giới hạn. Nên để sau, và chỉ làm nếu đo trên phần cứng yếu hơn hoặc mạng nhanh hơn cho thấy CPU là nút thắt.
- **Ưu tiên đề xuất:** (1) sửa vấn đề đo thời gian trên Windows (mục dưới), (2) chữa hai cơ chế của dữ liệu đổi tính chất: làm mới số đo của các codec không được dùng và rút ngắn chu kỳ thăm dò khi đang gửi không nén, (3) dự đoán tỉ lệ nén từ mẫu dữ liệu cho file nhỏ.

## 4. Phát hiện quan trọng cần xử lý: đồng hồ trên Windows quá thô

Trên máy Windows này, `time.Now()` và `time.Since()` của Go có độ phân giải khoảng **0,5 ms**. Mình đo: 2.000 lần nén s2 một chunk 32 KiB (trung bình thật 11,8 µs) thì 1.972 lần đọc ra **0** và 28 lần đọc ra ≥ 506 µs.

Code gửi của croc đo thời gian nén và thời gian gửi bằng `time.Now()`. Bộ điều khiển chỉ ghi tốc độ nén khi thời gian nén > 0, chỉ coi một codec là "đã đo" khi có cả mẫu tỉ lệ và mẫu tốc độ, và chỉ ghi tốc độ mạng khi thời gian gửi > 0. Phần đọc code này đã được reviewer xác nhận.

**Đã kiểm chứng bằng cách sửa đồng hồ và đo lại (kế hoạch `2026-12-01-hires-clock-fix`).** Mình thêm bộ đếm độ phân giải cao vào code gửi, cho bên gửi ghi tỉ lệ codec thật ở mức debug, rồi chạy cùng một benchmark với ba cấu hình: croc gốc, adaptive **cũ** (đồng hồ thô) và adaptive **mới** (đồng hồ chính xác). Thông lượng (MB/s), trung bình 3 lần đo (adaptive mới ở `log` 50 Mbps chỉ có 2 lần vì một lượt dính lỗi bắt tay của relay):

| Dữ liệu | Mạng (Mbps) | croc gốc | adaptive cũ | adaptive mới | Tỉ lệ codec của bản mới (không nén / Huffman / s2 / zstd, %) |
|---|---:|---:|---:|---:|---|
| Văn bản | 10 | 1,99 | 2,99 | **1,23** | 97 / 2 / 0 / 1 |
| Văn bản | 50 | 9,92 | 16,20 | **6,12** | 97–98 / 1–2 / 0–1 / 0 |
| Văn bản | 500 | 62,31 | 76,62 | **50,43** | 98 / 2 / 0 / 0 |
| Log | 10 | 1,86 | 5,33 | **1,50** | 64–80 / 0–1 / 19–35 / 1 |
| Log | 50 | 9,28 | 26,57 | **6,08** | 98 / 2 / 0 / 0 |
| Log | 500 | 57,10 | 89,67 | **48,61** | 86–96 / 0 / 4–13 / 0 |
| Ngẫu nhiên | 10, 50, 500 | như nhau | như nhau | như nhau | 95–98 không nén |

**Kết luận (đã được đo, không còn là suy luận):**
- Sửa đồng hồ **làm tệ đi rõ rệt** với file dễ nén: bản mới chậm hơn bản cũ 1,5–4,3 lần và còn chậm hơn cả croc gốc. Nó gửi 80–98% số byte **không nén**, kể cả văn bản và log.
- Giả thuyết mình nêu trước đó là bộ điều khiển "nghiêng về zstd" ở mạng nhanh thì **sai hướng**. Hành vi thật là bị **kẹt ở chế độ không nén**.
- Cơ chế khả dĩ (chưa tách riêng bằng thí nghiệm): với đồng hồ chính xác, các lần gửi cực ngắn (bộ đệm TCP nuốt cả lệnh gửi) giờ được ghi lại, và bộ điều khiển lấy trung bình tốc độ từng lần gửi nên các mẫu "nhanh vô lý" đó kéo ước lượng tốc độ mạng lên rất cao. Khi tốc độ mạng trông gần vô hạn thì không nén luôn rẻ nhất. Đồng hồ thô trước đây vô tình **lọc bỏ** các mẫu đó (đọc ra 0 nên bị bỏ qua). Bộ mô phỏng ở mục 1 cũng bỏ qua chúng (gán 0), nên không tái hiện được lỗi này.
- **Hệ quả quan trọng:** các số liệu "adaptive" trong báo cáo benchmark chính **vẫn là phép đo thật** của bản dựng trên Windows, nhưng hiệu quả đó phụ thuộc vào độ thô của đồng hồ Windows. Trên máy có đồng hồ chính xác (Linux, macOS), bản dựng hiện tại có thể cho kết quả giống "adaptive mới" ở trên, tức tệ. Đây là suy luận từ thí nghiệm trên, chưa chạy trên Linux.

**Đã sửa cách ước lượng tốc độ mạng và đo lại (kế hoạch `2026-12-01-link-estimator-fix`).** Với đồng hồ chính xác giữ nguyên, mình thay "trung bình từng lần gửi" bằng "tổng byte chia tổng thời gian" trên một cửa sổ suy giảm, và chặn thời gian tối thiểu của mỗi mẫu để một lần gửi bị bộ đệm nuốt không thể tự nhận tốc độ vô hạn. Test viết trước cho thấy ước lượng cũ nhảy lên khoảng 4.000 lần giá trị thật sau mỗi lần gửi bị nuốt (zstd được chọn 0 trong 50 chunk cuối); ước lượng mới giữ trong 4 lần giá trị thật. Thông lượng (MB/s), trung bình 3 lần đo, 81/81 lượt trùng mã băm:

| Dữ liệu | Mạng (Mbps) | croc gốc | adaptive cũ (đồng hồ thô) | adaptive mới | mới / gốc | Tỉ lệ codec của bản mới (không nén / Huffman / s2 / zstd, %) |
|---|---:|---:|---:|---:|---:|---|
| Văn bản | 10 | 2,01 | 3,00 | 3,12 | 1,55× | 4–5 / 0–1 / 1–7 / 88–94 |
| Văn bản | 50 | 9,91 | 16,53 | 16,44 | 1,66× | 1 / 0–1 / 1–2 / 97 |
| Văn bản | 500 | 64,05 | 77,24 | 77,88 | 1,22× | 3–12 / 0–1 / 50–96 / 0–38 |
| Log | 10 | 1,87 | 5,63 | 5,82 | 3,12× | 1 / 0 / 14–19 / 80–85 |
| Log | 50 | 9,30 | 31,47 | 31,75 | 3,41× | 0 / 0 / 4–5 / 94–95 |
| Log | 500 | 59,48 | 96,17 | 98,49 | 1,66× | 1–4 / 0 / 72–99 / 0–24 |
| Ngẫu nhiên | 10, 50, 500 | như nhau | như nhau | như nhau | 1,00× | 97–98 không nén |

**Kết luận:**
- Bản mới **ngang bản cũ** (0,99–1,04×) và nhanh hơn croc gốc 1,22–3,41× với file dễ nén, không chậm hơn với file ngẫu nhiên. Tỉ lệ codec bây giờ khớp với mô hình chi phí: zstd ở mạng chậm (80–97%), s2 ở 500 Mbps (50–99%), không nén với dữ liệu không nén được.
- Quan trọng: lợi ích này **không còn phụ thuộc vào độ thô của đồng hồ Windows**, vì bản mới dùng đồng hồ chính xác. Nên các số liệu "adaptive" trong báo cáo chính nhiều khả năng cũng đúng trên Linux và macOS, nhưng mình **chưa chạy trên hệ điều hành khác** nên đây vẫn là suy luận.
- Bộ mô phỏng offline đổi ít (5 dòng lệch hơn 5 điểm, trong đó 2 tốt hơn và 3 kém hơn ở mạng ≥ 500 Mbps); nó coi các lần gửi bị nuốt bằng 0 nên không tái hiện được lỗi thật. Nếu muốn mô phỏng đúng thì phải cho nó mô hình hóa lệnh gửi ngắn nhưng khác 0.
- Vấn đề còn lại ở mục 1 (dữ liệu xen kẽ bị kẹt ở không nén, file nhỏ) **chưa được sửa** trong lần này.

## 5. Hạn chế của phép đo

- Mô phỏng một kết nối, nén rồi gửi nối tiếp; không có TCP thật, wifi dao động hay nhiều kết nối chia băng thông. Con số regret chỉ dùng để chọn hướng, không phải bằng chứng cho mạng thật.
- Dữ liệu văn bản và log là dữ liệu tổng hợp.
- Số CPU gồm cả khởi động, băm file và mã hóa, không chỉ nén.
- Thời gian nén trong `Profile` đo khi nén lại cùng một chunk liên tiếp (bộ nhớ đệm đã nóng), nên lạc quan như nhau cho mọi codec; chi phí gọi đồng hồ (khoảng 0,1–0,3 µs) cũng nằm trong số đo và có thể làm lệch vài phần trăm thời gian của không nén và s2.
- Dữ liệu thô: `croc-desktop/bench/results/oracle_run1.txt`, `oracle_run2.txt`, `cpu.csv`.

## Cập nhật 2026-12-02: ba việc tiếp theo

**Phần 2 (dữ liệu xen kẽ).** Bộ điều khiển mới (probe xoay vòng, làm mới định kỳ, bỏ ratio khi dữ liệu đổi) cải thiện regret trong mô phỏng và unit test, nhưng đo thật (72 lượt, hash đúng) cho kết quả 0,98–1,00× so với bản trước: không có lợi ích đo được, dữ liệu đồng nhất chậm khoảng 1–2%. Không hoàn tác vì dự án không có git history để lấy lại bản cũ an toàn; giữ nguyên và ghi nhận đây là thay đổi không có lợi ích đo được.

**Phần 3 (relay handshake).** Sửa `Comm.ReceiveEarly` trong relay. Test xác định bằng proxy bẻ khung: đỏ trước sửa, xanh sau sửa. Đo song song (4 tiến trình, file 2 MiB, 200 lượt mỗi relay): relay cũ lỗi 22/200 (11%), relay đã sửa lỗi 0/200. Đo tuần tự trước đó là 0/150 ở cả hai (không đủ áp lực để tái hiện). Bản sửa chỉ có tác dụng với relay chạy bản đã sửa; relay công cộng thì chưa.

**Kiểm tra.** Test `compress`, `comm`, `tcp` qua. `src/croc` có 4 test lỗi do môi trường (thiếu README ở thư mục gốc vendored, không có quyền symlink, file bị khóa trên Windows), không liên quan nén hay relay. `croc-desktop.exe` đã build lại. Chưa xem giao diện bằng mắt; chưa thử Linux/macOS.

## Cập nhật 2026-12-02 (tối): kỹ thuật rút ra từ tài liệu

Nguồn đã đọc: ACE (Krintz & Sucu, IEEE TPDS 2006), Dolev et al. 2016, Peñaranda et al., Sensors 24(14):4649 (2024). Bài IEEE 7536520 **không đọc được** (trang trả về rỗng). Mỗi kỹ thuật được đo thật trên cùng máy với bản trước (3 lượt mỗi ô, mọi lượt đều đúng hash); nhiễu giữa các lượt khoảng 1–2%, ở 500 Mbps lên tới ±10%.

| Kỹ thuật | Nguồn | Kết quả đo thật | Quyết định |
|---|---|---|---|
| Giãn dần chu kỳ thử nén (back-off) + kiểm tra entropy byte, thử nén ngay khi dữ liệu thôi giống ngẫu nhiên | ACE, Dolev | alt 1,06–1,11×; log 1,00–1,04×; text 0,99–1,08×; random, zip 1,00× (`bench/results/lit1.csv`) | **Giữ** |
| Mô hình chi phí pipeline `max(nén, gửi)` thay vì cộng | ACE | mô phỏng 4 luồng: chỉ khác ở 500 Mbps (+4–9%). Đo thật: log +5–6%, alt/500 +8,5%, nhưng text/500 −7%, random/50 −1,8%; random/500 +10,6% cho thấy đây chỉ là nhiễu (`lit2.csv`) | **Không bật mặc định** (cờ `Config.Pipeline` giữ ở trạng thái tắt) |
| Thêm zstd mức "better" (codec 4), chỉ dùng khi receiver xác nhận `adaptive-chunk-compression-v2` | MDPI, Dolev | log/1 Mbps 1,21×; alt/1 Mbps 1,08×; log/10, 50 +2–3%; text/10 +2%; text/50 chạy lại 5 lượt: 1,00× (lần đầu 0,88× là nhiễu) (`lit3.csv`, `lit3_text50.csv`) | **Giữ** |

Chưa làm: tính thời gian giải nén của receiver (ACE) và dự đoán tỉ lệ nén bằng hồi quy giữa các codec (ACE). Phần dự đoán bằng hồi quy cần tập dữ liệu huấn luyện riêng.

Kiểm tra: test `compress`, `comm`, `tcp`, và các test adaptive của `src/croc` qua. Còn 4 lỗi môi trường ở `src/croc` như trước, `TestWrongPassword` (tcp) thỉnh thoảng lỗi khi chạy cả bộ nhưng qua khi chạy riêng, và 2 subtest text của `TestOfficialCLIInterop` lỗi từ trước (cùng nguyên nhân với `TestTextTransfer`); gửi/nhận file với croc 11.5.4 gốc qua. `go test -race` không chạy được (máy không có gcc), nên chưa kiểm tra data race bằng công cụ.

## GUI — minh chứng trong ứng dụng (2026-12-03)

Tab **Benchmark** của croc-desktop chạy A/B ngay trong app: relay nội bộ + proxy giới hạn băng thông + hai client croc trong cùng tiến trình (croc gốc rồi adaptive), so SHA-256. Chạy chính hàm đó (`runQuickBenchmark`) ở 10 Mbps, file 8 MB, 1 lần mỗi ô:

| Dữ liệu | croc gốc | adaptive | Nhanh hơn | Byte trên dây (gốc → adaptive) | Hash |
|---|---:|---:|---:|---|---|
| text | 4,15 s (2,02 MB/s) | 2,51 s (3,34 MB/s) | 1,65× | 10,0 MB → 6,2 MB | khớp |
| log | 4,37 s (1,92 MB/s) | 1,26 s (6,66 MB/s) | 3,47× | 10,8 MB → 3,1 MB | khớp |
| random | 6,74 s (1,25 MB/s) | 6,77 s (1,24 MB/s) | 1,00× | 16,8 MB → 16,8 MB | khớp |

Byte trên dây đếm cả hai chiều qua proxy (giống `bench/run`), nên lớn hơn kích thước file. Số croc gốc khớp `table.md` (text/10: 2,02 so với 2,04 MB/s). Ảnh giao diện: `docs/images/gui-*.png` (chụp từ bản preview Vite với sự kiện giả lập cho panel truyền; số liệu trong ảnh tab Benchmark là dữ liệu thật từ `bench/results`).

## Giám sát lần truyền (Monitor) — chi phí đo được (2026-12-03)

Tab **Giám sát** ghi bộ đếm theo từng kết nối, 2 000 chunk gần nhất, mốc thời gian các bước giao thức và nhật ký quyết định của bộ điều khiển; app lấy bản tổng hợp mỗi 250 ms (không phát sự kiện theo từng chunk).

Chi phí của phần ghi (A/B trong cùng tiến trình, `Options.Monitor` bật/tắt, adaptive, file 24 MB):

| Dữ liệu | Băng thông | Số lần mỗi bên | Tắt (MB/s) | Bật (MB/s) | Chênh lệch |
|---|---:|---:|---:|---:|---:|
| text | 50 Mbps | 3 (trung bình) | 16,89 | 17,13 | +1,4% |
| log | 50 Mbps | 3 (trung bình) | 33,75 | 33,72 | −0,1% |
| random | 50 Mbps | 3 (trung bình) | 6,18 | 6,17 | −0,1% |
| text | 500 Mbps | 3 (trung bình) | 82,70 | 84,90 | +2,7% |
| log | 500 Mbps | 3 (trung bình) | 148,84 | 151,63 | +1,9% |
| random | 500 Mbps | 8 xen kẽ (trung vị), trước tối ưu | 52,09 | 50,70 | −2,7% |
| random | 500 Mbps | 8 xen kẽ (trung vị), sau khi bỏ 1 lần đọc đồng hồ/chunk | 51,91 | 51,23 | −1,3% |
| text | 500 Mbps | 8 xen kẽ (trung vị), sau tối ưu | 83,23 | 87,14 | +4,7% |

Kết luận: sau tối ưu, trường hợp xấu nhất (random 500 Mbps) chậm 1,3% theo trung vị, trong ngưỡng 2%; các ô khác dao động ± theo nhiễu (±5% ở 500 Mbps). Một lần đo 5 lượt (không xen kẽ) cho −13,8% và không lặp lại được khi đo xen kẽ, nên được coi là nhiễu.

File xuất mẫu từ một lần truyền thật trong tiến trình (dữ liệu "alt", 6 MB): `docs/samples/` (báo cáo JSON, `.log` có các dòng `controller`, trace CSV từng chunk). Ảnh: `docs/images/monitor-*.png`, `docs/images/explainer-dark.png` (chụp từ bản preview với sự kiện giả lập; số liệu bằng chứng trong trang "Cách hoạt động" là dữ liệu thật từ `bench/results`).

## Dolev 2016 — block đổi kích thước theo entropy: mô phỏng trước khi làm (2026-12-03)

Công cụ `bench/blocksim` nén từng block độc lập (như croc nén từng chunk) với kích thước 8–256 KiB, 16 MiB mỗi bộ dữ liệu; kết quả đầy đủ ở `bench/results/blocksim.txt`. Tỉ lệ = byte nén ÷ byte gốc (càng thấp càng tốt):

| Dữ liệu | Codec | 32 KiB (hiện tại) | 128 KiB | 256 KiB | 256 vs 32 KiB |
|---|---|---:|---:|---:|---:|
| text | s2 | 0,475 | 0,415 | 0,406 | −14,4% |
| text | zstd | 0,338 | 0,306 | 0,299 | −11,4% |
| log | s2 | 0,275 | 0,262 | 0,260 | −5,5% |
| log | zstd | 0,161 | 0,164 | 0,167 | +3,7% |
| alt / mixed | s2 | 0,737 | 0,708 | 0,703 | −4,6% |
| alt / mixed | zstd | 0,669 | 0,653 | 0,650 | −2,9% |
| random, zip | cả hai | 1,000 | 1,000 | 1,000 | 0% |

Cột "oracle" (mỗi đoạn 256 KiB chọn block tốt nhất sau khi biết kết quả — cận trên của mọi cách chọn block theo entropy) **trùng với cột "best cố định"**: không có đoạn nào mà block nhỏ thắng block lớn đáng kể. Vì vậy:
- **Chọn block theo entropy không thêm được lợi so với đơn giản dùng block lớn hơn** trên các bộ dữ liệu này.
- Block lớn hơn giảm 3–14% byte với text/log/alt trên link chậm, nhưng zstd chậm đi (text 94 → 73 MB/s ở 256 KiB), tăng độ trễ phản ứng của bộ điều khiển và làm thô hơn granularity của tiếp tục lần truyền dở.
- Lưu ý: bộ text/log là dữ liệu sinh tổng hợp (lặp từ/dòng), nên mức giảm trên file thật có thể khác.

Chưa thay đổi giao thức. Nếu muốn thử, hướng ít rủi ro nhất là đo thật chunk 64/128 KiB (thương lượng tính năng mới) thay vì làm block biến thiên theo entropy.

## 3. Đánh giá chế độ Tự động

Chế độ "Tự động" chọn kỹ thuật theo file và tốc độ đường truyền được đo riêng trên 39 ô: xem [auto-technique-evaluation.md](auto-technique-evaluation.md).
