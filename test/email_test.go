package test

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"net"
	"net/http"
	"net/textproto"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/KemService/account_service/internal/platform/config"
)

type mailMessage struct{ to, body string }

// fakeSMTP nhận thư trên localhost và đẩy vào channel.
func fakeSMTP(t *testing.T) (int, chan mailMessage) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	box := make(chan mailMessage, 20)
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				c := textproto.NewConn(conn)
				var msg mailMessage
				_ = c.PrintfLine("220 test")
				for {
					line, err := c.ReadLine()
					if err != nil {
						return
					}
					verb, _, _ := strings.Cut(strings.ToUpper(line), " ")
					switch verb {
					case "RCPT":
						msg.to = line[strings.Index(line, "<")+1 : strings.LastIndex(line, ">")]
						_ = c.PrintfLine("250 ok")
					case "DATA":
						_ = c.PrintfLine("354 go")
						data, err := c.ReadDotBytes()
						if err != nil {
							return
						}
						msg.body = string(data)
						box <- msg
						_ = c.PrintfLine("250 ok")
					case "QUIT":
						_ = c.PrintfLine("221 bye")
						return
					default:
						_ = c.PrintfLine("250 ok")
					}
				}
			}()
		}
	}()
	return l.Addr().(*net.TCPAddr).Port, box
}

var mailCode = regexp.MustCompile(`code is: (\d{6})`)

func receive(t *testing.T, box chan mailMessage, to string) (string, string) {
	t.Helper()
	select {
	case msg := <-box:
		found := mailCode.FindStringSubmatch(msg.body)
		if msg.to != to || found == nil {
			t.Fatalf("mail to %q: %s", msg.to, msg.body)
		}
		return found[1], msg.body
	case <-time.After(5 * time.Second):
		t.Fatalf("no mail to %s", to)
		return "", ""
	}
}

func noMail(t *testing.T, box chan mailMessage) {
	t.Helper()
	select {
	case msg := <-box:
		t.Fatalf("unexpected mail to %q: %s", msg.to, msg.body)
	case <-time.After(500 * time.Millisecond):
	}
}

func wrong(code string) string {
	if code == "000000" {
		return "000001"
	}
	return "000000"
}

type profile struct {
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
}

