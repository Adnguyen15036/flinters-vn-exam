package config

import (
	"log"

	"github.com/spf13/viper"
)

// Config struct
var Config *Configuration

type Configuration struct {
	Application ApplicationConfiguration
}

type ApplicationConfiguration struct {
	FileDataLocation string `mapstructure:"file_data_location"`
}

func Init(configPath string) {
	var configuration *Configuration
	viper.SetConfigFile(configPath)
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Error reading config file, %s", err)
	}

	err := viper.Unmarshal(&configuration)
	if err != nil {
		log.Fatalf("Unable to decode into struct, %v", err)
	}
	Config = configuration
}

// GetConfig helps you to get configuration data
func GetConfig() *Configuration {
	return Config
}
