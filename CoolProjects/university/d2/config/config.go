package config

import (
	"gopkg.in/yaml.v2"
	"os"
)

type ServerConfig struct {
	Port         int    `yaml:"port"`
	ServerNumber int    `yaml:"server_number"`
	Address      string `yaml:"address"`
	Dsn          string `yaml:"dsn"`
	DBName       string `yaml:"dbname"`
}

type GlobalConfig struct {
	MainServer   ServerConfig   `yaml:"main_server"`
	LocalServers []ServerConfig `yaml:"local_servers"`
}

func LoadConfig(configPath string) (*GlobalConfig, error) {
	var config GlobalConfig
	data, err := os.Open(configPath)
	if err != nil {
		return nil, err
	}
	fileInfo, err := data.Stat()
	if err != nil {
		return nil, err
	}
	configData := make([]byte, fileInfo.Size())
	_, err = data.Read(configData)
	if err != nil {
		return nil, err
	}
	err = yaml.Unmarshal(configData, &config)
	if err != nil {
		return nil, err
	}
	return &config, nil
}
