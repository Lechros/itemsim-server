package soul

type Repository interface {
	FindAll() []Soul

	FindDataById(id int) (map[string]interface{}, bool)

	FindAllDataAsJson() any
}
