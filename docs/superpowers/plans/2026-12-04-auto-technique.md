# Auto Technique ("Tự động") Implementation Plan — v2

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Nút "Tự động" chọn bộ kỹ thuật nén tối ưu cho từng lần gửi dựa trên **dữ liệu thật** (đo mẫu), **tốc độ đường truyền** (ước lượng) và **kết quả các lần gửi trước** — và chứng minh bằng đo đạc rằng nó không tệ hơn bộ cố định tốt nhất.

**Architecture:** `AnalyzeForTechnique(paths)` (1) lấy mẫu ≤ 1 MiB đầu/giữa/cuối của các file, đo entropy, tỉ lệ + tốc độ nén của S2 và zstd-best trên chính CPU này; (2) ước lượng băng thông (giới hạn upload trong Cài đặt → trung vị các lần gửi gần đây cùng relay trong kho lần chạy → chưa biết); (3) chọn bộ kỹ thuật bằng mô hình chi phí `thời gian/byte = 1/tốc_độ_nén + tỉ_lệ/băng_thông` so với gửi nguyên `1/băng_thông`; (4) hiệu chỉnh theo lịch sử nếu có ≥ 2 lần chạy so sánh được. Trả `TechniqueAdvice` kèm lý do có số liệu. UI: công tắc Tự động (mặc định bật), người dùng sửa tay thì tắt.

**Tech Stack:** Go (Wails v3), `compress.Entropy`, `github.com/klauspost/compress/{s2,zstd}`, React/TS, vitest.

**Spec:** Yêu cầu người dùng 2026-12-04/05: "bấm vào nó phải tự động chọn kỹ thuật phù hợp để tối ưu nhất có thể, đáp ứng mọi trường hợp". Căn cứ đo thực: `test-am-thanh-32mb.wav` chỉ tiết kiệm 8% nhưng "Tối ưu" 49,5 s so với "croc gốc" 24,5 s; log nén ~80% thì "Tối ưu" 24,5 s so với 41,6 s.

**Giới hạn phải nói thật:** không thể bảo đảm "tối ưu nhất mọi trường hợp" về mặt toán học. Mục tiêu kiểm chứng được (Task 6): Tự động không chậm hơn bộ cố định tốt nhất quá 5% ở ≥ 90% tổ hợp (file × băng thông) đã đo, và không bao giờ chậm hơn "croc gốc" quá 5%; chỗ nào không đạt thì ghi rõ.

## Global Constraints

- Vi.json mặc định + en.json cho mọi chữ giao diện.
- Không sửa `third_party/croc`.
- Phân tích chỉ đọc ≤ 1 MiB tổng, ≤ 200 file, ≤ 2 s; mọi lỗi → `DefaultTechnique()` + lý do; không bao giờ chặn việc gửi.
- Không gửi dữ liệu mẫu đi đâu; không ghi nội dung mẫu ra log.
- Không chọn `Pipeline` tự động (mô hình thử nghiệm) trừ khi đo chứng minh có lợi.
- Sau khi sửa code chạy `graphify update .`.

## Review Focus

- Mạng rất chậm (≈1 MB/s) và rất nhanh (LAN/localhost ≥ 100 MB/s): cùng một file phải cho hai lựa chọn khác nhau đúng chiều.
- File nhỏ (< 1 MiB) hoặc rất nhiều file nhỏ: không tốn thời gian phân tích, dùng mặc định.
- Thư mục hỗn hợp (text + ảnh + video): trọng số theo byte, không để file nhỏ nén tốt làm lệch.
- File đã nén theo đuôi (zip/mp4/jpg/7z) nhưng phần đầu trông nén được: lấy mẫu giữa/cuối.
- Băng thông chưa biết: chọn phương án ít hối tiếc nhất, không đoán liều.
- Người dùng chỉnh tay rồi chọn thêm file: không ghi đè lựa chọn tay.
- Chọn file liên tiếp nhanh: kết quả phân tích cũ về muộn không ghi đè kết quả mới.

---

### Task 1: Đo mẫu dữ liệu và tốc độ codec (backend)

**Files:**
- Create: `croc-desktop/autotech_sample.go`
- Test: `croc-desktop/autotech_sample_test.go`

**Interfaces:**
- Produces: `type dataSample struct { Bytes int64; TotalBytes int64; Files int; Entropy float64; S2Ratio, S2MBps float64; ZstdRatio, ZstdMBps float64; Truncated bool }`
- Produces: `func sampleData(paths []string, deadline time.Duration) (dataSample, error)`.

