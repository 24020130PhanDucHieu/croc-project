# UI Cleanup Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Làm giao diện croc-desktop gọn và nhất quán: mỗi vùng một hành động chính, một hệ nút/chip duy nhất, form dài được nhóm lại.

**Architecture:** Chỉ sửa `croc-desktop/frontend/src`. Trước hết gộp hai lớp CSS (`styles.css`, `mission.css`) đang cùng định nghĩa `.btn-primary`, `.segmented`, `.chips`, `.segment-active`; sau đó áp quy tắc nút/chip mới lên từng màn hình theo đợt, mỗi đợt một commit.

**Tech Stack:** React 18, TypeScript 5, Vite 5, CSS thuần (tokens.css), vitest, Playwright MCP (`?preview=1`).

**Spec:** Prompt người dùng đã duyệt (6 mục tiêu, ràng buộc, quy trình) và bản kiểm tra hiện trạng ở `docs/images/audit/` (5 màn hình đã chụp: Tổng quan, Gửi, Nhận, Cài đặt, Relay).

## Global Constraints

- Chỉ sửa `src/**`; không sửa Go, `bindings/`, `third_party/croc`.
- Không đổi chức năng hay tên hàm backend; chữ mới có ở cả `vi.json` và `en.json`.
- Bảng màu "Mission Control" hiện tại giữ nguyên (giao diện sáng và tối).
- Sau mỗi đợt: `tsc --noEmit`, `eslint src`, `prettier --check src`, `vitest run` (118 test xanh) và xem lại bằng Playwright `?preview=1` (`browser_snapshot`, tối đa 1 ảnh mỗi màn hình).
- Không chạy `vitest`/build khi `TestAutoEval` còn chạy nền.
- Vùng bấm ≥ 32×32 px, `aria-label` cho nút chỉ có icon, tương phản chữ ≥ 4.5:1, cửa sổ ≥ 900 px.

## Review Focus

- Nút `disabled` (Gửi, Nhận) vẫn phải đọc được là nút và có lý do vì sao tắt.
- Thanh hành động cố định (sticky) không che nội dung cuối trang ở cửa sổ thấp (760 px).
- Gộp CSS không làm đổi giao diện sáng/tối ở màn hình chưa sửa (Giám sát, Lịch sử, Benchmark, Nhật ký, Cách hoạt động).
- Form Cài đặt sau khi nhóm vẫn lưu đủ mọi trường (kể cả trường nằm trong nhóm thu gọn).
- Chữ "Browse..." và các chữ tiếng Anh lẫn trong giao diện tiếng Việt.

## Vấn đề đã thấy (5/10 màn hình)

1. Hai file CSS định nghĩa trùng `.btn-primary`, `.segmented`, `.chips`, `.segment-active`.
2. Nút hành động chính kéo giãn hết chiều ngang ở mọi màn hình (Gửi file, Nhận, Bật relay, Lưu cài đặt, Kết nối tailnet); khi `disabled` trông như ô nhập.
3. Gửi: nút "Gửi file" nằm cuối trang sau ~1100 px; có hai nút nổi bật ("Chạy so sánh" và "Gửi file"); danh sách 5 kỹ thuật chiếm ~330 px; khối "So sánh" (tính năng nâng cao) nằm ngay trong luồng chính.
4. Nhận: "Lưu mã" mồ côi dưới ô nhập; câu hướng dẫn QR chèn nút giữa câu; ba cỡ nút trong cùng một hàng.
5. Cài đặt: 15 trường trong một lưới phẳng không nhóm, có ô trống lệch cột; "Browse..." bằng tiếng Anh; nút lưu không cố định.
6. Relay: hai tính năng khác nhau (chạy relay riêng, Tailnet) xếp chồng cùng trọng lượng.
7. Chip có ba kiểu (chip preset chữ mono nhỏ, chip so sánh có dấu ✓, badge trạng thái); nhãn mono viết hoa dùng ở mọi nơi nên rối chữ.

---

### Task 1: Gộp CSS và chuẩn hoá nút, chip

**Files:**
- Modify: `src/styles.css`, `src/mission.css`, `src/tokens.css` (nếu cần token mới)
- Test: `src/buttons.test.ts` (đọc CSS, kiểm tra không còn selector trùng)

**Interfaces:**
- Produces: lớp `btn` + `btn-primary|btn-secondary|btn-ghost|btn-danger`, cỡ `btn-sm`; `btn-block` chỉ dùng trong form; một kiểu `chip` (+ `chip-on`) dùng chung cho preset, so sánh và lọc; badge trạng thái tách riêng `badge`.

