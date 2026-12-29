package UserVisibilities

import (
	"github.com/superg3m/stoic-go/Core/ORM"
	"reflect"
)

func (model *UserVisibilities) CanCreate() []string {
    var errors []string = nil
	return errors
}

func (model *UserVisibilities) CanRead() []string {
    var errors []string = nil
	return errors
}

func (model *UserVisibilities) CanUpdate() []string {
    var errors []string = nil
	return errors
}

func (model *UserVisibilities) CanDelete() []string {
    var errors []string = nil
	return errors
}

func (model *UserVisibilities) Create() ORM.CrudReturn {
	return ORM.Create(model, model.DB)
}

func (model *UserVisibilities) Read() ORM.CrudReturn {
	return ORM.Read(model, model.DB)
}

func (model *UserVisibilities) Update() ORM.CrudReturn {
	return ORM.Update(model, model.DB)
}

func (model *UserVisibilities) Delete() ORM.CrudReturn {
	return ORM.Delete(model, model.DB)
}

func (model *UserVisibilities) SetCache() {
	*cache = *model
}

func (model *UserVisibilities) GetCacheDiff() []string {
	if cache.DB == nil {
		cache = New()
	}

	var mismatchedFields []string

	v1 := reflect.ValueOf(*model)
	v2 := reflect.ValueOf(*cache)
	t := v1.Type()

	for i := 0; i < v1.NumField(); i++ {
		f1 := v1.Field(i)
		f2 := v2.Field(i)

		if !reflect.DeepEqual(f1.Interface(), f2.Interface()) {
			mismatchedFields = append(mismatchedFields, t.Field(i).Name)
		}
	}

	return mismatchedFields
}

var _ ORM.InterfaceCRUD = &UserVisibilities{}
var cache = new(UserVisibilities)