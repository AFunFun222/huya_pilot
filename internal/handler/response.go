package handler

import (
	"encoding/json"
	"io"
	"net/http"

	"take_it_easy/internal/errs"
)

type Response struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func WriteOK(w http.ResponseWriter, data any) {
	writeJSON(w, http.StatusOK, Response{Code: 0, Message: "ok", Data: data})
}

func WriteError(w http.ResponseWriter, err error) {
	code := errs.CodeOf(err)
	writeJSON(w, statusOf(code), Response{Code: code, Message: errs.MessageOf(err)})
}

func writeJSON(w http.ResponseWriter, status int, body Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func statusOf(code int) int {
	switch code {
	case errs.CodeInvalidParam:
		return http.StatusBadRequest
	case errs.CodeNotFound:
		return http.StatusNotFound
	case errs.CodeConflict:
		return http.StatusConflict
	case errs.CodeForbidden:
		return http.StatusForbidden
	default:
		return http.StatusInternalServerError
	}
}

func Bind(r *http.Request, dst any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 4<<20))
	if err := dec.Decode(dst); err != nil {
		return errs.Newf(errs.CodeInvalidParam, "请求体解析失败: %v", err)
	}
	return nil
}
