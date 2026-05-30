package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	PostsURL    string
	CommentsURL string
}

func LoadConfig() (*Config, error) {

	err := godotenv.Load()

	if err != nil {

		return nil, fmt.Errorf("failed to load .env file")
	}

	return &Config{
		Port:        os.Getenv("PORT"),
		PostsURL:    os.Getenv("POSTS_URL"),
		CommentsURL: os.Getenv("COMMENTS_URL"),
	}, nil

}
