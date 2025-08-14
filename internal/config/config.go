package config

import (
	"flag"
	"fmt"
	"os"
)

// Config represents the application configuration
type Config struct {
	Port            int
	DatabaseURL     string
	S3Endpoint      string
	S3Region        string
	S3Bucket        string
	S3AccessKey     string
	S3SecretKey     string
	RickAndMortyAPI string
	TemplatesDir    string
}

// NewConfig creates a new Config
func NewConfig() (*Config, error) {
	config := &Config{}

	// Define command-line flags
	flag.IntVar(&config.Port, "port", 8080, "Port number")
	flag.BoolVar(&help, "help", false, "Show help")

	// Parse command-line flags
	flag.Parse()

	if help {
		printUsage()
		os.Exit(0)
	}

	// Load other config from environment variables
	config.DatabaseURL = getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/1337b04rd?sslmode=disable")
	config.S3Endpoint = getEnv("S3_ENDPOINT", "localhost:9000")
	config.S3Region = getEnv("S3_REGION", "us-east-1")
	config.S3Bucket = getEnv("S3_BUCKET", "1337b04rd")
	config.S3AccessKey = getEnv("S3_ACCESS_KEY", "minioadmin")
	config.S3SecretKey = getEnv("S3_SECRET_KEY", "minioadmin")
	config.RickAndMortyAPI = getEnv("RICK_AND_MORTY_API", "https://rickandmortyapi.com/api")
	config.TemplatesDir = getEnv("TEMPLATES_DIR", "./templates")

	return config, nil
}

// Helper function to get environment variables with default values
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// Print usage information
func printUsage() {
	fmt.Println("hacker board")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  1337b04rd [--port <N>]")
	fmt.Println("  1337b04rd --help")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  --help       Show this screen.")
	fmt.Println("  --port N     Port number.")
}

// Global help flag
var help bool
