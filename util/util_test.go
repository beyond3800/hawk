package util

import (
	"fmt"
	"testing"
)


func TestToSnake(t *testing.T) {
	word := "UserPotTestOk"
	fmt.Println(ToSnake(word))
	
}