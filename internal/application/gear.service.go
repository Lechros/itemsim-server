package application

type GearService interface {
	SearchByName(query string, gearType *int, limit int) ([]GearSearchResult, error)

	GetDataById(id int) (map[string]interface{}, error)

	GetAllDataById(ids []int) ([]map[string]interface{}, error)

	GetHashById(id int) (string, error)

	GetAllHashesById(ids []int) ([]string, error)

	GetIconOriginById(id int) ([2]int, error)

	GetAllIconOriginsById(ids []int) ([]*[2]int, error)
}

type GearSearchResult struct {
	Id        int    `json:"id"`
	Name      string `json:"name"`
	Icon      string `json:"icon"`
	Highlight string `json:"highlight"`
}
