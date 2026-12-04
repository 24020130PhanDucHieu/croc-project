# Embedded Tailnet (tsnet) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Người dùng dán một auth key rồi bấm "Kết nối Tailnet" trong app; app tự tham gia tailnet (không cần cài Tailscale) để gửi/nhận file và host relay giữa các máy khác mạng.

**Architecture:** Dùng thư viện `tailscale.com/tsnet` chạy trong tiến trình app. Phía client: một SOCKS5 server cục bộ (chỉ loopback, cổng ngẫu nhiên) dial qua `tsnet.Server.Dial`; khi tailnet bật và địa chỉ relay là IP `100.64.0.0/10` hoặc tên `*.ts.net`, transfer dùng `comm.WithProxy(ctx, "127.0.0.1:<port>", "")` có sẵn của croc, nên **không sửa `third_party/croc`**. Phía relay: bộ chuyển tiếp lắng nghe các cổng relay trên tailnet (`tsnet.Server.Listen`) rồi chuyển về relay cục bộ `127.0.0.1:<cổng>`.

**Tech Stack:** Go 1.27.1, `tailscale.com/tsnet`, Wails v3, React/TS, vitest.

**Spec:** Yêu cầu người dùng 2026-12-04: "thêm nút trong ứng dụng, bấm là vào chung một tailscale", đã chốt làm bằng tsnet vì là bài tập cuối kỳ.

## Global Constraints

- Mọi chữ giao diện có vi.json (mặc định) và en.json.
- Auth key là bí mật: ô nhập kiểu password, không ghi vào settings/log/history/nhật ký/trace/bản xuất; chỉ lưu **thư mục trạng thái tsnet** (`<configdir>/tailnet/`) để lần sau tự vào lại không cần key.
- SOCKS5 server chỉ bind `127.0.0.1`, cổng ngẫu nhiên, chỉ lệnh CONNECT, không xác thực (loopback); từ chối mọi đích ngoài tailnet (IP `100.64.0.0/10`, `fd7a:115c:a1e0::/48`, hậu tố `.ts.net`).
- Không ghi đè ô Socks5/HTTP proxy mà người dùng tự đặt: định tuyến tailnet chỉ áp dụng khi đích relay thuộc tailnet.
- Không sửa `third_party/croc`. Sau khi sửa code chạy `graphify update .`.
- Ổ C: còn ~7,7 GB (97% đầy): chạy `go clean -cache` trước khi build; dừng lại báo nếu build lỗi vì hết chỗ.

## Review Focus

- Auth key hết hạn/đã dùng/sai: thông báo rõ bằng tiếng Việt, app vẫn chạy bình thường không tailnet.
- Mất mạng giữa chừng hoặc tắt tailnet khi đang truyền: lỗi gọn, không treo, không rò goroutine/cổng.
- Người dùng có proxy riêng + relay tailnet: proxy riêng không bị ghi đè khi đích không thuộc tailnet.
- Tắt app rồi mở lại: tự nối lại từ thư mục trạng thái, không cần dán key lần nữa.
- Auth key không xuất hiện trong nhật ký, file lỗi, hoặc bản xuất.

---

### Task 0: Spike kiểm tra khả thi (cổng quyết định)

**Files:** `croc-desktop/go.mod`, `go.sum` (tạm thời).

- [ ] **Step 1:** `go clean -cache` rồi `go get tailscale.com/tsnet@latest` trong `croc-desktop`; ghi dung lượng ổ trống trước và sau.
- [ ] **Step 2:** Viết `tailnet_spike_test.go` (`//go:build spike`) tạo `tsnet.Server{Hostname:"croc-spike", Dir: t.TempDir(), AuthKey: os.Getenv("TS_AUTHKEY")}`, `Up`, in IP; bỏ qua nếu không có `TS_AUTHKEY`.
- [ ] **Step 3:** `go build ./...` và đo kích thước `croc-desktop.exe` trước/sau.
- [ ] **Expected / cổng:** build thành công, ổ trống còn ≥ 3 GB, exe tăng ≤ ~40 MB. Nếu không đạt: DỪNG, báo người dùng và chuyển Plan B (nút chạy `tailscale up --authkey` với Tailscale cài sẵn). Không đi tiếp Task 1.
- [ ] **Step 4:** Gỡ file spike; commit chỉ khi giữ dependency (`chore: add tailscale tsnet dependency`).

### Task 1: SOCKS5 cục bộ chỉ cho đích tailnet

**Files:**
- Create: `croc-desktop/socks5.go`
- Test: `croc-desktop/socks5_test.go`

**Interfaces:**
- Produces: `type dialFunc func(ctx context.Context, network, addr string) (net.Conn, error)`; `func startSocks5(dial dialFunc) (addr string, stop func(), err error)`; `func isTailnetAddr(host string) bool`.

