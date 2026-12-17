package invindex

import (
	"reflect"
	"testing"
)

func TestIntersect(t *testing.T) {
	for _, tt := range []struct {
		name  string
		lists [][]indexPosition
		want  []indexPositions
	}{
		{"첫 글자가 같은 항목에 반복되면 첫 위치만 남긴다", [][]indexPosition{{{0, 1}, {0, 4}, {1, 2}}}, []indexPositions{{0, []int{1}}, {1, []int{2}}}},
		{"첫 글자가 없으면 뒤에 일치하는 글자가 있어도 결과가 없다", [][]indexPosition{nil, {{0, 1}}}, []indexPositions{}},
		{"다음 글자가 없으면 이전 후보를 모두 제외한다", [][]indexPosition{{{0, 1}}, nil}, []indexPositions{}},
		{"글자가 서로 다른 항목에 있으면 연결하지 않는다", [][]indexPosition{{{0, 1}}, {{1, 2}}}, []indexPositions{}},
		{"다음 글자가 앞이나 같은 위치에만 있으면 제외한다", [][]indexPosition{{{1, 4}}, {{1, 2}, {1, 4}}}, []indexPositions{}},
		{"여러 항목에서 이전 글자 다음에 처음 나타난 위치를 선택한다", [][]indexPosition{
			{{0, 2}, {0, 3}, {1, 3}, {2, 1}, {3, 5}}, {{0, 2}, {0, 4}, {0, 5}, {1, 2}, {2, 3}, {3, 6}},
		}, []indexPositions{{0, []int{2, 4}}, {2, []int{1, 3}}, {3, []int{5, 6}}}},
		{"세 번째 글자도 앞선 두 글자와 같은 항목의 마지막 위치 뒤에 있어야 한다", [][]indexPosition{
			{{0, 1}, {1, 2}, {2, 1}}, {{0, 3}, {1, 4}, {2, 4}}, {{0, 2}, {0, 3}, {0, 5}, {1, 3}, {2, 6}},
		}, []indexPositions{{0, []int{1, 3, 5}}, {2, []int{1, 4, 6}}}},
		{"후보가 사라진 뒤에는 다음 글자가 일치해도 결과가 없다", [][]indexPosition{{{0, 1}}, {{1, 2}}, {{1, 3}}}, []indexPositions{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			set := newIndexPositionSet()
			if set.IsEmpty() {
				t.Fatal("첫 글자를 검사하기 전에 검색을 종료함")
			}
			for _, list := range tt.lists {
				branch := set.Intersection(list)
				set.Intersect(list)
				if !reflect.DeepEqual(branch.Infos(), set.Infos()) {
					t.Fatalf("새 교집합 %v, 기존 집합 갱신 결과 %v", branch.Infos(), set.Infos())
				}
			}
			if got := set.Infos(); !reflect.DeepEqual(got, tt.want) || set.IsEmpty() != (len(tt.want) == 0) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIntersection(t *testing.T) {
	t.Run("같은 접두사에서 서로 다른 글자를 이어 검색해도 기존 검색 결과가 바뀌지 않는다", func(t *testing.T) {
		prefix := newIndexPositionSet()
		for i := 0; i < 3; i++ {
			prefix.Intersect([]indexPosition{{0, i}})
		}
		a := prefix.Intersection([]indexPosition{{0, 4}})
		b := prefix.Intersection([]indexPosition{{0, 5}})
		for _, tt := range []struct {
			set  *indexPositionSet
			want []int
		}{
			{prefix, []int{0, 1, 2}}, {a, []int{0, 1, 2, 4}}, {b, []int{0, 1, 2, 5}},
		} {
			if got := tt.set.Infos(); !reflect.DeepEqual(got, []indexPositions{{0, tt.want}}) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		}
	})
}

func TestUnion(t *testing.T) {
	t.Run("합칠 검색 결과가 없으면 빈 집합을 반환한다", func(t *testing.T) {
		if !Union().IsEmpty() || !Union(newIndexPositionSet(), newIndexPositionSet()).IsEmpty() {
			t.Error("빈 결과의 합집합이 비어 있지 않음")
		}
	})
	t.Run("검색 경로가 하나뿐이면 모든 항목을 그대로 반환한다", func(t *testing.T) {
		a := newIndexPositionSet()
		a.Intersect([]indexPosition{{0, 1}, {1, 3}})
		want := []indexPositions{{0, []int{1}}, {1, []int{3}}}
		if got := Union(a).Infos(); !reflect.DeepEqual(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})
	t.Run("한 글자와 여러 글자의 검색 결과를 항목 순으로 합치고 중복은 한 번만 반환한다", func(t *testing.T) {
		a, b := newIndexPositionSet(), newIndexPositionSet()
		a.Intersect([]indexPosition{{0, 1}, {2, 4}})
		b.Intersect([]indexPosition{{1, 2}, {2, 1}})
		b.Intersect([]indexPosition{{1, 3}, {2, 3}})
		want := []indexPositions{{0, []int{1}}, {1, []int{2, 3}}, {2, []int{1, 3}}}
		if got := Union(a, b).Infos(); !reflect.DeepEqual(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})
}
