package config

import (
	"encoding/json"
	"errors"
	"os"
)

type NutstoreCredentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func LoadNutstore() (NutstoreCredentials, error) {
	path, err := file("nutstore.json")
	if err != nil {
		return NutstoreCredentials{}, err
	}
	b, err := readFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return NutstoreCredentials{}, errors.New("not logged in to Nutstore; run zlib nutstore login")
	}
	if err != nil {
		return NutstoreCredentials{}, err
	}
	var c NutstoreCredentials
	if err := json.Unmarshal(b, &c); err != nil {
		return c, err
	}
	if c.Email == "" || c.Password == "" {
		return c, errors.New("incomplete Nutstore login; run zlib nutstore login")
	}
	return c, nil
}

func SaveNutstore(c NutstoreCredentials) error {
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	path, err := file("nutstore.json")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, b)
}

func RemoveNutstore() (bool, error) {
	path, err := file("nutstore.json")
	if err != nil {
		return false, err
	}
	err = removeFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}
