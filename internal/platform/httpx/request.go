package httpx

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/KemService/account_service/internal/platform/fault"
)

const maxBodyBytes = 64 << 10

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// Decode đọc đúng một JSON object từ body.
func Decode(r *http.Request, dst any) error { return DecodeLimit(r, dst, maxBodyBytes) }

// DecodeLimit là Decode với giới hạn body riêng.
func DecodeLimit(r *http.Request, dst any, limit int64) error {
	invalid := fault.New(fault.Invalid, fault.CodeInvalidRequest, "request body must be a valid JSON object")
	dec := json.NewDecoder(io.LimitReader(r.Body, limit))
	if err := dec.Decode(dst); err != nil {
		return invalid
	}
	if _, err := dec.Token(); err != io.EOF {
		return invalid
	}
	return nil
}

// ID đọc tham số đường dẫn dạng UUID.
func ID(r *http.Request, name string) (string, error) {
	v := r.PathValue(name)
	if !uuidPattern.MatchString(v) {
		return "", fault.Missing("resource")
	}
	return strings.ToLower(v), nil
}

// Required báo lỗi khi tham số bắt buộc bị bỏ trống.
func Required(name, value string) error {
	if value == "" {
		return fault.New(fault.Invalid, fault.CodeInvalidRequest, name+" is required")
	}
	return nil
}

// ParseID đọc định danh UUID bắt buộc nhận từ query hoặc body.
func ParseID(name, value string) (string, error) {
	if err := Required(name, value); err != nil {
		return "", err
	}
	if !IsUUID(value) {
		return "", fault.Missing("resource")
	}
	return strings.ToLower(value), nil
}

// IsUUID cho biết v có đúng định dạng UUID.
func IsUUID(v string) bool { return uuidPattern.MatchString(v) }

// Page là tham số phân trang.
type Page struct {
	Number int `json:"page"`
	Size   int `json:"page_size"`
}

// Offset là số bản ghi bỏ qua.
func (p Page) Offset() int { return (p.Number - 1) * p.Size }

// List là kết quả phân trang.
type List[T any] struct {
	Items []T `json:"items"`
	Total int `json:"total"`
	Page
}

// ParsePage đọc page và page_size; giá trị sai dùng mặc định.
func ParsePage(r *http.Request) Page {
	number, _ := strconv.Atoi(r.URL.Query().Get("page"))
	size, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if number < 1 || number > 1_000_000 {
		number = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	return Page{Number: number, Size: size}
}

// QueryTime đọc tham số thời gian RFC 3339; không truyền thì trả nil.
func QueryTime(r *http.Request, name string) (*time.Time, error) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return nil, fault.Validation(name, name+" must be an RFC 3339 time")
	}
	return &t, nil
}

// Bearer trả token trong header Authorization, rỗng nếu không có.
func Bearer(r *http.Request) string {
	scheme, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(token)
}

type ctxKey int

const (
	requestIDKey ctxKey = iota
	clientKey
	actorKey
)

// Client là thông tin thiết bị gọi đến.
type Client struct {
	IP        string
	UserAgent string
}

// ClientFrom trả thông tin thiết bị do middleware gắn.
func ClientFrom(ctx context.Context) Client {
	c, _ := ctx.Value(clientKey).(Client)
	return c
}

// Actor là người đã xác thực của request (người chơi hoặc admin).
type Actor struct {
	ID        string
	Name      string
	SessionID string
}

// WithActor gắn actor vào context.
func WithActor(ctx context.Context, a Actor) context.Context {
	return context.WithValue(ctx, actorKey, a)
}

// ActorFrom trả actor, rỗng nếu chưa xác thực.
func ActorFrom(ctx context.Context) Actor {
	a, _ := ctx.Value(actorKey).(Actor)
	return a
}

func clientIP(r *http.Request, trustProxy bool) string {
	if trustProxy {
		// Lấy địa chỉ cuối: do proxy đáng tin thêm vào, client không giả được.
		parts := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
		if ip := net.ParseIP(strings.TrimSpace(parts[len(parts)-1])); ip != nil {
			return ip.String()
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// Guard bọc handler của trang Admin theo mức quyền.
type Guard interface {
	Read(http.HandlerFunc) http.HandlerFunc
	Write(http.HandlerFunc) http.HandlerFunc
}

// Auditor ghi lại thao tác; actor và IP lấy từ context.
type Auditor interface {
	Record(ctx context.Context, action, targetType, targetID string, details any)
}
