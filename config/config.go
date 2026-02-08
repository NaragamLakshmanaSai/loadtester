package config

import (
	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/spf13/viper"
)

type Config struct {
	ServerAddress   string `mapstructure:"SERVER_ADDRESS"`
	MongodbUri      string `mapstructure:"MONGO_URI"`
	MongodbDatabase string `mapstructure:"MONGO_DATABASE"`
	RedisUri        string `mapstructure:"REDIS_URI"`
	AppEnv          string `mapstructure:"APP_ENV"`
}

func LoadConfig() (Config, error) {
	v := viper.New()

	// Read in environment variables that match
	v.BindEnv("SERVER_ADDRESS")
	v.BindEnv("MONGO_URI")
	v.BindEnv("MONGO_DATABASE")
	v.BindEnv("REDIS_URI")
	v.BindEnv("APP_ENV")
	v.AutomaticEnv()

	v.SetConfigName("config")
	v.SetConfigType("env")
	v.AddConfigPath(".")

	// Read the config file
	if err := v.ReadInConfig(); err != nil {
		return Config{}, err
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return Config{}, err
	}

	if err := cfg.Validate(); err != nil {
		panic(err)
	}

	return cfg, nil
}

func (config *Config) Validate() error {
	return validation.ValidateStruct(config,

		validation.Field(&config.ServerAddress),
		validation.Field(&config.MongodbUri),
		validation.Field(&config.MongodbDatabase),
		validation.Field(&config.RedisUri),
		validation.Field(&config.AppEnv),
	)

	// return nil
}
