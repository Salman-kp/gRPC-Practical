package config

import "github.com/spf13/viper"

type Config struct {
	Port      string `mapstructure:"PORT" `
	JwtSecret string `mapstructure:"JWT_SECRET" `

	AuthSrvAddr    string `mapstructure:"AUTH_SRV_ADDR" `
	ProductSrvAddr string `mapstructure:"PRODUCT_SRV_ADDR" `
}

func LoadConfig(path string) (config Config, err error) {
	viper.AddConfigPath(path)
	viper.SetConfigName(".env")
	viper.SetConfigType("env")

	viper.AutomaticEnv()

	err = viper.ReadInConfig()
	if err != nil {
		return
	}
	err = viper.Unmarshal(&config)
	return
}
