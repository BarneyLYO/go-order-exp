package config

import "github.com/spf13/viper"

func NewViperConfig() error {
	viper.SetConfigName("global")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("../common/config")
	viper.AutomaticEnv() // read in environment variables that match
	return viper.ReadInConfig()
}
