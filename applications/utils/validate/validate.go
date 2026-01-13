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

func Integer64(field, value string) (int64, error) {
	v, err := strconv.ParseInt(value, 10, 64)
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
