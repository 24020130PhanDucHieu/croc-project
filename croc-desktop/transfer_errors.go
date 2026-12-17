package main

import (
	"errors"
	"strings"

	"github.com/schollz/croc/v11/src/croc"
)

// friendlyTransferErrorFor prefers croc's typed sentinels (errors.Is) and falls
// back to matching the error text. isSender picks which side cancelled.
func friendlyTransferErrorFor(err error, isSender bool) string {
	switch {
	case errors.Is(err, croc.ErrPeerCancelled):
		if isSender {
			return msgReceiverCancel
		}
		return msgSenderCancelled
	case errors.Is(err, croc.ErrPeerDisconnected):
		return msgPeerDisconnected
	case errors.Is(err, croc.ErrWaitTimeout):
		return msgWaitTimeout
	case errors.Is(err, croc.ErrBadMessage):
		return msgBadData
	}
	return friendlyTransferError(err.Error())
}

const (
	msgPeerDisconnected = "Bên kia đã ngắt kết nối giữa chừng. Hãy kiểm tra bên nhận còn mở và nhập đúng mã, rồi thử lại."
	msgSenderCancelled  = "Bên gửi đã hủy truyền. File nhận dở đã được xóa."
	msgReceiverCancel   = "Bên nhận đã hủy truyền."
	msgRelayRejected    = "Relay từ chối kết nối, có thể sai mật khẩu relay. Kiểm tra mật khẩu relay trong Cài đặt."
	msgWrongCode90s     = "Không tìm thấy phiên với mã này sau 90 giây. Kiểm tra mã và thử lại."
	msgLocalRelayDown   = "Relay trên máy này chưa chạy. Mở tab Relay để khởi động."
	msgBusy             = "Đang có một lần truyền khác. Hãy chờ hoặc hủy lần trước."
	msgDiskFull         = "Hết dung lượng ổ đĩa để nhận file. Giải phóng dung lượng rồi thử lại."
	msgCannotWrite      = "Không ghi được vào thư mục nhận. Hãy chọn thư mục khác hoặc kiểm tra quyền ghi."
	msgBadData          = "Dữ liệu từ bên kia không hợp lệ. Thường do hai máy khác phiên bản hoặc trùng mã. Cập nhật cả hai máy và dùng mã mới."
	msgWaitTimeout      = "Chờ người nhận quá lâu nên đã dừng. Hãy tạo mã mới và gửi lại."
)

// friendlyLocalError maps local/peer failures to Vietnamese messages. It
// returns "" when msg is not one of them.
func friendlyLocalError(msg string) string {
	has := func(subs ...string) bool {
		for _, s := range subs {
			if strings.Contains(msg, s) {
				return true
			}
		}
		return false
	}
	switch {
	case strings.HasPrefix(msg, errLocalRelayDown):
		return msgLocalRelayDown
	case has("a transfer is already in progress"):
		return msgBusy
	case has("still connecting after 90 seconds"):
		return msgWrongCode90s
	case has("not enough space on the disk", "no space left on device"):
		return msgDiskFull
	case has("problem with decoding", "flate: corrupt input"):
		return msgBadData
	case has("timed out waiting for recipient", "wait timeout"):
		return msgWaitTimeout
	case has("peer cancelled the transfer (sender)", "sender cancelled"):
		return msgSenderCancelled
	case has("peer cancelled the transfer (receiver)", "receiver cancelled", "recipient cancelled"):
		return msgReceiverCancel
	case has("forcibly closed", "wsarecv") && !has("could not secure channel"):
		return msgRelayRejected
	case msg == "EOF", has("peer disconnected", "unexpected EOF"):
		return msgPeerDisconnected
	case has("The system cannot find the path", "Access is denied", "permission denied"):
		return msgCannotWrite
	}
	return ""
}
