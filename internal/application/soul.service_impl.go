package application

import (
	"cmp"
	"errors"
	"itemsim-server/internal/domain/soul"
	"slices"
)

type soulServiceImpl struct {
	soulRepository soul.Repository
	names          nameIndex[soul.Soul, bool]
}

func NewSoulService(soulRepository soul.Repository) SoulService {
	items := soulRepository.FindAll()
	slices.SortFunc(items, func(a, b soul.Soul) int { return cmp.Compare(a.Id, b.Id) })
	return &soulServiceImpl{
		soulRepository: soulRepository,
		names: newNameIndex(items,
			func(item soul.Soul) string { return item.Name },
			func(item soul.Soul) bool { return item.Magnificent },
		),
	}
}

func (s *soulServiceImpl) SearchByName(query string, magnificent *bool, limit int) ([]SoulSearchResult, error) {
	matches := s.names.search(query, magnificent, limit)
	results := make([]SoulSearchResult, matches.Len())
	for i := range results {
		entry := matches.At(i)
		results[i] = SoulSearchResult{
			Id:        entry.Item.Id,
			Name:      entry.Text,
			Highlight: highlight(entry.Text, matches.GetMatchOffsets(i)),
		}
	}
	return results, nil
}

func (s *soulServiceImpl) GetDataById(id int) (map[string]interface{}, error) {
	data, found := s.soulRepository.FindDataById(id)
	if !found {
		return nil, errors.New("not found")
	}
	return data, nil
}

func (s *soulServiceImpl) GetAllDataAsJson() (any, error) {
	data := s.soulRepository.FindAllDataAsJson()
	return data, nil
}