- [ ] **Step 1: Failing tests:** `TestSocks5ConnectRelaysBytes` (dialer giả trả `net.Pipe`; client SOCKS5 viết tay gửi CONNECT tới `100.64.0.5:9009`, echo hai chiều đúng byte); `TestSocks5RejectsNonTailnet` (đích `8.8.8.8:53` bị từ chối, dialer không được gọi); `TestSocks5LoopbackOnly` (addr bắt đầu `127.0.0.1:`); `TestIsTailnetAddr` (`100.64.0.1`, `100.127.255.255`, `fd7a:115c:a1e0::1`, `x.ts.net` đúng; `100.128.0.1`, `192.168.1.1`, `example.com` sai); `TestSocks5StopClosesConns` (stop() đóng listener và kết nối đang chạy).
- [ ] **Step 2:** `go test -run "Socks5|IsTailnet" ./...` — Expected: FAIL.
- [ ] **Step 3: Implement** theo RFC 1928 tối thiểu: phương thức "không xác thực", chỉ CONNECT, kiểu địa chỉ IPv4/IPv6/domain; sao chép hai chiều bằng `io.Copy` với đóng nửa-kết-nối.
- [ ] **Step 4:** chạy lại — Expected: PASS.
- [ ] **Step 5: Commit** `feat: loopback socks5 proxy limited to tailnet destinations`.

### Task 2: Quản lý nút tailnet (tsnet) và bộ chuyển tiếp relay

**Files:**
- Create: `croc-desktop/tailnet.go`
- Test: `croc-desktop/tailnet_test.go`

**Interfaces:**
- Consumes: `startSocks5`, `isTailnetAddr` (Task 1).
- Produces:
  - `type tailnetNode interface { Up(ctx context.Context) error; Dial dialFunc; Listen(network, addr string) (net.Listener, error); IPs() []string; Close() error }` (bọc `tsnet.Server`, để test dùng bản giả).
  - `type tailnetState struct { State string "json:state"; IP string "json:ip"; Hostname string "json:hostname"; Error string "json:error" }` (State ∈ `off|connecting|online|error`).
  - `type tailnetManager` với `connect(authKey, hostname string) error`, `disconnect()`, `state() tailnetState`, `socksAddr() string`, `forwardRelay(ports []string) (stop func(), err error)`, `routeFor(relayAddr string) (socks5 string)` (trả `""` nếu đích không thuộc tailnet hoặc chưa online).

- [ ] **Step 1: Failing tests** (với `tailnetNode` giả): `TestConnectGoesOnline` (state chuyển `connecting` → `online`, có IP); `TestConnectErrorIsReadable` (Up trả lỗi key hết hạn → state `error`, `Error` là tiếng Việt, **không chứa auth key**); `TestAuthKeyNeverStored` (dò toàn bộ `state()` và log buffer không có chuỗi key); `TestRouteForOnlyTailnetTargets`; `TestForwardRelayProxiesBytes` (kết nối vào listener giả của tailnet đến được máy chủ TCP cục bộ thật); `TestDisconnectIsIdempotentAndStopsForwarders`; `TestReconnectFromSavedDirNeedsNoKey` (có state dir, authKey rỗng → vẫn gọi Up).
- [ ] **Step 2:** `go test -run "Tailnet|Connect|Forward|Route" ./...` — Expected: FAIL.
- [ ] **Step 3: Implement** quản lý vòng đời với mutex, bảo vệ chạy lại; adapter thật dùng `tsnet.Server{Dir: <configdir>/tailnet, Hostname, AuthKey, Ephemeral: false}`; lỗi tsnet dịch sang tiếng Việt (key sai/hết hạn, không tới được máy điều khiển, hết thời gian chờ 30 s).
- [ ] **Step 4:** chạy lại — Expected: PASS.
- [ ] **Step 5: Commit** `feat: embedded tailnet node with relay forwarder`.

### Task 3: Nối vào App, transfer và relay

**Files:**
- Modify: `croc-desktop/app.go` (`NewApp`, `StartRelay`, `StopRelay`, `ServiceShutdown`, `startSend`, `StartReceive`), `croc-desktop/settings.go` (chọn proxy theo đích), `croc-desktop/relay.go` nếu cần móc forwarder.
- Test: `croc-desktop/tailnet_app_test.go`

**Interfaces:**
- Consumes: `tailnetManager` (Task 2).
- Produces (Wails, gọi từ frontend): `TailnetConnect(authKey string, hostname string) error`, `TailnetDisconnect()`, `GetTailnetState() tailnetState`.
- Produces: `func proxyFor(s Settings, relayAddr, tailnetSocks string) (socks5, http string)` — dùng SOCKS tailnet nếu đích thuộc tailnet, nếu không dùng proxy người dùng đặt.

