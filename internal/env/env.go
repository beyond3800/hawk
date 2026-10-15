package env

import (
	"fmt"
)

var current *Parser

func Load(path string) error {
	e := New(path)
	if err := e.Load(); err != nil {
		return err
	}
	current = e
	return nil
}

func Get(key string) (string, bool) {
	if current == nil {
		return "", false
	}
	return current.Get(key)
}

func Has(key string) bool {
	if current == nil {
		return false
	}
	return current.Has(key)
}

func Set(key, value string) {

	if current == nil {
		return
	}
	current.Set(key, value)
}

func Save() error {
	if current == nil {
		return fmt.Errorf("environment not loaded")
	}
	return current.Save()
}

func Bool(key string) bool {
	value, ok := Get(key)
	if !ok {
		return false
	}
	if value == "true" || value == "1" {
		return true
	}
	if value == "false" || value == "0" {
		return false
	}
	return false
}

