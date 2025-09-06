package config

import (
	"gopkg.in/yaml.v2"
	"os"
)

type LocalServerConfig struct {
	ServerConfig ServerConfig `yaml:"local_server"`
	MainAddress  string       `yaml:"main_address"`
}

func LoadLocalConfig(configPath string) (LocalServerConfig, error) {
	var config LocalServerConfig
	data, err := os.Open(configPath)
	if err != nil {
		return LocalServerConfig{}, err
	}
	fileInfo, err := data.Stat()
	if err != nil {
		return LocalServerConfig{}, err
	}
	configData := make([]byte, fileInfo.Size())
	_, err = data.Read(configData)
	if err != nil {
		return LocalServerConfig{}, err
	}
	err = yaml.Unmarshal(configData, &config)
	if err != nil {
		return LocalServerConfig{}, err
	}
	return config, nil
}
