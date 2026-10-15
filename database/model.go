package database

import (
	_ "fmt"
	"reflect"
)

type Model struct {
	model   any
	builder *Builder
	UserID  string
}

func getstruck(dest any) reflect.Value{
	t := reflect.TypeOf(dest)

	sliceType := reflect.SliceOf(t)

	return reflect.New(sliceType)
}

func (m *Model) All() (any, error) {

	dest := getstruck(m.model)

	err := m.builder.Get(dest.Interface())
	if err != nil{
		return nil, err
	}
	return dest.Elem().Interface(), nil
}

func (m *Model) Find(id int) (any, error){
	
	t := reflect.TypeOf(m.model)
	dest := reflect.New(t)
	err := m.builder.Where("id", id).First(dest.Interface())
	if err != nil{
		return nil, err
	}
	return dest.Elem().Interface(), nil
}

func (m *Model) FindByColumn(column, value string) (any, error){
	dest := getstruck(m.model)
	err := m.builder.Where(column, value).Get(dest.Interface())
	if err != nil{
		return nil, err
	}
	return dest.Elem().Interface(), nil
}

// func (m *Model) HasMany(related any, foreignId ...string) (*Builder, error){

	// parentTableName, ok := validModel(m.model)
// 	if !ok {
// 		return nil, fmt.Errorf("model must implement TableName() string")
// 	}
// 	relatedTableName, ok := validModel(related)
// 	if !ok {
// 		return nil, fmt.Errorf("model must implement TableName() string")
// 	}
	
// 	return nil
// }