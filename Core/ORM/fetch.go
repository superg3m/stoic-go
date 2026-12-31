package ORM

import (
	"github.com/superg3m/stoic-go/Core/Utility"
)

func Fetch[T InterfaceCRUD](sql string, bindParams ...any) (T, error) {
	var temp T
	db := getDatabase(temp)
	dest := Utility.NewUnderlyingType[T]()

	err := db.Get(dest, sql, bindParams...)
	if err != nil {
		dest.SetCache()
	}

	return dest, err
}

func FetchAll[T InterfaceCRUD](sql string, bindParams ...any) ([]T, error) {
	var temp T
	db := getDatabase(temp)

	var results []T
	err := db.Select(&results, sql, bindParams...)
	if err != nil {
		for _, result := range results {
			result.SetCache()
		}
	}

	return results, err
}
