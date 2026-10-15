package database

import (
	"database/sql"
	"fmt"

	schema "github.com/beyond3800/hawk/database/schema"
)


type DB struct {
    Conn *sql.DB
}

var instance *DB

func SetInstance(db *DB) {
	if db == nil {
        panic("attempted to register a nil database instance")
    }

    instance = db
}
func resetDB() {
    instance = nil
}

func HawkDB() *DB {
	return instance
}

func (db *DB) Schema() *schema.Schema {
	return &schema.Schema{
		Db: db.Conn,
	}
}

func validModel (model any) (string, bool){
	m, ok := model.(interface {
		TableName() string
	})
	return m.TableName(), ok
}
func (db *DB) Model(model any) (*Model, error) {
	tableName, ok := validModel(model)
	if !ok {
		return nil, fmt.Errorf("model must implement TableName() string")
	}
	return &Model{
		model:   model,
		builder: db.Table(tableName),
	}, nil
}

