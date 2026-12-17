package inmemory

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"itemsim-server/internal/config"
	"itemsim-server/internal/domain/gear"
	"itemsim-server/internal/infrastructure/file"
)

type gearRepository struct {
	dataMap       map[int]map[string]interface{}
	dataHashMap   map[int]string
	iconOriginMap map[int][2]int
}

func NewGearRepository(config *config.Config) (gear.Repository, error) {
	dataMap := map[int]map[string]interface{}{}
	dataHashMap := map[int]string{}
	iconOriginMap := map[int][2]int{}

	if err := file.ReadJson(config.GetFilePath("gear.json"), &dataMap); err != nil {
		return nil, err
	}

	if err := file.ReadJson(config.GetFilePath("gear-icon-origin.json"), &iconOriginMap); err != nil {
		return nil, err
	}

	for id, data := range dataMap {
		kind, ok := data["type"].(float64)
		if !ok || kind <= 0 || float64(int(kind)) != kind {
			return nil, fmt.Errorf("gear %d: invalid type", id)
		}
		b, err := json.Marshal(data)
		if err != nil {
			return nil, err
		}
		hash := sha256.Sum256(b)
		dataHashMap[id] = hex.EncodeToString(hash[:])
	}

	return &gearRepository{
		dataMap:       dataMap,
		dataHashMap:   dataHashMap,
		iconOriginMap: iconOriginMap,
	}, nil
}

func (r *gearRepository) FindAll() []gear.Gear {
	var gears = make([]gear.Gear, len(r.dataMap))
	i := 0
	for id, data := range r.dataMap {
		gears[i] = gear.Gear{
			Id:   id,
			Type: int(data["type"].(float64)),
			Name: data["name"].(string),
			Icon: data["icon"].(string),
			Data: data,
		}
		i++
	}
	return gears
}

func (r *gearRepository) Count() int {
	return len(r.dataMap)
}

func (r *gearRepository) FindDataById(id int) (map[string]interface{}, bool) {
	data, ok := r.dataMap[id]
	return data, ok
}

func (r *gearRepository) FindAllDataById(ids []int) ([]map[string]interface{}, error) {
	var result = make([]map[string]interface{}, len(ids))
	for i, id := range ids {
		data, found := r.dataMap[id]
		if !found {
			return nil, errors.New("not found")
		}
		result[i] = data
	}
	return result, nil
}

func (r *gearRepository) FindHashById(id int) (string, bool) {
	data, ok := r.dataHashMap[id]
	return data, ok
}

func (r *gearRepository) FindAllHashesById(ids []int) ([]string, error) {
	var result = make([]string, len(ids))
	for i, id := range ids {
		data, found := r.dataHashMap[id]
		if !found {
			return nil, errors.New("not found")
		}
		result[i] = data
	}
	return result, nil
}

func (r *gearRepository) FindIconOriginById(id int) ([2]int, bool) {
	origin, ok := r.iconOriginMap[id]
	return origin, ok
}

func (r *gearRepository) FindAllIconOriginsById(ids []int) []*[2]int {
	result := make([]*[2]int, len(ids))
	for i, id := range ids {
		origin, found := r.iconOriginMap[id]
		if found {
			result[i] = &origin
		}
	}
	return result
}
