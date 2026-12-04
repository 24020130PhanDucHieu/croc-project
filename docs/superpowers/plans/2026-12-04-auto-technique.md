# Auto Technique ("Tự động") Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Khi người dùng chọn file, app tự phân tích mẫu dữ liệu và tự tích bộ kỹ thuật nén phù hợp (kèm lý do hiển thị), người dùng vẫn chỉnh tay được.

**Architecture:** Backend thêm `AnalyzeForTechnique(paths)` đọc một mẫu nhỏ (đầu/giữa/cuối của vài file), đo entropy và tỉ lệ nén S2 nhanh, phân loại rồi trả `TechniqueAdvice{Tech, Class, Reason, SampleRatio, Entropy}`. Frontend `TechniquePicker` có công tắc "Tự động" (mặc định bật): khi danh sách file đổi thì gọi backend và áp dụng khuyến nghị; người dùng đổi tay hoặc chọn preset thì tắt Tự động.

**Tech Stack:** Go (Wails v3 binding), `github.com/schollz/croc/v11/src/compress` (`Entropy`), `github.com/klauspost/compress/s2` (đã có trong go.mod, thành direct), React/TS, vitest, i18n en/vi.

**Spec:** Yêu cầu của người dùng 2026-12-04: "bộ điều khiển phải tự chọn được ô tích thích hợp cho từng file, tự nhận diện loại nào phù hợp rồi tự động tích". Căn cứ đo thực tế: `test-am-thanh-32mb.wav` chỉ tiết kiệm 8% nhưng "Tối ưu" 49,5 s so với croc gốc 24,5 s (zstd mạnh gần như không có lợi); log/JSON nén >80% rất lợi.

## Global Constraints

- Mọi chữ hiển thị tiếng Việt mặc định (vi.json), có en.json tương ứng.
- Không sửa `third_party/croc` (chỉ gọi `compress.Entropy` đã export).
- Việc phân tích chỉ đọc ≤ 1 MiB tổng và ≤ 2 s; không bao giờ chặn việc gửi (lỗi → trả `DefaultTechnique` + lý do "không phân tích được").
- Không đọc nội dung ngoài mẫu; không gửi dữ liệu mẫu đi đâu.
- Sau khi sửa code chạy `graphify update .`.

## Review Focus

- Folder rất lớn / nhiều file nhỏ: phải giới hạn số file duyệt (≤ 200) và byte đọc, không treo UI.
- File rỗng, file không đọc được, symlink hỏng, đường dẫn đã bị xóa giữa lúc chọn: trả mặc định + lý do, không lỗi.
- File đã nén sẵn nhưng có phần đầu nén được (zip/mp4 có header text): lấy mẫu cả giữa và cuối, không chỉ đầu.
- Người dùng đã chỉnh tay rồi chọn thêm file: không được ghi đè lựa chọn tay.
- Chọn file liên tiếp nhanh: kết quả cũ về muộn không được ghi đè kết quả mới (race).

---

### Task 1: Bộ phân tích và quy tắc chọn kỹ thuật (backend)

**Files:**
- Create: `croc-desktop/autotech.go`
- Test: `croc-desktop/autotech_test.go`

**Interfaces:**
- Produces: `type techniqueAdvice struct { Tech croc.Technique "json:tech"; Class string "json:class"; Reason string "json:reason"; SampleRatio float64 "json:sampleRatio"; Entropy float64 "json:entropy"; Sampled int64 "json:sampledBytes" }`
- Produces: `func adviseTechnique(paths []string) techniqueAdvice` (thuần, test được) và `func (a *App) AnalyzeForTechnique(paths []string) techniqueAdvice`.
- Class ∈ `"incompressible" | "light" | "compressible" | "unknown"`.

Quy tắc (ngưỡng là hằng có tên, đặt đầu file):
- `incompressible`: entropy trung bình ≥ 7.9 hoặc tỉ lệ S2 ≥ 0.97 → `{Adaptive, EntropySkip, Backoff}` (bỏ ZstdBest: không lợi, tốn CPU).
- `light`: tỉ lệ S2 trong [0.7, 0.97) (như WAV tiết kiệm ~8%) → `{Adaptive, EntropySkip, Backoff}` không ZstdBest (tương đương preset "Chỉ S2").
- `compressible`: tỉ lệ S2 < 0.7 → `DefaultTechnique()` (đủ bốn kỹ thuật).
- `unknown` (không đọc được / rỗng) → `DefaultTechnique()`.
- Pipeline luôn tắt (mô hình thử nghiệm).

