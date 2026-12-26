package application

import (
	"itemsim-server/internal/domain/gear"
	"itemsim-server/internal/domain/soul"
	"slices"
	"testing"
)

type searchGearRepository struct {
	gear.Repository
	items []gear.Gear
}

func (r searchGearRepository) FindAll() []gear.Gear { return r.items }

type searchSoulRepository struct {
	soul.Repository
	items []soul.Soul
}

func (r searchSoulRepository) FindAll() []soul.Soul { return r.items }

func TestSearchOrder(t *testing.T) {
	t.Run("장비는 먼저 일치하는 이름이 우선이며 시작 위치가 같으면 ID 오름차순이다", func(t *testing.T) {
		repo := searchGearRepository{items: []gear.Gear{{Id: 1, Name: "흰 모자"}, {Id: 3, Name: "모자"}, {Id: 2, Name: "모자 장식"}}}
		service := NewGearService(repo)
		got, err := service.SearchByName("모자", nil, 3)
		if err != nil {
			t.Fatal(err)
		}
		var ids []int
		for _, result := range got {
			ids = append(ids, result.Id)
		}
		if !slices.Equal(ids, []int{2, 3, 1}) {
			t.Errorf("ids = %v, want [2 3 1]", ids)
		}
	})
	t.Run("소울은 먼저 일치하는 이름이 우선이며 시작 위치가 같으면 ID 오름차순이다", func(t *testing.T) {
		repo := searchSoulRepository{items: []soul.Soul{{Id: 1, Name: "위대한 루시드"}, {Id: 3, Name: "루시드"}, {Id: 2, Name: "루시드의 소울"}}}
		service := NewSoulService(repo)
		got, err := service.SearchByName("루시드", nil, 3)
		if err != nil {
			t.Fatal(err)
		}
		var ids []int
		for _, result := range got {
			ids = append(ids, result.Id)
		}
		if !slices.Equal(ids, []int{2, 3, 1}) {
			t.Errorf("ids = %v, want [2 3 1]", ids)
		}
	})
}

func TestGearTypeSearchOrder(t *testing.T) {
	t.Run("지정한 종류에서 글자 기준으로 먼저 일치하는 장비를 고르고 동점이면 ID가 작은 장비를 고른다", func(t *testing.T) {
		service := NewGearService(searchGearRepository{items: []gear.Gear{
			{Id: 1, Name: "검", Type: 101},
			{Id: 2, Name: "AB검", Type: 100},
			{Id: 4, Name: "은검", Type: 100},
			{Id: 3, Name: "금검", Type: 100},
		}})
		got, err := service.SearchByName("검", new(100), 1)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || got[0].Id != 3 {
			t.Errorf("got %+v, want ID 3", got)
		}
	})
}

func TestNameSearchHighlight(t *testing.T) {
	for _, tt := range []struct{ name, text, query, want string }{
		{"영문과 한글이 섞여 있어도 문자마다 한 칸씩 강조한다", "Ab 한2글", "a ㅎ2", "101110"},
		{"입력 중인 복합 모음으로 찾은 음절을 강조한다", "크리스탈 웬투스", "크리우", "11000100"},
		{"받침을 다음 초성으로 분리하면 두 글자를 모두 강조한다", "아르바이트", "아방", "10110"},
		{"겹받침을 입력하는 도중에도 해당 음절을 강조한다", "닭 부적", "달", "1000"},
		{"완성된 음절과 받침 분리가 모두 일치하면 완성된 음절을 강조한다", "하한나", "한", "010"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			service := NewGearService(searchGearRepository{items: []gear.Gear{{Id: 1, Name: tt.text, Type: 100}}})
			got, err := service.SearchByName(tt.query, new(100), 1)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 1 || got[0].Highlight != tt.want {
				t.Errorf("got %+v, want highlight %q", got, tt.want)
			}
		})
	}
}
