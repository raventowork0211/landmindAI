package config

import "github.com/spf13/viper"

type PermissionConfig struct {
	Model  string `mapstructure:"model"`
	Policy string `mapstructure:"policy"`
}

type Configuration struct {
	Server struct {
		HttpServer struct {
			Ip   string `mapstructure:"ip"`
			Port int    `mapstructure:"port"`
		} `mapstructure:"http_server"`
		MinioServer struct {
			Ip        string `mapstructure:"ip"`
			Port      int    `mapstructure:"port"`
			AccessKey string `mapstructure:"access_key"`
			SecretKey string `mapstructure:"secret_key"`
		} `mapstructure:"minio_server"`
		DbURI      string `mapstructure:"db_uri"`
		DomainName string `mapstructure:"domain_name"`
	} `mapstructure:"server"`
	PermissionConfig PermissionConfig `mapstructure:"permission_config"`
}

func Load(path string) (*Configuration, error) {
	viper.SetConfigFile(path)
	err := viper.ReadInConfig()
	if err != nil {
		return nil, err
	}

	var config *Configuration

	err = viper.Unmarshal(&config)
	if err != nil {
		return nil, err
	}

	return config, nil
}
