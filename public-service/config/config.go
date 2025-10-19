package config

import (
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	ListingServiceURL string
	UserServiceURL    string
	Port              string
}

func LoadConfig() *Config {
	viper.SetConfigFile(".env")
	viper.AutomaticEnv() // baca dari environment juga

	// Default values (fallback)
	viper.SetDefault("LISTING_SERVICE_URL", "http://localhost:6000")
	viper.SetDefault("USER_SERVICE_URL", "http://localhost:8080")
	viper.SetDefault("PORT", "8000")

	if err := viper.ReadInConfig(); err != nil {
		log.Println("⚠️  No .env file found, using default or environment variables")
	}

	cfg := &Config{
		ListingServiceURL: viper.GetString("LISTING_SERVICE_URL"),
		UserServiceURL:    viper.GetString("USER_SERVICE_URL"),
		Port:              viper.GetString("PORT"),
	}

	log.Printf("✅ Config loaded: ListingServiceURL=%s, UserServiceURL=%s, Port=%s",
		cfg.ListingServiceURL, cfg.UserServiceURL, cfg.Port)

	return cfg
}
