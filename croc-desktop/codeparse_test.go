package main

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/schollz/croc/v11/src/croc"
)

func TestNormalizeCodeInput(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"bare code", "4523-ivan-twist-order", "4523-ivan-twist-order"},
		{"bare code with spaces", "  4523-ivan-twist-order \n", "4523-ivan-twist-order"},
		{"custom single-word code", "secret1", "secret1"},
		{"linux hint", `CROC_SECRET="4523-ivan-twist-order" croc`, "4523-ivan-twist-order"},
		{"linux hint unquoted", `CROC_SECRET=4523-ivan-twist-order croc`, "4523-ivan-twist-order"},
		{"windows hint", "croc 4523-ivan-twist-order", "4523-ivan-twist-order"},
		{"command with flags", "croc --relay croc.example.com:9009 4523-ivan-twist-order", "4523-ivan-twist-order"},
		{"share link", "https://getcroc.com/?code=4523-ivan-twist-order&relay=croc.schollz.com:9009", "4523-ivan-twist-order"},
		{"share link path style ignored", "https://example.com/download", ""},
		{"empty", "   ", ""},
		{"two bare words", "hello world", ""},
		{"link without code", "https://example.com/?foo=bar", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := normalizeCodeInput(c.input)
			if c.want == "" {
				if err == nil {
					t.Fatalf("expected an error, got code %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != c.want {
				t.Fatalf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestFriendlyTransferError(t *testing.T) {
	cases := []struct{ in, want string }{
		{"password mismatch", "The relay rejected the connection (password mismatch) — check the relay password in Settings"},
		{"handshake failed: could not secure channel", "Couldn't establish a secure channel — double-check the code, and that both machines use the same relay address and password (Settings), then try again"},
		{"could not reconnect to any relay: croc.example.com", "Couldn't reach the relay — check the relay address in Settings and your network connection"},
		{"found no addresses to connect", "Couldn't reach the relay — check the relay address in Settings and your network connection"},
		{"could not connect to 10.0.0.1:9009: got bad response: room full", "That code is already in use on the relay — wait a moment or pick a different code"},
		{"write failed: not enough disk space", "Not enough disk space to receive the files"},
		{"some other error", "some other error"},
	}
	// a relay that never answers in time: say where to look
	cases = append(cases,
		struct{ in, want string }{
			"could not connect to relay.example.com:9009: relay.example.com:9009: comm.NewConnection failed: context deadline exceeded",
			"The relay at relay.example.com:9009 did not answer in time — check the relay address in Settings, that the relay is running and your network connection",
		})
	// a dropped connection must not be blamed on the code
	const dropped = "The connection to the relay dropped before the transfer could start — check the network and the relay, then try again"
	for _, in := range []string{
		"could not secure channel: read tcp 10.0.0.2:5000->100.64.0.9:9009: i/o timeout",
		"could not secure channel: EOF",
		"could not secure channel: read tcp: connection reset by peer",
		"could not secure channel: use of closed network connection",
	} {
		cases = append(cases, struct{ in, want string }{in, dropped})
	}
	cases = append(cases, struct{ in, want string }{
		"could not connect to 127.0.0.1:9009: dial tcp 127.0.0.1:9009: connectex: No connection could be made because the target machine actively refused it",
		"Couldn't reach the relay — check the relay address in Settings and your network connection",
	})
	for _, c := range cases {
		if got := friendlyTransferError(c.in); got != c.want {
			t.Errorf("friendlyTransferError(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestFriendlyTransferErrorVietnamese(t *testing.T) {
	cases := []struct{ in, want string }{
		{"EOF", "Bên kia đã ngắt kết nối giữa chừng. Hãy kiểm tra bên nhận còn mở và nhập đúng mã, rồi thử lại."},
		{"room (secure channel) not ready, maybe peer disconnected", "Bên kia đã ngắt kết nối giữa chừng. Hãy kiểm tra bên nhận còn mở và nhập đúng mã, rồi thử lại."},
		{"peer cancelled the transfer (sender)", "Bên gửi đã hủy truyền. File nhận dở đã được xóa."},
		{"peer cancelled the transfer (receiver)", "Bên nhận đã hủy truyền."},
		{"read tcp 1.2.3.4:5->6.7.8.9:9009: wsarecv: An existing connection was forcibly closed by the remote host.", "Relay từ chối kết nối, có thể sai mật khẩu relay. Kiểm tra mật khẩu relay trong Cài đặt."},
		{"Couldn't connect: still connecting after 90 seconds — check", "Không tìm thấy phiên với mã này sau 90 giây. Kiểm tra mã và thử lại."},
		{"relay-local-not-running: the relay at x is not running", "Relay trên máy này chưa chạy. Mở tab Relay để khởi động."},
		{"a transfer is already in progress", "Đang có một lần truyền khác. Hãy chờ hoặc hủy lần trước."},
		{"write: There is not enough space on the disk.", "Hết dung lượng ổ đĩa để nhận file. Giải phóng dung lượng rồi thử lại."},
		{"write x: no space left on device", "Hết dung lượng ổ đĩa để nhận file. Giải phóng dung lượng rồi thử lại."},
		{"mkdir D:\\x: The system cannot find the path specified.", "Không ghi được vào thư mục nhận. Hãy chọn thư mục khác hoặc kiểm tra quyền ghi."},
		{"open a: Access is denied.", "Không ghi được vào thư mục nhận. Hãy chọn thư mục khác hoặc kiểm tra quyền ghi."},
		{"open a: permission denied", "Không ghi được vào thư mục nhận. Hãy chọn thư mục khác hoặc kiểm tra quyền ghi."},
		{"problem with decoding: x", "Dữ liệu từ bên kia không hợp lệ. Thường do hai máy khác phiên bản hoặc trùng mã. Cập nhật cả hai máy và dùng mã mới."},
		{"flate: corrupt input before offset 5", "Dữ liệu từ bên kia không hợp lệ. Thường do hai máy khác phiên bản hoặc trùng mã. Cập nhật cả hai máy và dùng mã mới."},
		{"timed out waiting for recipient", "Chờ người nhận quá lâu nên đã dừng. Hãy tạo mã mới và gửi lại."},
	}
	for _, c := range cases {
		if got := friendlyTransferError(c.in); got != c.want {
			t.Errorf("friendlyTransferError(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	// a relay failure must stay a relay message, not a cancel
	if got := friendlyTransferError("could not reconnect to any relay: x"); !strings.Contains(got, "relay") {
		t.Errorf("relay failure lost: %q", got)
	}
}

func TestFriendlyTransferErrorSentinels(t *testing.T) {
	wrap := func(e error) error { return fmt.Errorf("transfer: %w", e) }
	cases := []struct {
		err      error
		isSender bool
		want     string
	}{
		{wrap(croc.ErrPeerCancelled), false, msgSenderCancelled},
		{wrap(croc.ErrPeerCancelled), true, msgReceiverCancel},
		{wrap(croc.ErrPeerDisconnected), true, msgPeerDisconnected},
		{wrap(croc.ErrWaitTimeout), true, msgWaitTimeout},
		{wrap(croc.ErrBadMessage), false, msgBadData},
		{errors.New("password mismatch"), true, "The relay rejected the connection (password mismatch) — check the relay password in Settings"},
	}
	for _, c := range cases {
		if got := friendlyTransferErrorFor(c.err, c.isSender); got != c.want {
			t.Errorf("friendlyTransferErrorFor(%v, sender=%v) = %q, want %q", c.err, c.isSender, got, c.want)
		}
	}
}