- [ ] **Step 1: Failing tests** (file tạm bằng `t.TempDir()`): text lặp 2 MiB → `S2Ratio < 0.2`; ngẫu nhiên → `Entropy ≥ 7.9`, `S2Ratio ≥ 0.97`; file 3 MiB đầu text/còn lại ngẫu nhiên → ratio tổng không giả "nén tốt" (lấy mẫu giữa/cuối); thư mục 500 file nhỏ → `Files ≤ 200`, `Bytes ≤ 1 MiB`; file rỗng/thiếu → lỗi hoặc `Bytes == 0` không panic; `deadline` quá nhỏ → `Truncated == true`; tốc độ MB/s > 0.
- [ ] **Step 2:** `go test -run TestSample ./...` — Expected: FAIL.
- [ ] **Step 3: Implement**: duyệt `filepath.WalkDir` (bỏ symlink), chia ngân sách đều theo byte, mỗi file đọc ≤ 3 đoạn 32 KiB (`ReadAt`); entropy qua `compress.Entropy`; đo `s2.Encode` và `zstd` mức tốt nhất trên ≤ 256 KiB gộp, tính MB/s bằng thời gian thật.
- [ ] **Step 4:** chạy lại — Expected: PASS. **Step 5: Commit** `feat: sample data and measure codec speed`.

### Task 2: Bộ chọn kỹ thuật bằng mô hình chi phí (hàm thuần)

**Files:**
- Create: `croc-desktop/autotech_decide.go`
- Test: `croc-desktop/autotech_decide_test.go`

**Interfaces:**
- Consumes: `dataSample` (Task 1).
- Produces: `type techniqueAdvice struct { Tech croc.Technique; Class string; Reason string; LinkMBps float64; LinkSource string; SampleRatio float64; Entropy float64 }` (JSON tag camelCase).
- Produces: `func decideTechnique(s dataSample, linkMBps float64, linkKnown bool) techniqueAdvice`.
- Class ∈ `incompressible | light | compressible | tiny | unknown`.

Quy tắc (mô hình, ngưỡng là hằng có tên):
- Tổng dữ liệu < 1 MiB hoặc mẫu rỗng → `tiny`/`unknown` → `DefaultTechnique()`.
- Entropy ≥ 7.9 hoặc `S2Ratio ≥ 0.97` → `incompressible` → `{Adaptive, EntropySkip, Backoff}`.
- Với băng thông L: thời gian/byte gửi nguyên `1/L`; S2 `1/cS + rS/L`; zstd-best `1/cZ + rZ/L`. Chọn bộ nhỏ nhất; `ZstdBest` chỉ bật khi thắng S2 ≥ 5%; nếu không codec nào thắng gửi nguyên → vẫn `{Adaptive, EntropySkip, Backoff}` (bộ điều khiển tự bỏ qua).
- `linkKnown == false`: chọn phương án có **regret tối đa nhỏ nhất** trên dải L ∈ {1, 10, 100} MB/s.

- [ ] **Step 1: Failing tests (bảng):** log (rS≈0.2, cS≈400) ở L=1 và L=100 → cả hai `compressible`, zstd bật khi rZ đủ nhỏ; WAV-giả (rS=0.92, rZ=0.90, cZ chậm) ở L=1 → không bật `ZstdBest`; random → `incompressible`; tiny → mặc định; `linkKnown=false` → chọn theo regret và `Reason` nói rõ "chưa biết băng thông"; mọi trường hợp `Reason != ""` và `Pipeline == false`.
- [ ] **Step 2:** FAIL. **Step 3: Implement.** **Step 4:** PASS. **Step 5: Commit** `feat: cost-model technique chooser`.

### Task 3: Ước lượng băng thông và học từ lịch sử

**Files:**
- Create: `croc-desktop/autotech_link.go`
- Modify: `croc-desktop/runstore.go` (chỉ thêm hàm đọc nếu cần), `croc-desktop/app.go`
- Test: `croc-desktop/autotech_link_test.go`

**Interfaces:**
- Consumes: kho lần chạy (`runStore`, `runRecord`: `Mbps`, `Status`, `TechniqueName`, `Side`, file/size), `Settings.ThrottleUpload` (`parseThrottleMbps`), `Settings.RelayAddress`.
- Produces: `func estimateLink(s Settings, runs []runRecord) (mbps float64, source string, known bool)` với source ∈ `"giới hạn upload" | "lần gửi trước" | "chưa biết"`.
- Produces: `func historyPrefers(runs []runRecord, class string, sizeBucket int64) (name string, gain float64, ok bool)` — chỉ trả `ok` khi ≥ 2 lần chạy so sánh được (cùng lớp dữ liệu, kích thước cùng bậc, cùng relay) và chênh > 10%.

- [ ] **Step 1: Failing tests:** có throttle → dùng throttle; không throttle → trung vị 5 lần gửi hoàn tất gần nhất cùng relay; kho rỗng → `known=false`; lần chạy lỗi/hủy bị bỏ; `historyPrefers` không `ok` với 1 lần chạy; `ok` khi hai kỹ thuật chênh > 10% và trả tên đúng.
- [ ] **Step 2:** FAIL. **Step 3: Implement.** **Step 4:** PASS. **Step 5: Commit** `feat: link speed estimate and history hint for auto technique`.

