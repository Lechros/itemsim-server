package main

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/labstack/echo/v4"
)

func searchIDs(t *testing.T, server http.Handler, path string) []int {
	t.Helper()
	results := getJSON[[]struct{ ID int }](t, server, path)
	if results == nil {
		t.Fatalf("%s: 배열 대신 null을 반환함", path)
	}
	ids := make([]int, len(results))
	for i, result := range results {
		ids[i] = result.ID
	}
	slices.Sort(ids)
	return ids
}

func TestGearSearch(t *testing.T) {
	for _, tt := range []struct {
		name, query string
		ids         []int
	}{
		{"종류를 생략하면 이름이 같은 장비도 구분하여 모든 종류를 반환한다", "query=실버", []int{1190001, 1190002, 1190200}},
		{"장비 ID의 앞자리가 같아도 지정한 종류와 다르면 제외한다", "query=실버&type=119", []int{1190001, 1190002}},
		{"장비 ID의 앞자리가 달라도 지정한 종류와 같으면 포함한다", "query=아스트라&type=135220", []int{1720000}},
		{"존재하지 않는 양의 정수 종류를 지정하면 빈 배열을 반환한다", "query=실버&type=999", []int{}},
		{"일치하는 장비가 없으면 빈 배열을 반환한다", "query=없는장비", []int{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := searchIDs(t, testServer(t, "testdata"), "/gears/search?"+tt.query)
			if !slices.Equal(got, tt.ids) {
				t.Errorf("ids = %v, want %v", got, tt.ids)
			}
		})
	}
	t.Run("초성으로 찾은 장비의 ID와 이름과 아이콘 및 일치 위치를 반환한다", func(t *testing.T) {
		checkJSON(t, testServer(t, "testdata"), "/gears/search?query=ㅅㅎ", `[{"id":1190200,"name":"실버 하트","icon":"1190200","highlight":"10010"}]`)
	})
	for _, tt := range []struct{ name, value string }{
		{"빈 종류를 지정하면 400을 반환한다", ""},
		{"종류가 0이면 400을 반환한다", "0"},
		{"종류가 음수이면 400을 반환한다", "-1"},
		{"종류가 정수가 아니면 400을 반환한다", "abc"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			get(t, testServer(t, "testdata"), "/gears/search?query=실버&type="+tt.value, 400)
		})
	}
}

func TestSoulSearch(t *testing.T) {
	for _, tt := range []struct {
		name, query string
		ids         []int
	}{
		{"위대한 소울 여부를 생략하면 일반 소울과 위대한 소울을 함께 반환한다", "query=루시드", []int{1, 2, 4}},
		{"위대한 소울을 지정하면 일반 소울을 제외한다", "query=루시드&magnificent=true", []int{2}},
		{"일반 소울을 지정하면 위대한 소울 표시가 없거나 거짓인 소울만 반환한다", "query=루시드&magnificent=false", []int{1, 4}},
		{"조건에 맞는 소울이 없으면 빈 배열을 반환한다", "query=데미안&magnificent=false", []int{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := searchIDs(t, testServer(t, "testdata"), "/souls/search?"+tt.query)
			if !slices.Equal(got, tt.ids) {
				t.Errorf("ids = %v, want %v", got, tt.ids)
			}
		})
	}
	t.Run("소울의 ID와 이름 및 검색어가 일치하는 위치를 반환한다", func(t *testing.T) {
		checkJSON(t, testServer(t, "testdata"), "/souls/search?query=루시드&magnificent=true", `[{"id":2,"name":"위대한 루시드의 소울","highlight":"00001110000"}]`)
	})
	t.Run("위대한 소울 여부가 잘못된 값이면 400을 반환한다", func(t *testing.T) {
		get(t, testServer(t, "testdata"), "/souls/search?query=루시드&magnificent=invalid", 400)
	})
}

