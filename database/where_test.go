package database

import (
	"testing"
)

func TestWheresSql(t *testing.T) {
	setupTestDB(t)
	createJobTable(t)
	seedJob(t, 10)
	type Msg struct{
		Queue  string `json:"queue"`
		Statue string `json:"statue"`
		Job    string `json:"job"`
	}
	var data Msg
	err := HawkDB().Table("jobs").Where("queue","emails").Where("statue","pending").First(&data)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("data",data.Queue)
}