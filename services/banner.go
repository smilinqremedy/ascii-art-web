package services

import (
	"errors"
	"os"
)

func LoadBanner(name string) ([]byte, error) {

	switch name {

	case "standard":
	case "shadow":
	case "thinkertoy":

	default:
		return nil, errors.New("invalid banner")
	}

	path := "banners/" + name + ".txt"

	content, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.New("banner not found")
	}

	return content, nil
}