func TestEmailVerificationAndPasswordReset(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	fake := fakeProviders{t, key}
	e := setup(t, func(c *config.Config) {
		c.SecretsKey = bytes.Repeat([]byte{7}, 32)
		c.OutboundHTTP = &http.Client{Transport: fake}
	})
	port, box := fakeSMTP(t)
	c := http.DefaultClient
	root, staff := browser(t), browser(t)
	api := e.public.URL + "/api/v1"
	adm := e.admin.URL + "/api/admin"
	expect(t, call(t, root, "POST", adm+"/auth/login", "", m{"username": "root", "password": "root-password"}), 200, "OK")

	// elapse bỏ qua thời gian chờ gửi lại.
	elapse := func(column, interval string) {
		t.Helper()
		if _, err := e.db.Pool.Exec(t.Context(), "UPDATE email_codes SET "+column+" = "+column+" - interval '"+interval+"'"); err != nil {
			t.Fatal(err)
		}
	}
	register := func(username, email string) tokens {
		t.Helper()
		return decode[tokens](t, expect(t, call(t, c, "POST", api+"/auth/register", "",
			m{"username": username, "password": "password-1", "email": email}), 201, "OK"))
	}
	me := func(access string) profile {
		t.Helper()
		return decode[profile](t, expect(t, call(t, c, "GET", api+"/me", access, nil), 200, "OK"))
	}
	request := func(access, password string) response {
		return call(t, c, "POST", api+"/me/email/verification", access, m{"current_password": password})
	}
	verify := func(access, code string) response {
		return call(t, c, "POST", api+"/me/email/verify", access, m{"code": code})
	}
	forgot := func(email string) response {
		return call(t, c, "POST", api+"/auth/password/forgot", "", m{"email": email})
	}
	reset := func(email, code string) response {
		return call(t, c, "POST", api+"/auth/password/reset", "", m{"email": email, "code": code, "new_password": "password-2"})
	}

	const email = "owner@example.com"
	owner := register("owner", email)
	squatter := register("squatter", "OWNER@example.com") // chưa xác minh thì được trùng

	// Chưa cấu hình mail.
	expect(t, request(owner.AccessToken, "password-1"), 503, "SERVICE_UNAVAILABLE")
	expect(t, forgot(email), 503, "SERVICE_UNAVAILABLE")

	// Cấu hình SMTP: cần quyền riêng, mật khẩu không trả ra, đổi host phải nhập lại.
	user := decode[item](t, expect(t, call(t, staff, "POST", adm+"/auth/register", "",
		m{"username": "staff", "password": "staff-password", "display_name": "Staff", "email": "staff@example.com"}), 201, "OK"))
	expect(t, call(t, root, "POST", adm+"/admins/"+user.ID+"/approve", "", nil), 200, "OK")
	expect(t, call(t, staff, "GET", adm+"/smtp", "", nil), 403, "FORBIDDEN")
	smtp := m{"enabled": true, "host": "127.0.0.1", "port": port, "security": "none",
		"from_address": "no-reply@example.com", "from_name": "Game"}
	smtp["password"] = "smtp-secret"
	saved := expect(t, call(t, root, "PUT", adm+"/smtp", "", smtp), 200, "OK")
	if strings.Contains(string(saved.Data), "smtp-secret") || !strings.Contains(string(saved.Data), `"has_password":true`) {
		t.Fatalf("smtp settings = %s", saved.Data)
	}
	delete(smtp, "password")
	expect(t, call(t, root, "PUT", adm+"/smtp", "", smtp), 200, "OK")
	smtp["host"] = "localhost"
	expect(t, call(t, root, "PUT", adm+"/smtp", "", smtp), 400, "VALIDATION_ERROR")
	smtp["host"] = "127.0.0.1"
	expect(t, call(t, root, "POST", adm+"/smtp/test", "", m{"to": "admin@example.com"}), 200, "OK")
	if msg := <-box; msg.to != "admin@example.com" {
		t.Fatalf("test mail to %q", msg.to)
	}

	// Email chưa xác minh hoặc không tồn tại: báo thành công nhưng không gửi.
	expect(t, forgot(email), 200, "OK")
	expect(t, forgot("nobody@example.com"), 200, "OK")
	noMail(t, box)
	expect(t, reset(email, "123456"), 400, "INVALID_CODE")

	// Xác minh cần mật khẩu; gửi lại phải chờ; sai quá 5 lần thì mã hỏng.
	expect(t, request(owner.AccessToken, "wrong-password"), 400, "VALIDATION_ERROR")
	expect(t, request(owner.AccessToken, "password-1"), 200, "OK")
	code, _ := receive(t, box, email)
	expect(t, request(owner.AccessToken, "password-1"), 429, "RATE_LIMITED")
	for range 5 {
		expect(t, verify(owner.AccessToken, wrong(code)), 400, "INVALID_CODE")
	}
	expect(t, verify(owner.AccessToken, code), 400, "INVALID_CODE")

	// Mã hết hạn.
	elapse("created_at", "2 minutes")
	expect(t, request(owner.AccessToken, "password-1"), 200, "OK")
	code, _ = receive(t, box, email)
	elapse("expires_at", "11 minutes")
	expect(t, verify(owner.AccessToken, code), 400, "INVALID_CODE")

	elapse("created_at", "2 minutes")
	expect(t, request(owner.AccessToken, "password-1"), 200, "OK")
	code, _ = receive(t, box, email)
	expect(t, verify(owner.AccessToken, code), 200, "OK")
	if p := me(owner.AccessToken); !p.EmailVerified {
		t.Fatalf("profile = %+v", p)
	}
	expect(t, verify(owner.AccessToken, code), 400, "INVALID_CODE")

	// Người khai cùng email không xác minh được nữa.
	expect(t, request(squatter.AccessToken, "password-1"), 200, "OK")
	code, _ = receive(t, box, "OWNER@example.com")
	expect(t, verify(squatter.AccessToken, code), 409, "EMAIL_TAKEN")

	// Đặt lại mật khẩu: thư kèm username, phiên cũ bị đăng xuất, mã dùng một lần.
	expect(t, forgot("Owner@Example.com"), 200, "OK")
	code, body := receive(t, box, email)
	if !strings.Contains(body, "Your username is owner.") {
		t.Fatalf("reset mail = %s", body)
	}
	expect(t, reset(email, wrong(code)), 400, "INVALID_CODE")
	expect(t, reset(email, code), 200, "OK")
	expect(t, reset(email, code), 400, "INVALID_CODE")
	expect(t, call(t, c, "GET", api+"/me", owner.AccessToken, nil), 401, "INVALID_TOKEN")
	expect(t, call(t, c, "POST", api+"/auth/login", "", m{"username": "owner", "password": "password-1"}), 401, "INVALID_CREDENTIALS")
	owner = decode[tokens](t, expect(t, call(t, c, "POST", api+"/auth/login", "",
		m{"username": "owner", "password": "password-2"}), 200, "OK"))

	// Bỏ email đã xác minh cần mật khẩu và mất xác minh; đổi hoa thường thì không.
	expect(t, call(t, c, "PATCH", api+"/me", owner.AccessToken, m{"email": "other@example.com"}), 400, "VALIDATION_ERROR")
	expect(t, call(t, c, "PATCH", api+"/me", owner.AccessToken, m{"email": ""}), 400, "VALIDATION_ERROR")
	expect(t, call(t, c, "PATCH", api+"/me", owner.AccessToken, m{"email": "Owner@example.com", "display_name": "O"}), 200, "OK")
	if p := me(owner.AccessToken); !p.EmailVerified {
		t.Fatalf("profile = %+v", p)
	}
	expect(t, call(t, c, "PATCH", api+"/me", owner.AccessToken,
		m{"email": "other@example.com", "current_password": "password-2"}), 200, "OK")
	if p := me(owner.AccessToken); p.EmailVerified || p.Email != "other@example.com" {
		t.Fatalf("profile = %+v", p)
	}

	// Email đã được Google xác minh thì tài khoản mới có sẵn trạng thái xác minh.
	expect(t, call(t, root, "PUT", adm+"/social-providers/google", "",
		m{"enabled": true, "client_ids": []string{"google-web"}}), 200, "OK")
	social := decode[socialResult](t, expect(t, call(t, c, "POST", api+"/auth/social", "",
		m{"provider": "google", "token": fake.token(key, "RS256", nil)}), 201, "OK"))
	if p := me(social.AccessToken); !p.EmailVerified || p.Email != "social@example.com" {
		t.Fatalf("social profile = %+v", p)
	}
	// Tài khoản không có mật khẩu không nhận mã đặt lại.
	expect(t, forgot("social@example.com"), 200, "OK")
	noMail(t, box)
}