- [ ] **Step 1:** Viết test `buttons.test.ts`: không selector `.btn-primary`, `.segmented`, `.chips`, `.segment-active` xuất hiện ở cả hai file CSS. Chạy, Expected: FAIL.
- [ ] **Step 2:** Gộp phần trùng vào `styles.css`, để `mission.css` chỉ giữ phần chỉ nó có; thêm `btn-secondary`; chip một kiểu. Chạy test, Expected: PASS.
- [ ] **Step 3:** Chụp lại 10 màn hình, so với `docs/images/audit/`, không màn hình nào đổi ngoài ý muốn. Commit `refactor: merge duplicate button and chip css`.

### Task 2: Thanh hành động (`ActionBar`) và nút chính không kéo giãn

**Files:**
- Create: `src/components/ActionBar.tsx`
- Modify: `src/views/SendView.tsx`, `ReceiveView.tsx`, `RelayView.tsx`, `SettingsView.tsx`, `src/styles.css`
- Test: `src/components/ActionBar.test.tsx`

**Interfaces:**
- Produces: `<ActionBar primary={ReactNode} secondary?={ReactNode} hint?={string}>`: nút chính bên phải, nút phụ bên trái, dòng `hint` giải thích khi nút chính `disabled`; cố định ở đáy vùng cuộn.

- [ ] **Step 1:** Test: render có `hint` khi `primary` disabled; nút chính đứng sau nút phụ trong thứ tự Tab.
- [ ] **Step 2:** Cài `ActionBar`, dùng ở bốn màn hình thay cho nút kéo giãn; thêm i18n `action.needFiles`, `action.needCode` (vi/en).
- [ ] **Step 3:** Kiểm tra ở cao 760 px: không che nội dung. Commit `feat: action bar for primary actions`.

### Task 3: Gửi và Nhận

**Files:**
- Modify: `src/views/SendView.tsx`, `src/components/live/TechniquePicker.tsx`, `ComparePanel*.tsx`, `src/views/ReceiveView.tsx`, `src/styles.css`, `src/i18n/locales/{vi,en}.json`

- [ ] **Step 1:** Gửi: dropzone → thanh kỹ thuật gọn (chip + một dòng lý do, 5 ô tích thu gọn trong "Tuỳ chỉnh") → khối "So sánh" thu gọn mặc định; "Chạy so sánh" dùng `btn-secondary` để chỉ còn một nút chính.
- [ ] **Step 2:** Nhận: đưa "Lưu mã" vào cùng hàng với ô mã; hàng QR thành hai nút cùng cỡ dưới nhãn; "Chọn..." cùng cỡ với nút khác.
- [ ] **Step 3:** Chạy bốn lệnh kiểm tra và Playwright. Commit `feat: calmer Send and Receive layout`.

### Task 4: Cài đặt và Relay

**Files:**
- Modify: `src/views/SettingsView.tsx`, `src/views/RelayView.tsx`, `src/components/relay/TailnetPanel.tsx`, `src/styles.css`, `src/i18n/locales/{vi,en}.json`

- [ ] **Step 1:** Cài đặt: nhóm "Kết nối" (relay, mật khẩu, proxy, địa chỉ người gửi), "Truyền" (loại trừ, giới hạn, nén, ghi đè, curve, hash), "Giao diện" (theme, ngôn ngữ); nhóm hiếm dùng thu gọn; "Browse..." → khoá i18n; lưu vào `ActionBar`.
- [ ] **Step 2:** Test: lưu vẫn gửi đủ mọi trường kể cả khi nhóm đang thu gọn (kiểm hàm dựng payload).
- [ ] **Step 3:** Relay: hai mục "Chạy relay trên máy này" và "Tailnet" có tiêu đề cùng cấp, trạng thái ở đầu mỗi mục. Commit `feat: grouped settings and relay sections`.

### Task 5: Kiểm tra và dọn năm màn hình còn lại

**Files:**
- Modify: `src/views/MonitorView.tsx`, `HistoryView.tsx`, `BenchmarkView.tsx`, `LogsView.tsx`, `ExplainerView.tsx` (chỉ sau khi chụp và liệt kê vấn đề cụ thể)

- [ ] **Step 1:** Vấn đề đã ghi ở `docs/ui-audit.md`. Giám sát: gộp "Xuất file" và "Xuất dữ liệu" thành một mục, tách nút "Xóa tất cả" khỏi hàng nút xuất và thêm xác nhận, bảng không bị cắt cột, gộp các thẻ trống thành một trạng thái "chưa có dữ liệu". Cách hoạt động: thu gọn mỗi thẻ, bảng "Tham số" không xuống dòng lung tung, bỏ huy hiệu và liên kết lặp. Nhật ký: trạng thái trống có khung; "Info+/Warn+" đổi sang chữ dễ hiểu. Chung: một định dạng ngày cho mọi nơi. Áp quy tắc nút/chip mới.
- [ ] **Step 2:** Chạy bốn lệnh kiểm tra, Playwright cả giao diện sáng/tối. Commit `refactor: apply button rules to remaining views`; sau đó `graphify update .`.