### Task 4: `AnalyzeForTechnique` và binding

**Files:**
- Create: `croc-desktop/autotech.go`
- Modify: `croc-desktop/frontend/src/api.ts` (kiểu `TechniqueAdvice`, stub preview, `AppStrict` không đổi), sinh lại `frontend/bindings`
- Test: `croc-desktop/autotech_test.go`, `croc-desktop/frontend/src/api.test.ts`

**Interfaces:**
- Consumes: Task 1–3.
- Produces: `func (a *App) AnalyzeForTechnique(paths []string) techniqueAdvice` (không lỗi; lỗi → mặc định + lý do); TS `export interface TechniqueAdvice { tech: Technique; class: string; reason: string; linkMBps: number; linkSource: string; sampleRatio: number; entropy: number }`.

- [ ] **Step 1: Failing tests:** `AnalyzeForTechnique` với file log tạm → `compressible`; với file ngẫu nhiên → `incompressible`; paths rỗng → mặc định; đường dẫn mất → mặc định + lý do; stub preview theo đuôi file.
- [ ] **Step 2:** FAIL. **Step 3: Implement** nối Task 1–3 (+ `historyPrefers` chỉ dùng để đổi giữa hai bộ đã hợp lệ, ghi vào `Reason`). Sinh bindings. **Step 4:** PASS (`go test`, `npx vitest run src/api.test.ts`). **Step 5: Commit** `feat: AnalyzeForTechnique binding`.

### Task 5: Giao diện "Tự động"

**Files:**
- Create: `croc-desktop/frontend/src/autotech.ts`, `croc-desktop/frontend/src/autotech.test.ts`
- Modify: `components/live/TechniquePicker.tsx`, `views/SendView.tsx`, `i18n/locales/{vi,en}.json`

**Interfaces:**
- Produces: `createAdviceLoader(fetch): (paths, apply) => void` (chỉ áp dụng kết quả của lần gọi mới nhất); `nextAuto(auto, source): boolean` (`manual`/`preset` → false, `advice` giữ nguyên).
- Props mới của `TechniquePicker`: `auto`, `onAutoChange`, `advice`.

- [ ] **Step 1: Failing tests:** bỏ kết quả cũ về muộn; sửa tay/chọn preset tắt Tự động; không có file → không gọi backend; bật lại Tự động → phân tích lại.
- [ ] **Step 2:** FAIL. **Step 3: Implement:** chip "Tự động" (mặc định bật) + dòng lý do kèm số liệu (tỉ lệ nén, băng thông, nguồn ước lượng); các ô vẫn chỉnh tay được.
- [ ] **Step 4:** `npx vitest run && npx tsc --noEmit && npx eslint src && npx prettier --check src` — Expected: PASS. **Step 5:** duyệt UI `?preview=1` (snapshot + 1 ảnh). **Step 6: Commit** `feat: auto technique chip in the Send tab`.

### Task 6: Kiểm chứng "tối ưu" bằng đo đạc

**Files:**
- Create: `croc-desktop/bench/autoeval/` (công cụ chạy so sánh), `docs/auto-technique-evaluation.md`
- Modify: `docs/oracle-regret-findings.md` (liên kết)

- [ ] **Step 1:** Với từng file trong `D:\croc-test` (log, json, go, sql, html, csv, wav, bmp, mp4, bin ngẫu nhiên, zip, nhị phân thưa) × băng thông {1, 10, 100 Mbps} qua proxy giới hạn có sẵn (`bench/`), chạy "Tối ưu", "Chỉ S2", "croc gốc", **Tự động** mỗi bộ 3 lần xen kẽ; ghi trung vị thời gian và byte trên dây.
- [ ] **Step 2:** Tính tỉ lệ tổ hợp Tự động ≤ 105% bộ cố định tốt nhất, và các ca Tự động > 105% "croc gốc". Expected: ≥ 90% và 0 ca; chỗ không đạt thì phân tích nguyên nhân và (nếu do quy tắc) chỉnh hằng số rồi chạy lại một lần.
- [ ] **Step 3:** Viết `docs/auto-technique-evaluation.md` với bảng, số lần chạy, nhiễu ±, và các ca thất bại (không giấu).
- [ ] **Step 4:** `go test ./...` (chỉ còn các lỗi nền đã biết), `graphify update .`, commit `docs: auto technique evaluation`.

---

**Ngoài phạm vi:** sửa nguyên nhân gốc vì sao bộ điều khiển thích ứng chậm trên WAV (việc riêng, nên làm sau khi Task 6 cho số liệu); tự chọn `Pipeline`; nhận biết CPU yếu trên máy nhận.
