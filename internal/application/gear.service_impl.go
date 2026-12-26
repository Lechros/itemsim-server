package application

import (
	"cmp"
	"errors"
	"itemsim-server/internal/domain/gear"
	"slices"
)

type gearServiceImpl struct {
	gearRepository gear.Repository
	names          nameIndex[gear.Gear, int]
}

func NewGearService(gearRepository gear.Repository) GearService {
	items := gearRepository.FindAll()
	slices.SortFunc(items, func(a, b gear.Gear) int { return cmp.Compare(a.Id, b.Id) })
	return &gearServiceImpl{
		gearRepository: gearRepository,
		names: newNameIndex(items,
			func(item gear.Gear) string { return item.Name },
			func(item gear.Gear) int { return item.Type },
		),
	}
}

func (s *gearServiceImpl) SearchByName(query string, gearType *int, limit int) ([]GearSearchResult, error) {
	if gearType != nil && *gearType <= 0 {
		return []GearSearchResult{}, errors.New("invalid type")
	}
	matches := s.names.search(query, gearType, limit)
	results := make([]GearSearchResult, matches.Len())
	for i := range results {
		entry := matches.At(i)
		results[i] = GearSearchResult{
			Id:        entry.Item.Id,
			Name:      entry.Text,
			Icon:      entry.Item.Icon,
			Highlight: highlight(entry.Text, matches.GetMatchOffsets(i)),
		}
	}
	return results, nil
}

func (s *gearServiceImpl) GetDataById(id int) (map[string]interface{}, error) {
	data, found := s.gearRepository.FindDataById(id)
	if !found {
		return nil, errors.New("not found")
	}
	return data, nil
}

func (s *gearServiceImpl) GetAllDataById(ids []int) ([]map[string]interface{}, error) {
	data, err := s.gearRepository.FindAllDataById(ids)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (s *gearServiceImpl) GetHashById(id int) (string, error) {
	data, found := s.gearRepository.FindHashById(id)
	if !found {
		return "", errors.New("not found")
	}
	return data, nil
}

func (s *gearServiceImpl) GetAllHashesById(ids []int) ([]string, error) {
	data, err := s.gearRepository.FindAllHashesById(ids)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (s *gearServiceImpl) GetIconOriginById(id int) ([2]int, error) {
	origin, found := s.gearRepository.FindIconOriginById(id)
	if !found {
		return [2]int{}, errors.New("not found")
	}
	return origin, nil
}

func (s *gearServiceImpl) GetAllIconOriginsById(ids []int) ([]*[2]int, error) {
	data := s.gearRepository.FindAllIconOriginsById(ids)
	return data, nil
}