- [ ] **Step 1: Write the failing tests** trong `autotech_test.go` (tạo file tạm bằng `t.TempDir()`):
  - `TestAdviseCompressibleText`: 2 MiB text lặp → Class `compressible`, `Tech.ZstdBest == true`.
  - `TestAdviseRandomIsIncompressible`: 2 MiB `crypto/rand` → `incompressible`, `ZstdBest == false`, `EntropySkip == true`.
  - `TestAdviseLightMixed`: dữ liệu nén được ~10% (nửa ngẫu nhiên nửa lặp thưa, hạt giống cố định) → `light`, `ZstdBest == false`, `Adaptive == true`.
  - `TestAdviseSamplesMiddleAndTail`: file 3 MiB, 1 MiB đầu là text lặp, phần còn lại ngẫu nhiên → KHÔNG được phân loại `compressible` (phải lấy mẫu giữa/cuối).
  - `TestAdviseEmptyAndMissing`: file rỗng và đường dẫn không tồn tại → `unknown`, `Tech == croc.DefaultTechnique()`, `Reason != ""`.
  - `TestAdviseFolderCap`: thư mục 500 file nhỏ → không quá 200 file được đọc, tổng mẫu ≤ 1 MiB.
- [ ] **Step 2: Run** `go test -run TestAdvise ./... ` trong `croc-desktop` — Expected: FAIL (`adviseTechnique` chưa có).
- [ ] **Step 3: Implement** `adviseTechnique`: duyệt `filepath.WalkDir` (≤ 200 file thường, bỏ qua symlink), chia ngân sách ≤ 1 MiB đều cho các file, mỗi file đọc tối đa 3 đoạn 32 KiB ở đầu/giữa/cuối (`ReadAt`), tính `compress.Entropy` và tỉ lệ `len(s2.Encode(nil, chunk))/len(chunk)` trung bình có trọng số theo byte; đặt deadline 2 s bằng `time.Now()`. `Reason` là câu tiếng Việt, ví dụ `"Dữ liệu nén tốt (còn ~20%): bật đủ kỹ thuật."`.
- [ ] **Step 4: Run** `go test -run TestAdvise ./...` — Expected: PASS.
- [ ] **Step 5: Commit** `feat: analyse sample data to advise compression techniques`.

### Task 2: Binding và API frontend

**Files:**
- Modify: `croc-desktop/frontend/src/api.ts` (kiểu `TechniqueAdvice`, stub `?preview=1`, `AppStrict`)
- Regenerate: `wails3 generate bindings -ts -d frontend/bindings` (`frontend/bindings/croc-desktop/app.ts`)
- Test: `croc-desktop/frontend/src/api.test.ts`

**Interfaces:**
- Consumes: `App.AnalyzeForTechnique(paths: string[]): Promise<TechniqueAdvice>` (Task 1).
- Produces: `export interface TechniqueAdvice { tech: Technique; class: "incompressible"|"light"|"compressible"|"unknown"; reason: string; sampleRatio: number; entropy: number; sampledBytes: number }`.

- [ ] **Step 1: Failing test** `api.test.ts`: trong chế độ preview, `Backend.AnalyzeForTechnique(["x.log"])` trả khuyến nghị `compressible` (đuôi `.log/.json/.csv/.txt`), `incompressible` cho `.zip/.mp4/.jpg`, `light` cho `.wav/.bmp`.
- [ ] **Step 2: Run** `npx vitest run src/api.test.ts` — Expected: FAIL.
- [ ] **Step 3: Implement** kiểu và stub trong `api.ts`; chạy generate bindings.
- [ ] **Step 4: Run** `npx vitest run src/api.test.ts` — Expected: PASS.
- [ ] **Step 5: Commit** `feat: expose AnalyzeForTechnique to the frontend`.

### Task 3: Giao diện "Tự động" trong TechniquePicker và SendView

