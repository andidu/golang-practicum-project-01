package config

import (
	"errors"
	"flag"
	"os"
)

type GMConfig struct {
	ServiceAddress string
	DBURI          string
	AccuralAddress string
	SecretKey      string
}

// Returns GMConfig using environment values if present. Otherwise uses flags or default values if flags were not provided.
func ParseGMConfig() (GMConfig, error) {
	serviceAddress := flag.String("a", "localhost:8080", "Server IP address")
	dbURI := flag.String("d", "", "Database URI")
	accuralAddress := flag.String("r", "", "Acccural system IP address")
	secretKey := flag.String("s", "", "Secret key of at least 32 bytes to sign jwt tokens. It must be provided for a successful startup")

	flag.Parse()

	serviceAddressEnv, found := os.LookupEnv("RUN_ADDRESS")
	if found {
		serviceAddress = &serviceAddressEnv
	}

	dbURIEnv, found := os.LookupEnv("DATABASE_URI")
	if found {
		dbURI = &dbURIEnv
	}

	accuralAddressEnv, found := os.LookupEnv("ACCRUAL_SYSTEM_ADDRESS")
	if found {
		accuralAddress = &accuralAddressEnv
	}

	secretKeyEnv, found := os.LookupEnv("SECRET_KEY")
	if found {
		secretKey = &secretKeyEnv
	}

	if len(*secretKey) < 32 {
		return GMConfig{}, errors.New("secret key must be configured and be at least 32 bytes")
	}

	return GMConfig{
		ServiceAddress: *serviceAddress,
		DBURI:          *dbURI,
		AccuralAddress: *accuralAddress,
		SecretKey:      *secretKey,
	}, nil
}
