package invindex

import (
	"cmp"
	"itemsim-server/internal/common/search"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestSearch(t *testing.T) {
	for _, tt := range []struct{ name, text, query, highlight string }{
		{"초성이 반복되면 서로 다른 글자에 순서대로 대응한다", "가구", "ㄱㄱ", "11"},
		{"같은 위치를 두 초성에 중복 사용하지 않는다", "가", "ㄱㄱ", ""},
		{"검색어와 글자 순서가 반대이면 제외한다", "나가", "ㄱㄴ", ""},
		{"떨어진 글자의 초성이 일치하면 해당 글자만 강조한다", "아케인셰이드", "ㅇㅅ", "100100"},
		{"마지막 초성 히읗도 한글 음절과 일치한다", "하늘", "ㅎ", "10"},
		{"입력 중인 복합 모음의 첫 모음으로도 검색한다", "크리스탈 웬투스", "크리우", "11000100"},
		{"마지막 받침을 다음 글자의 초성으로 해석하면 두 글자를 모두 강조한다", "아르바이트", "아방", "10110"},
		{"같은 항목이 완성형과 받침 분리로 모두 일치하면 먼저 시작하는 결과만 반환한다", "하한나", "한", "101"},
		{"영문 대소문자를 구분하지 않고 공백과 숫자를 포함해 글자별로 강조한다", "Ab 한2글", "a ㅎ2", "101110"},
		{"빈 검색어는 결과를 반환하지 않는다", "모자", "", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := NewSearcher[string](1)
			s.Add(tt.text, tt.text)
			got := s.Search(tt.query, 10, strings.Compare, nil)
			if tt.highlight == "" {
				if len(got) != 0 {
					t.Fatalf("unexpected matches: %v", got)
				}
				return
			}
			want := []search.Result[string]{{Item: tt.text, Text: tt.text, Highlight: tt.highlight}}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %v, want %v", got, want)
			}
		})
	}
}

func TestSearchLimit(t *testing.T) {
	for _, tt := range []struct {
		name  string
		limit int
		want  []int
	}{
		{"첫 매칭 위치가 빠른 항목부터 반환하고 위치가 같으면 지정한 ID 순서를 따른다", 5, []int{3, 5, 1}},
		{"필터를 통과한 항목 중 상위 결과만 지정한 개수만큼 반환한다", 2, []int{3, 5}},
		{"개수 제한이 0이면 결과를 반환하지 않는다", 0, []int{}},
		{"개수 제한이 음수이면 결과를 반환하지 않는다", -1, []int{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := NewSearcher[int](4)
			s.Add(1, "흰 모자")
			s.Add(5, "모자")
			s.Add(2, "모자")
			s.Add(3, "모자")
			got := s.Search("모자", tt.limit, cmp.Compare[int], func(id int) bool { return id != 2 })
			ids := make([]int, len(got))
			for i, r := range got {
				ids[i] = r.Item
			}
			if !slices.Equal(ids, tt.want) {
				t.Fatalf("got %v, want %v", ids, tt.want)
			}
		})
	}
	t.Run("매칭 위치가 같으면 입력 순서보다 지정한 비교 기준을 우선한다", func(t *testing.T) {
		s := NewSearcher[string](2)
		s.Add("모자 가", "모자 가")
		s.Add("모자 나", "모자 나")
		reverse := func(a, b string) int { return strings.Compare(b, a) }
		if got := s.Search("모자", 1, reverse, nil); len(got) != 1 || got[0].Item != "모자 나" {
			t.Fatal(got)
		}
	})
	t.Run("비교 기준이 없으면 매칭 위치가 같은 항목은 입력 순서를 따른다", func(t *testing.T) {
		s := NewSearcher[int](2)
		s.Add(9, "모자")
		s.Add(1, "모자")
		if got := s.Search("모자", 2, nil, nil); len(got) != 2 || got[0].Item != 9 || got[1].Item != 1 {
			t.Fatal(got)
		}
	})
	t.Run("비어 있는 색인에서는 일치하는 항목이 없다", func(t *testing.T) {
		if got := NewSearcher[int](0).Search("ㄱ", 1, cmp.Compare[int], nil); len(got) > 0 {
			t.Fatal(got)
		}
	})
}

// Use literal and initial-consonant queries so the oracle needs no Hangul decomposition code.
func FuzzSearch(f *testing.F) {
	f.Add("가구|가|가나구|구구", "ㄱㄱ", uint8(2))
	f.Add("나AB가|a가|A하|가하", "aㅎ", uint8(4))
	f.Fuzz(func(t *testing.T, corpus, input string, n uint8) {
		if len(corpus) > 256 || len(input) > 32 {
			return
		}
		alphabet := []rune("abAB01 가구나라하")
		queries := []rune("abAB01 ㄱㄴㄹㅎ")
		project := func(value string, alphabet []rune) string {
			return strings.Map(func(r rune) rune {
				if slices.Contains(alphabet, r) {
					return r
				}
				return alphabet[int(r)%len(alphabet)]
			}, value)
		}
		query := project(input, queries)
		names := strings.Split(corpus, "|")
		s := NewSearcher[int](len(names))
		initials := strings.NewReplacer("가", "ㄱ", "구", "ㄱ", "나", "ㄴ", "라", "ㄹ", "하", "ㅎ")
		var want []search.Result[int]
		for i, name := range names {
			name = project(name, alphabet)
			s.Add(i, name)
			if query == "" {
				continue
			}
			text := initials.Replace(strings.ToLower(name))
			mask := []byte(strings.Repeat("0", len([]rune(text))))
			remaining := []rune(strings.ToLower(query))
			for j, r := range []rune(text) {
				if r == remaining[0] {
					mask[j] = '1'
					remaining = remaining[1:]
					if len(remaining) == 0 {
						want = append(want, search.Result[int]{Item: i, Text: name, Highlight: string(mask)})
						break
					}
				}
			}
		}
		slices.SortStableFunc(want, func(a, b search.Result[int]) int {
			start := func(r search.Result[int]) int {
				return len(string([]rune(r.Text)[:strings.IndexByte(r.Highlight, '1')]))
			}
			return start(a) - start(b)
		})
		limit := int(n%12) + 1
		want = want[:min(len(want), limit)]
		if got := s.Search(query, limit, cmp.Compare[int], nil); !slices.Equal(got, want) {
			t.Fatalf("query %q: got %v, want %v", query, got, want)
		}
	})
}
