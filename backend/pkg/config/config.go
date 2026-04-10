package config

import "os"

type Config struct {
	Port        string
	MongoURI    string
	MongoDBName string
	JWTSecret   string
}

func Load() Config {
	return Config{
		Port:        getEnv("PORT", "8080"),
		MongoURI:    getEnv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDBName: getEnv("MONGO_DB", "domus_calendar"),
		JWTSecret:   getEnv("JWT_SECRET", "domus-dev-secret-change-in-production"),
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
