package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	err := fmt.Errorf("load config: %w", os.ErrNotExist)
	fmt.Println(errors.Is(err, os.ErrNotExist), err == os.ErrNotExist)
}
