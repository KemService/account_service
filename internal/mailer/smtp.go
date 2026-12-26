package mailer

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"fmt"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"github.com/KemService/account_service/internal/platform/security"
)

// sendTimeout là thời gian tối đa cho cả một lần gửi.
const sendTimeout = 15 * time.Second

var itoa = strconv.Itoa

// deliver mở một kết nối SMTP, gửi một thư rồi đóng.
func (s *Service) deliver(ctx context.Context, v Settings, to, subject, body string) error {
	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()

	var password string
	if v.HasPassword {
		var err error
		if password, err = security.Decrypt(s.key, secretLabel, v.passwordEnc); err != nil {
			return err
		}
	}
	conn, err := new(net.Dialer).DialContext(ctx, "tcp", net.JoinHostPort(v.Host, itoa(v.Port)))
	if err != nil {
		return err
	}
	defer conn.Close()
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		return err
	}
	tlsConfig := &tls.Config{ServerName: v.Host, MinVersion: tls.VersionTLS12}
	if v.Security == TLS {
		conn = tls.Client(conn, tlsConfig)
	}
	client, err := smtp.NewClient(conn, v.Host)
	if err != nil {
		return err
	}
	defer client.Close()
	if v.Security == StartTLS {
		if err := client.StartTLS(tlsConfig); err != nil {
			return err
		}
	}
	if v.Username != "" {
		// PlainAuth từ chối gửi mật khẩu qua kết nối không mã hóa, trừ localhost.
		if err := client.Auth(smtp.PlainAuth("", v.Username, password, v.Host)); err != nil {
			return err
		}
	}
	if err := client.Mail(v.FromAddress); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}
	w, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(message(v, to, subject, body)); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	// Thư đã được nhận; lỗi khi chào tạm biệt không đáng kể.
	_ = client.Quit()
	return nil
}

// message dựng thư văn bản UTF-8. Người gọi bảo đảm địa chỉ đã được kiểm tra.
func message(v Settings, to, subject, body string) []byte {
	from := mail.Address{Name: v.FromName, Address: v.FromAddress}
	domain := v.FromAddress[strings.LastIndex(v.FromAddress, "@")+1:]
	return fmt.Appendf(nil, "From: %s\nTo: %s\nSubject: %s\nDate: %s\nMessage-ID: <%s@%s>\n"+
		"MIME-Version: 1.0\nContent-Type: text/plain; charset=utf-8\nContent-Transfer-Encoding: 8bit\n\n%s\n",
		from.String(), (&mail.Address{Address: to}).String(), mime.QEncoding.Encode("utf-8", subject),
		time.Now().Format(time.RFC1123Z), rand.Text(), domain, body)
}
