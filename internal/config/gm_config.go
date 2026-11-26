package config

import (
	"flag"
	"os"
)

type GMConfig struct {
	ServiceAddress string
	DBURI          string
	AccuralAddress string
}

// Returns GMConfig using environment values if present. Otherwise uses flags or default values if flags were not provided.
func ParseGMConfig() GMConfig {
	serviceAddress := flag.String("a", "localhost:8080", "Server IP address")
	dbURI := flag.String("d", "", "Database URI")
	accuralAddress := flag.String("r", "", "Acccural system IP address")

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

	return GMConfig{
		ServiceAddress: *serviceAddress,
		DBURI:          *dbURI,
		AccuralAddress: *accuralAddress,
	}
}
