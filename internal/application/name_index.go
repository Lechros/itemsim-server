package application

import (
	"unicode/utf8"

	"github.com/Lechros/HangulSearch/go"
)

// nameIndex는 전체 이름 색인과 같은 입력 순서를 유지하는 그룹별 색인이다.
type nameIndex[T any, K comparable] struct {
	all     *hangulsearch.Searcher[T]
	byGroup map[K]*hangulsearch.Searcher[T]
}

func newNameIndex[T any, K comparable](items []T, name func(T) string, group func(T) K) nameIndex[T, K] {
	groups := make(map[K][]T)
	for _, item := range items {
		key := group(item)
		groups[key] = append(groups[key], item)
	}

	byGroup := make(map[K]*hangulsearch.Searcher[T], len(groups))
	for key, members := range groups {
		byGroup[key] = hangulsearch.New(members, name)
	}
	return nameIndex[T, K]{all: hangulsearch.New(items, name), byGroup: byGroup}
}

func (idx *nameIndex[T, K]) search(query string, group *K, limit int) hangulsearch.SearchResults[T] {
	searcher := idx.all
	if group != nil {
		searcher = idx.byGroup[*group]
	}
	if searcher == nil || limit <= 0 {
		return hangulsearch.SearchResults[T]{}
	}
	return searcher.SearchWithOptions(query, hangulsearch.SearchOptions{
		MaxResults:          limit,
		ResultOrder:         hangulsearch.FirstMatchOffset,
		MatchChoseong:       true,
		CompositionMode:     hangulsearch.Dubeolsik,
		IncludeMatchOffsets: true,
	})
}

func highlight(text string, offsets []uint16) string {
	mask := make([]byte, utf8.RuneCountInString(text))
	for i := range mask {
		mask[i] = '0'
	}
	for _, offset := range offsets {
		mask[offset] = '1'
	}
	return string(mask)
}
