package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
)

type setItemSource struct {
	data any
	err  error
}

func (s setItemSource) GetAllDataAsJson() (any, error) { return s.data, s.err }

func TestSetItemHandler(t *testing.T) {
	t.Run("원본이 바뀌어도 생성 시점의 목록을 반복해서 반환한다", func(t *testing.T) {
		data := []string{"한글"}
		h, err := NewSetItemHandler(setItemSource{data: data})
		if err != nil {
			t.Fatal(err)
		}
		data[0] = "변경"
		e := echo.New()
		e.GET("/set-items", h.GetAllDataAsJson)
		for range 2 {
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/set-items", nil))
			if got, want := rec.Body.String(), "[\"한글\"]\n"; got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		}
	})

	t.Run("목록을 읽지 못하면 생성 시 조회 오류를 반환한다", func(t *testing.T) {
		want := errors.New("load failed")
		_, err := NewSetItemHandler(setItemSource{err: want})
		if !errors.Is(err, want) {
			t.Errorf("got %v, want %v", err, want)
		}
	})

	t.Run("JSON으로 표현할 수 없는 값이 있으면 생성 시 직렬화 오류를 반환한다", func(t *testing.T) {
		_, err := NewSetItemHandler(setItemSource{data: make(chan int)})
		var unsupported *json.UnsupportedTypeError
		if !errors.As(err, &unsupported) {
			t.Errorf("got %v, want *json.UnsupportedTypeError", err)
		}
	})
}
