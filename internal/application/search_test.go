package application

import (
	"itemsim-server/internal/common/search/invindex"
	"itemsim-server/internal/domain/gear"
	"itemsim-server/internal/domain/soul"
	"slices"
	"testing"
)

func TestSearchOrder(t *testing.T) {
	t.Run("장비는 먼저 일치하는 이름이 우선이며 시작 위치가 같으면 ID 오름차순이다", func(t *testing.T) {
		index := invindex.NewSearcher[gear.Gear](3)
		for _, g := range []gear.Gear{{Id: 1, Name: "흰 모자"}, {Id: 3, Name: "모자"}, {Id: 2, Name: "모자 장식"}} {
			index.Add(g, g.Name)
		}
		service := gearServiceImpl{searcher: index}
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
		index := invindex.NewSearcher[soul.Soul](3)
		for _, s := range []soul.Soul{{Id: 1, Name: "위대한 루시드"}, {Id: 3, Name: "루시드"}, {Id: 2, Name: "루시드의 소울"}} {
			index.Add(s, s.Name)
		}
		service := soulServiceImpl{searcher: index}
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
