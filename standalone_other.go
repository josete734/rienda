//go:build !linux

package main

import (
	"context"
	"errors"
)

func standalone(context.Context) (driver, func(string), func(), error) {
	return nil, nil, nil, errors.New("Open the Rienda desktop app to start the native bridge")
}
