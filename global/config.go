package global

import (
	"github.com/shanhuayuan/database"
	"github.com/spf13/viper"
)

type AppConfig struct {
	Mode string
	Port string
}

type Config struct {
	App AppConfig

	Database struct {
		Sql database.StoreConfig
	}
}

func loadDefaultConfig() (*Config, error) {
	config := new(Config)

	viper.SetConfigFile("./global/config.yaml")

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	if err := viper.Unmarshal(config); err != nil {
		return nil, err
	}

	return config, nil
}