**Files:**
- Create: `croc-desktop/frontend/src/autotech.ts` (hàm thuần `applyAdvice`, kiểm tra thứ tự yêu cầu)
- Modify: `croc-desktop/frontend/src/components/live/TechniquePicker.tsx`, `croc-desktop/frontend/src/views/SendView.tsx`, `frontend/src/i18n/en.json`, `frontend/src/i18n/vi.json`, `frontend/src/styles` (class cho dòng lý do nếu cần)
- Test: `croc-desktop/frontend/src/autotech.test.ts`

**Interfaces:**
- Consumes: `TechniqueAdvice` (Task 2).
- Produces: `TechniquePicker` nhận thêm props `auto: boolean`, `onAutoChange(b: boolean)`, `advice: TechniqueAdvice | null`; `SendView` giữ `auto` (mặc định `true`) và `advice`.
- Produces: `export function createAdviceLoader(fetch: (paths: string[]) => Promise<TechniqueAdvice>): (paths: string[], apply: (a: TechniqueAdvice) => void) => void` — chỉ áp dụng kết quả của lời gọi mới nhất.

- [ ] **Step 1: Failing tests** `autotech.test.ts`:
  - `drops stale results`: gọi loader với paths A (trả chậm) rồi B (trả nhanh) → `apply` chỉ được gọi với kết quả của B.
  - `manual change turns auto off`: hàm `nextAuto(auto, source)` trả `false` khi `source` là `"manual"` hoặc `"preset"`, giữ nguyên khi `"advice"`.
  - `no paths clears advice`: paths rỗng → không gọi backend.
- [ ] **Step 2: Run** `npx vitest run src/autotech.test.ts` — Expected: FAIL.
- [ ] **Step 3: Implement** `autotech.ts`; trong `SendView` gọi loader khi `paths` đổi và `auto` bật, `setTech(advice.tech)` rồi hiển thị; `TechniquePicker` thêm chip "Tự động" (trạng thái bật/tắt) cùng dòng `advice.reason` và nhãn loại dữ liệu; đổi checkbox hoặc chọn preset thì gọi `onAutoChange(false)`; bật lại Tự động thì phân tích lại ngay. Thêm khóa i18n `tech.auto`, `tech.auto.hint`, `tech.auto.analyzing`, `tech.class.*`.
- [ ] **Step 4: Run** `npx vitest run && npx tsc --noEmit && npx eslint src && npx prettier --check src` — Expected: tất cả PASS.
- [ ] **Step 5: Duyệt UI** bằng Playwright (`?preview=1`): chọn file `.log` thấy bật đủ 4 ô + lý do; chọn `.zip` thấy tắt zstd mạnh; sửa tay thì chip Tự động tắt. Dùng `browser_snapshot`, chụp ảnh 1 lần.
- [ ] **Step 6: Commit** `feat: auto-pick compression techniques per file in Send tab`.

### Task 4: Kiểm chứng trên file thật và tài liệu

**Files:**
- Modify: `README.md` (một đoạn ngắn về chế độ Tự động), `docs/oracle-regret-findings.md` (mục ghi nhận số đo WAV: 49,5 s vs 24,5 s, tiết kiệm 8%)
- Run: `go test ./...` trong `croc-desktop`

- [ ] **Step 1:** Chạy `adviseTechnique` (qua test nhỏ hoặc `go run`) lên các file trong `D:\croc-test` và ghi bảng kết quả vào doc: kỳ vọng `.log/.json/.go/.sql/.html/.bin thưa` → compressible; `.wav/.bmp/.csv` → light hoặc compressible theo số đo; `.zip/.mp4/video .bin` → incompressible.
- [ ] **Step 2:** Chạy `go test ./...` — Expected: chỉ còn các lỗi nền đã biết (TestTextTransfer, TestHistoryAndLogsClear, TestTextLimitBoundaryAndCleanup, TestBuildHistoryItem, TestV11OverwritePrompts).
- [ ] **Step 3:** `graphify update .`, build `wails3 build` rồi chạy `scripts/make-portable.ps1` nếu người dùng muốn cập nhật `release/`.
- [ ] **Step 4: Commit** `docs: record auto technique results`.

---

**Không nằm trong kế hoạch (cần quyết định riêng):** nguyên nhân gốc vì sao "Tối ưu" chậm gấp đôi trên WAV (nghi mô hình chi phí chọn zstd-best chưa đúng, hoặc nhiễu relay). Tự động chỉ tránh được trường hợp đó bằng cách tắt zstd mạnh cho dữ liệu "light"; chưa sửa gốc bộ điều khiển.
