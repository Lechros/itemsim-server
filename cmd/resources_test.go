package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

const resources = "../resources"

func readResource[T any](t *testing.T, file string) T {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var data T
	if err = json.Unmarshal(b, &data); err != nil {
		t.Fatalf("%s: %v", file, err)
	}
	return data
}

func TestResources(t *testing.T) {
	t.Run("배포할 모든 JSON 리소스를 읽을 수 있다", func(t *testing.T) {
		paths, err := filepath.Glob(filepath.Join(resources, "*.json"))
		if err != nil || len(paths) == 0 {
			t.Fatalf("리소스 파일 목록: %v, %v", paths, err)
		}
		for _, path := range paths {
			b, err := os.ReadFile(path)
			if err != nil || !json.Valid(b) {
				t.Errorf("%s: JSON 읽기 실패 (%v)", path, err)
			}
		}
	})
	t.Run("장비 ID가 키와 일치하고 검색에 필요한 이름과 아이콘과 종류가 존재한다", func(t *testing.T) {
		gears := readResource[map[int]struct {
			ID         int
			Name, Icon string
			Type       int
		}](t, resources+"/gear.json")
		if len(gears) == 0 {
			t.Fatal("장비 목록이 비어 있음")
		}
		for id, g := range gears {
			if id != g.ID || g.Name == "" || g.Icon == "" || g.Type <= 0 {
				t.Errorf("%d: %+v", id, g)
			}
		}
	})
	t.Run("장비에 지정된 세트 ID로 세트 정보를 찾을 수 있다", func(t *testing.T) {
		gears := readResource[map[int]struct{ Attributes struct{ SetItemID int } }](t, resources+"/gear.json")
		sets := readResource[map[int]struct {
			Name    string
			ItemIDs []int
		}](t, resources+"/set-item.json")
		for id, g := range gears {
			if key := g.Attributes.SetItemID; key != 0 {
				if set := sets[key]; set.Name == "" || len(set.ItemIDs) == 0 {
					t.Errorf("장비 %d의 세트 %d 누락", id, key)
				}
			}
		}
	})
	t.Run("소울에는 이름과 종류에 맞는 옵션이 존재한다", func(t *testing.T) {
		souls := readResource[map[int]struct {
			Name        string
			Magnificent bool
			Option      map[string]any
			Options     []map[string]any
		}](t, resources+"/soul.json")
		if len(souls) == 0 {
			t.Fatal("소울 목록이 비어 있음")
		}
		for id, s := range souls {
			if s.Name == "" || (s.Magnificent && len(s.Options) == 0) || (!s.Magnificent && len(s.Option) == 0) {
				t.Errorf("소울 %d의 이름 또는 옵션 누락", id)
			}
		}
	})
	t.Run("모든 아이콘 원점은 두 개의 정수 좌표로 구성된다", func(t *testing.T) {
		for _, name := range []string{"gear-icon-origin.json", "gear-raw-icon-origin.json", "item-icon-origin.json", "item-raw-icon-origin.json"} {
			origins := readResource[map[string][]*int](t, resources+"/"+name)
			if len(origins) == 0 {
				t.Fatalf("%s: 원점 목록이 비어 있음", name)
			}
			for id, xy := range origins {
				if len(xy) != 2 || xy[0] == nil || xy[1] == nil {
					t.Errorf("%s: %s 좌표 오류", name, id)
				}
			}
		}
	})
	t.Run("배포 리소스로 서버를 시작하고 장비와 소울을 이름으로 검색할 수 있다", func(t *testing.T) {
		server := testServer(t, resources)
		for _, api := range []string{"gears", "souls"} {
			if len(searchIDs(t, server, "/"+api+"/search?query=ㅇ")) == 0 {
				t.Errorf("%s 검색 결과 누락", api)
			}
		}
	})
}
