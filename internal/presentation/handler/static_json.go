package handler

import (
	"bytes"
	"encoding/json"
)

// 전체 목록은 서버 실행 중 바뀌지 않으므로 핸들러를 만들 때 한 번만 직렬화한다.
func loadStaticJSON(load func() (any, error)) ([]byte, error) {
	data, err := load()
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(data); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
