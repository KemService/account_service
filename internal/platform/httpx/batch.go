package httpx

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/KemService/account_service/internal/platform/fault"
)

// MaxBatch là số phần tử được xử lý trong một lần gọi API nhiều; phần dư bị từ chối từng cái.
const MaxBatch = 20

// Batch chạy run cho từng phần tử trong n phần tử theo thứ tự và trả mỗi phần tử một Envelope.
// Lỗi của một phần tử không dừng những phần tử khác. Phần tử vượt MaxBatch không được chạy
// và nhận BATCH_LIMIT_EXCEEDED để người gọi biết gửi lại được.
func Batch(r *http.Request, n int, run func(i int) (any, error)) []Envelope {
	results := make([]Envelope, n)
	for i := range results {
		var data any
		var err error
		if i < MaxBatch {
			data, err = run(i)
		} else {
			err = fault.New(fault.Invalid, fault.CodeBatchLimit,
				fmt.Sprintf("only %d items are processed per request; send this item again in a later request", MaxBatch))
		}
		if err == nil {
			results[i] = Envelope{Success: true, Data: data}
			continue
		}
		var f *fault.Error
		if !errors.As(err, &f) {
			slog.Error("batch item failed", "method", r.Method, "path", r.URL.Path,
				"request_id", RequestID(r.Context()), "index", i, "error", err.Error())
			f = &fault.Error{Code: fault.CodeInternal, Message: "internal server error"}
		}
		results[i] = Envelope{ErrorCode: f.Code, ErrorMessage: f.Message, Data: f.Data}
	}
	return results
}