- [ ] **Step 1: Failing tests:** `TestProxyForTailnetRelay` (relay `100.64.0.5:9009` + tailnet online → socks5 là địa chỉ cục bộ); `TestProxyForKeepsUserProxy` (relay công khai + người dùng có Socks5 → giữ nguyên Socks5 của người dùng); `TestStartRelayAlsoForwardsOnTailnet` (relay bật khi tailnet online → forwarder được tạo, `StopRelay` dọn); `TestShutdownDisconnectsTailnet`; `TestTailnetConnectIsLogged` (nhật ký ghi sự kiện nhưng không ghi key).
- [ ] **Step 2:** chạy — Expected: FAIL.
- [ ] **Step 3: Implement**: `startSend/StartReceive` đọc relay hiện tại từ settings rồi gọi `proxyFor` thay cho `withProxySettings(ctx, a.settings)` trực tiếp (giữ hành vi cũ khi tailnet off); `StartRelay` gọi `forwardRelay` khi tailnet online.
- [ ] **Step 4:** `go test ./...` — Expected: PASS ngoài các lỗi nền đã biết (TestTextTransfer, TestHistoryAndLogsClear, TestTextLimitBoundaryAndCleanup, TestBuildHistoryItem, TestV11OverwritePrompts).
- [ ] **Step 5:** `wails3 generate bindings -ts -d frontend/bindings`.
- [ ] **Step 6: Commit** `feat: route transfers and relay through the embedded tailnet`.

### Task 4: Giao diện trong tab Relay

**Files:**
- Create: `croc-desktop/frontend/src/components/relay/TailnetPanel.tsx`, `croc-desktop/frontend/src/tailnet.ts`
- Modify: `croc-desktop/frontend/src/views/RelayView.tsx`, `frontend/src/api.ts` (kiểu `TailnetState`, stub `?preview=1`, `AppStrict`), `frontend/src/i18n/{vi,en}.json`
- Test: `croc-desktop/frontend/src/tailnet.test.ts`

**Interfaces:**
- Consumes: `TailnetConnect`, `TailnetDisconnect`, `GetTailnetState` (Task 3).
- Produces: `export function relayAddressFor(state: TailnetState, port = 9009): string | null` (địa chỉ `IP:9009` để chép sang máy kia); `export function stateLabelKey(s: TailnetState["state"]): string`.

- [ ] **Step 1: Failing tests** `tailnet.test.ts`: `relayAddressFor` trả `100.64.0.5:9009` khi online, `null` khi off; `stateLabelKey` trả khóa i18n đúng cho 4 trạng thái; auth key không được lưu vào localStorage (kiểm bằng hàm `saveDraft` không nhận key).
- [ ] **Step 2:** `npx vitest run src/tailnet.test.ts` — Expected: FAIL.
- [ ] **Step 3: Implement** panel: ô password cho auth key + tên máy, nút Kết nối/Ngắt, đèn trạng thái, IP tailnet kèm nút "Sao chép địa chỉ relay", ghi chú cách tạo key (Tailscale Admin → Settings → Keys, nên chọn reusable + ephemeral + hết hạn, gắn tag); ô key xóa sạch sau khi kết nối.
- [ ] **Step 4:** `npx vitest run && npx tsc --noEmit && npx eslint src && npx prettier --check src` — Expected: PASS.
- [ ] **Step 5:** Duyệt UI qua `?preview=1` (snapshot, 1 ảnh).
- [ ] **Step 6: Commit** `feat: tailnet panel in the relay tab`.

### Task 5: Kiểm chứng thật hai máy và tài liệu

**Files:** `README.md`, `release/HUONG-DAN.txt`, `croc-desktop/scripts/portable/HUONG-DAN.txt`, `docs/oracle-regret-findings.md` (nếu có số đo).

- [ ] **Step 1 (thủ công, cần người dùng):** tạo auth key trên Tailscale admin; máy A: Kết nối Tailnet, bật Relay, chép `IP:9009`; máy B: Kết nối Tailnet bằng key, đặt relay là `IP:9009`; gửi `test-log-50mb.log` A→B và B→A. Expected: truyền xong, SHA-256 khớp, tab Giám sát hiển thị bình thường.
- [ ] **Step 2:** thử auth key sai/hết hạn: thông báo tiếng Việt, app vẫn gửi được qua relay công khai.
- [ ] **Step 3:** viết hướng dẫn ngắn (tạo key, kết nối, đặt relay, cách thu hồi key), ghi rõ giới hạn (cần relay chạy trên máy A đang mở, key phải thu hồi sau đồ án).
- [ ] **Step 4:** `graphify update .`, build lại và `scripts/make-portable.ps1` nếu người dùng muốn cập nhật `release/`; commit `docs: embedded tailnet guide`.

---

**Ngoài phạm vi:** failover relay dự phòng; Linux/macOS; ACL tự động; kiểm chứng trên Tailscale ở quy mô nhiều người.
