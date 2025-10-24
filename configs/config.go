package configs

import (
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
	"github.com/rs/zerolog/log"
)

type Config struct {
	Infrastructures struct {
		Temporal struct {
			Connection string `envconfig:"CONNECTION"`
		} `envconfig:"TEMPORAL"`
	} `envconfig:"INFRASTRUCTURES"`
	External struct {
		MasterData struct {
			BaseURL         string `envconfig:"BASE_URL"`
			MaxRetries      int    `envconfig:"MAX_RETRIES"`
			BackOffDuration int    `envconfig:"BACK_OFF_DURATION"`
			APIKey          string `envconfig:"API_KEY"`
		} `envconfig:"MASTERDATA"`
	} `envconfig:"EXTERNAL"`
}

var (
	conf Config
)

func init() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Warn().Err(err).Msg("Could not load .env file, continuing with existing environment variables")
	} else {
		log.Info().Msg("Successfully loaded variables from .env file into environment")
	}

	err = envconfig.Process("", &conf)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to process environment variables")
	}
}

func Get() *Config {
	return &conf
}
