package validation

import (
	"errors"
	"strconv"
)

func Integer(field, value string) (int, error) {
	v, err := strconv.Atoi(value)
	if err != nil {
		return 0, errors.New(field + " harus berupa angka")
	}
	if v < 0 {
		return 0, errors.New(field + " tidak boleh negatif")
	}
	return v, nil
}

func Type(value string) (string, error) {
	switch value {
	case "pcs", "box", "ikat", "pack":
		return value, nil
	default:
		return value, errors.New("Type harus pcs | box | ikat | pack")
	}
}
