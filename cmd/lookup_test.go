package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestGearLookup(t *testing.T) {
	t.Run("장비 ID로 해당 장비의 상세 데이터를 반환한다", func(t *testing.T) {
		checkJSON(t, testServer(t, "testdata"), "/gears/1190001", `{"id":1190001,"name":"실버 엠블렘","icon":"1190000","type":119,"version":5}`)
	})
	for _, tt := range []struct {
		name, path string
		status     int
	}{
		{"장비 ID가 정수가 아니면 400을 반환한다", "/gears/abc", 400},
		{"일괄 조회에 숫자가 아닌 장비 ID가 섞이면 400을 반환한다", "/gears?id=1190001,abc", 400},
		{"존재하지 않는 장비를 조회하면 404를 반환한다", "/gears/999", 404},
		{"존재하지 않는 장비의 해시를 조회하면 404를 반환한다", "/gears/999/hash", 404},
		{"장비 중 하나라도 없으면 일괄 조회 전체에 404를 반환한다", "/gears?id=1190001,999", 404},
		{"장비 중 하나라도 없으면 해시 일괄 조회 전체에 404를 반환한다", "/gears/hashes?id=1190001,999", 404},
	} {
		t.Run(tt.name, func(t *testing.T) { get(t, testServer(t, "testdata"), tt.path, tt.status) })
	}
	for _, tt := range []struct{ name, single, batch string }{
		{"장비 일괄 조회는 요청 순서와 중복을 유지하고 각 결과가 단일 조회와 같다", "", "/gears"},
		{"해시 일괄 조회는 요청 순서와 중복을 유지하고 각 결과가 단일 조회와 같다", "/hash", "/gears/hashes"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := testServer(t, "testdata")
			a := getJSON[any](t, server, "/gears/1190200"+tt.single)
			b := getJSON[any](t, server, "/gears/1190001"+tt.single)
			got := getJSON[[]any](t, server, tt.batch+"?id=1190200,1190001,1190200")
			if reflect.DeepEqual(a, b) || !reflect.DeepEqual(got, []any{a, b, a}) {
				t.Fatalf("got %v, want [%v %v %v]", got, a, b, a)
			}
		})
	}
}

func TestGearHash(t *testing.T) {
	hash := func(t *testing.T, dir string) string {
		t.Helper()
		h := getJSON[string](t, testServer(t, dir), "/gears/1190001/hash")
		if h == "" {
			t.Fatal("장비 해시가 비어 있음")
		}
		return h
	}
	t.Run("같은 장비 데이터는 서버를 다시 시작해도 해시가 같다", func(t *testing.T) {
		if hash(t, "testdata") != hash(t, "testdata") {
			t.Error("동일한 데이터의 해시가 달라짐")
		}
	})
	t.Run("ID가 같아도 장비 데이터가 바뀌면 해시가 달라진다", func(t *testing.T) {
		gears := readResource[map[string]map[string]any](t, "testdata/gear.json")
		gears["1190001"]["name"] = "변경한 엠블렘"
		dir := testResources(t, "gear.json", gears)
		if hash(t, "testdata") == hash(t, dir) {
			t.Error("변경된 데이터의 해시가 같음")
		}
	})
}

func TestSoulLookup(t *testing.T) {
	t.Run("일반 소울은 단일 옵션 객체를 반환한다", func(t *testing.T) {
		checkJSON(t, testServer(t, "testdata"), "/souls/1", `{"name":"루시드의 소울","option":{"str":3}}`)
	})
	t.Run("위대한 소울은 선택 가능한 옵션 배열을 반환한다", func(t *testing.T) {
		checkJSON(t, testServer(t, "testdata"), "/souls/2", `{"name":"위대한 루시드의 소울","magnificent":true,"options":[{"attackPower":5},{"magicPower":5}]}`)
	})
	t.Run("존재하지 않는 소울을 조회하면 404를 반환한다", func(t *testing.T) { get(t, testServer(t, "testdata"), "/souls/999", 404) })
	t.Run("전체 소울을 조회하면 각 ID에 해당하는 상세 데이터를 반환한다", func(t *testing.T) {
		server := testServer(t, "testdata")
		all := getJSON[map[string]any](t, server, "/souls")
		if len(all) != 4 {
			t.Fatalf("소울 수 = %d, want 4", len(all))
		}
		for _, id := range []string{"1", "2", "3", "4"} {
			if !reflect.DeepEqual(all[id], getJSON[any](t, server, "/souls/"+id)) {
				t.Errorf("소울 %s의 상세 데이터 불일치", id)
			}
		}
	})
}

func TestIconOrigins(t *testing.T) {
	for _, api := range []struct{ name, single, batch, first, second, point string }{
		{"장비 아이콘", "/gears/%s/icon/origin", "/gears/icon/origins", "1190000", "1190002", "[-3,0]"},
		{"아이템 원본 아이콘", "/items/%s/raw-icon/origin", "/items/raw-icon/origins", "2000000", "2000001", "[-2,0]"},
	} {
		t.Run(api.name, func(t *testing.T) {
			t.Run("아이콘 원점을 x와 y 순서의 좌표로 반환한다", func(t *testing.T) {
				checkJSON(t, testServer(t, "testdata"), fmt.Sprintf(api.single, api.first), api.point)
			})
			t.Run("존재하지 않는 원점을 단일 조회하면 404를 반환한다", func(t *testing.T) {
				get(t, testServer(t, "testdata"), fmt.Sprintf(api.single, "999"), 404)
			})
			t.Run("일괄 조회는 요청 순서와 중복을 유지하며 누락된 원점만 null로 반환한다", func(t *testing.T) {
				path := api.batch + "?id=" + strings.Join([]string{api.second, "999", api.first, api.second}, ",")
				checkJSON(t, testServer(t, "testdata"), path, "[[0,0],null,"+api.point+",[0,0]]")
			})
		})
	}
}

func TestBatchRequests(t *testing.T) {
	for _, api := range []struct{ name, path, id string }{
		{"장비", "/gears", "1190001"},
		{"장비 해시", "/gears/hashes", "1190001"},
		{"장비 아이콘 원점", "/gears/icon/origins", "1190000"},
		{"아이템 원본 아이콘 원점", "/items/raw-icon/origins", "2000000"},
	} {
		t.Run(api.name, func(t *testing.T) {
			path := api.path + "?id="
			hundred := strings.Repeat(api.id+",", 99) + api.id
			t.Run("중복을 포함해 ID 100개까지 모두 반환한다", func(t *testing.T) {
				got := getJSON[[]json.RawMessage](t, testServer(t, "testdata"), path+hundred)
				if len(got) != 100 {
					t.Errorf("got %d, want 100", len(got))
				}
			})
			t.Run("중복을 포함해 ID가 101개이면 400을 반환한다", func(t *testing.T) {
				get(t, testServer(t, "testdata"), path+hundred+","+api.id, 400)
			})
			t.Run("ID 목록을 생략하면 400을 반환한다", func(t *testing.T) { get(t, testServer(t, "testdata"), api.path, 400) })
			t.Run("ID 목록에 빈 항목이 있으면 400을 반환한다", func(t *testing.T) { get(t, testServer(t, "testdata"), path+api.id+",", 400) })
		})
	}
}
