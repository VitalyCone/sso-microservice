package config

import (
	"flag"
	"os"
	"time"
	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct{
	Env string `yaml:"env" env-default:"local"`
	StoragePass string `yaml:"storage_path" env-required:"true"`
	TokenTtl time.Duration `yaml:"token_ttl" env-required:"true"`
	GRPC GRPCConfig `yaml:"grpc"`
	REST RESTConfig `yaml:"rest"`
}

type GRPCConfig struct{
	Port int `yaml:"port"`
	Timeout time.Duration `yaml:"timeout"`
}

type RESTConfig struct{
	Port int `yaml:"port"`
	Timeout time.Duration `yaml:"timeout"`
}

func MustLoad() *Config{
	configPath := fetchConfigPath()
	if configPath == ""{
		panic("config path is empty")
	}
	if _, err := os.Stat(configPath); os.IsNotExist(err){
		panic("config path does not exist: " + configPath)
	}

	var cfg Config

	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil{
		panic("failed to read config: " + err.Error())
	}

	return &cfg
}

func MustLoadByPath(configPath string) *Config{
	if configPath == ""{
		panic("config path is empty")
	}
	if _, err := os.Stat(configPath); os.IsNotExist(err){
		panic("config path does not exist: " + configPath)
	}

	var cfg Config

	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil{
		panic("failed to read config: " + err.Error())
	}
	
	return &cfg
}

func fetchConfigPath() string{
	var res string

	flag.StringVar(&res, "config", "", "path to config file")
	flag.Parse()

	if res == ""{
		res = os.Getenv("CONFIG_PATH")
	}
	return res
}