func TestSearchParameters(t *testing.T) {
	for _, api := range []struct{ name, path, filter, file string }{
		{"장비 검색", "/gears/search", "&type=100", "gear.json"},
		{"소울 검색", "/souls/search", "&magnificent=true", "soul.json"},
	} {
		t.Run(api.name, func(t *testing.T) {
			for _, tt := range []struct{ name, params string }{
				{"검색어를 생략하면 400을 반환한다", ""},
				{"검색어가 빈 문자열이면 400을 반환한다", "?query="},
				{"검색어가 공백뿐이면 400을 반환한다", "?query=+%09+"},
				{"개수 제한이 비어 있으면 400을 반환한다", "?query=별&limit="},
				{"개수 제한이 0이면 400을 반환한다", "?query=별&limit=0"},
				{"개수 제한이 음수이면 400을 반환한다", "?query=별&limit=-1"},
				{"개수 제한이 정수가 아니면 400을 반환한다", "?query=별&limit=abc"},
				{"개수 제한이 100을 넘으면 400을 반환한다", "?query=별&limit=101"},
			} {
				t.Run(tt.name, func(t *testing.T) { get(t, testServer(t, "testdata"), api.path+tt.params, 400) })
			}

			// The first 101 records match the query earlier but fail the filter.
			data := map[int]any{}
			for i := 1; i <= 202; i++ {
				name, kind := "별", 101
				if i > 101 {
					name, kind = "작은 별", 100
				}
				if api.file == "gear.json" {
					data[i] = map[string]any{"id": i, "name": name, "icon": fmt.Sprint(i), "type": kind}
				} else {
					data[i] = map[string]any{"name": name, "magnificent": i > 101}
				}
			}
			dir := testResources(t, api.file, data)
			for _, tt := range []struct {
				name, limit string
				count       int
			}{
				{"개수를 생략하면 조건에 맞는 결과를 최대 100개 반환한다", "", 100},
				{"개수를 100으로 지정하면 조건에 맞는 결과를 최대 100개 반환한다", "&limit=100", 100},
				{"개수를 1로 지정하면 필터를 통과한 결과를 하나 반환한다", "&limit=1", 1},
			} {
				t.Run(tt.name, func(t *testing.T) {
					ids := searchIDs(t, testServer(t, dir), api.path+"?query=별"+api.filter+tt.limit)
					if len(ids) != tt.count {
						t.Fatalf("got %d, want %d", len(ids), tt.count)
					}
					for i, id := range ids {
						if id <= 101 || id > 202 || (i > 0 && ids[i-1] == id) {
							t.Fatalf("필터에 맞지 않거나 중복된 ID: %v", ids)
						}
					}
				})
			}
		})
	}
}

type countingSerializer struct {
	echo.JSONSerializer
	writes int
}

func (s *countingSerializer) Serialize(c echo.Context, v any, indent string) error {
	s.writes++
	return s.JSONSerializer.Serialize(c, v, indent)
}

func TestSearchCache(t *testing.T) {
	t.Run("같은 조건으로 다시 검색하면 응답을 새로 만들지 않고 캐시에서 반환한다", func(t *testing.T) {
		server := testServer(t, "testdata")
		serializer := &countingSerializer{JSONSerializer: server.JSONSerializer}
		server.JSONSerializer = serializer
		for _, path := range []string{"/gears/search?query=실버", "/souls/search?query=루시드"} {
			before := serializer.writes
			first := searchIDs(t, server, path)
			second := searchIDs(t, server, path)
			if serializer.writes-before != 1 || len(first) == 0 || !slices.Equal(first, second) {
				t.Errorf("%s: 직렬화 횟수 %d, 결과 %v / %v", path, serializer.writes-before, first, second)
			}
		}
	})
	for _, tt := range []struct {
		name, first, second string
		before, after       []int
	}{
		{"검색어가 바뀌면 이전 검색어의 캐시 결과를 반환하지 않는다", "/gears/search?query=실버", "/gears/search?query=메달", []int{1190001, 1190002, 1190200}, []int{1720000}},
		{"같은 검색어로 장비 종류를 바꾸면 이전 종류의 캐시 결과가 섞이지 않는다", "/gears/search?query=실버&type=119", "/gears/search?query=실버&type=119020", []int{1190001, 1190002}, []int{1190200}},
		{"같은 검색어로 위대한 소울 여부를 바꾸면 이전 조건의 캐시 결과가 섞이지 않는다", "/souls/search?query=루시드&magnificent=true", "/souls/search?query=루시드&magnificent=false", []int{2}, []int{1, 4}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := testServer(t, "testdata")
			for _, step := range []struct {
				path string
				ids  []int
			}{{tt.first, tt.before}, {tt.second, tt.after}, {tt.first, tt.before}} {
				if got := searchIDs(t, server, step.path); !slices.Equal(got, step.ids) {
					t.Fatalf("%s: ids = %v, want %v", step.path, got, step.ids)
				}
			}
		})
	}
	t.Run("같은 검색어로 개수 제한을 변경하면 캐시된 결과도 새 제한을 지킨다", func(t *testing.T) {
		server := testServer(t, "testdata")
		for _, limit := range []int{1, 2, 1} {
			path := fmt.Sprintf("/gears/search?query=실버&limit=%d", limit)
			if got := searchIDs(t, server, path); len(got) != limit {
				t.Fatalf("%s: %v", path, got)
			}
		}
	})
	t.Run("잘못된 검색 요청을 반복해도 캐시가 성공 응답을 반환하지 않는다", func(t *testing.T) {
		server := testServer(t, "testdata")
		for range 2 {
			get(t, server, "/gears/search?type=100", 400)
		}
	})
}
