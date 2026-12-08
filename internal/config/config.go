package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	URL      string `json:"db_url"`
	Username string `json:"current_user_name"`
}

func getConfigFile() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	_, err = os.Stat(home + "/.gatorconfig.json")
	if os.IsNotExist(err) {
		return "", err
	}

	return home + "/.gatorconfig.json", nil
}

func Read() (Config, error) {
	home, err := getConfigFile()
	if err != nil {
		return Config{}, err
	}

	body, err := os.ReadFile(home)
	if err != nil {
		return Config{}, err
	}

	var data Config
	err = json.Unmarshal(body, &data)
	if err != nil {
		return Config{}, err
	}
	return data, nil

}

func (data *Config) SetUser(user string) error {
	home, err := getConfigFile()
	if err != nil {
		return err
	}

	data.Username = user
	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}

	err = os.WriteFile(home, jsonData, 0644)
	if err != nil {
		return err
	}

	return nil
}
