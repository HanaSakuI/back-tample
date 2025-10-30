package config

import (
	"gopkg.in/yaml.v3"
	"os"
	"path/filepath"
)

var globalConfig *config

// 接入所有的配置
type config struct {
	App   appConfig   `yaml:"app"`
	Mysql mysqlConfig `yaml:"mysql"`
	Log   logConfig   `yaml:"log"`
	Jwt   jwtConfig   `yaml:"jwt"`
}

//子配置

type appConfig struct {
	Name string `yaml:"name"`
	Env  string `yaml:"env"`
	Port int    `yaml:"port"`
}

type mysqlConfig struct {
	DSN          string `yaml:"dsn"`
	MaxOpenConns int    `yaml:"max_open_conns"`
	MaxIdleConns int    `yaml:"max_idle_conns"`
}

type jwtConfig struct {
	Secret      string `yaml:"secret"`
	ExpireHours int    `yaml:"expire_hours"`
}

type logConfig struct {
	Dir        string `yaml:"dir"`
	Level      string `yaml:"level"`
	MaxSize    int    `yaml:"max_size"`
	MaxBackups int    `yaml:"max_backups"`
	MaxAge     int    `yaml:"max_age"`
	Compress   bool   `yaml:"compress"`
}

func InitConfig() {
	configPath := filepath.Join("config", "config.yaml")

	data, err := os.ReadFile(configPath)
	if err != nil {
		panic("config 文件读取失败" + err.Error())
	}

	var config config
	if err := yaml.Unmarshal(data, &config); err != nil {
		panic("config 文件解析失败" + err.Error())
	}

	globalConfig = &config

}

func GetConfig() *config {
	if globalConfig == nil {
		InitConfig()
	}
	return globalConfig
}
