package config

import (
	"fmt"
	"os"
)

type Config struct {
	Port           string
	MasterURL      string
	YandexAPIKey   string
	YandexFolderID string
	YandexPromptID string
}

func Load() (*Config, error) {
	masterURL := os.Getenv("MASTER_URL")
	if masterURL == "" {
		return nil, fmt.Errorf("MASTER_URL is required")
	}

	apiKey := os.Getenv("YANDEX_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("YANDEX_API_KEY is required")
	}

	folderID := os.Getenv("YANDEX_FOLDER_ID")
	if folderID == "" {
		return nil, fmt.Errorf("YANDEX_FOLDER_ID is required")
	}

	promptID := os.Getenv("YANDEX_PROMPT_ID")
	if promptID == "" {
		return nil, fmt.Errorf("YANDEX_PROMPT_ID is required")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8089"
	}

	return &Config{
		Port:           port,
		MasterURL:      masterURL,
		YandexAPIKey:   apiKey,
		YandexFolderID: folderID,
		YandexPromptID: promptID,
	}, nil
}
