package oasisutils

import "fmt"

type DecNotFoundError struct {
	Key string
}

func (e DecNotFoundError) Error() string {
	return fmt.Sprintf("no oasismath.Dec at key (%s)", e.Key)
}
