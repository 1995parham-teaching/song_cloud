package config

import (
	"bytes"
	"log"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Database Database `mapstructure:"db"`
}

type Database struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	User     string `mapstructure:"user"`
	DBName   string `mapstructure:"dbname"`
	Password string `mapstructure:"password"`
	SSLmode  string `mapstructure:"sslmode"`
}

func Read() Config {
	v := viper.New()
	v.AddConfigPath(".")
	v.SetConfigType("yml")

	if err := v.ReadConfig(bytes.NewBufferString(Default)); err != nil {
		log.Fatalf("err: %s", err)
	}

	v.SetConfigName("config")

	if err := v.MergeInConfig(); err != nil {
		log.Print("No config file found")
	}

	v.SetEnvPrefix("song")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))
	v.AutomaticEnv()

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		log.Fatalf("err: %s", err)
	}

	return cfg
}
