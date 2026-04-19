package snake

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type bestScoreFile struct {
	BestScore int `json:"best_score"`
}

func defaultScoreFilePath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve user config dir: %w", err)
	}
	return filepath.Join(configDir, "tui-snack", "highscore.json"), nil
}

func loadBestScore(path string) (int, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, fmt.Errorf("read score file: %w", err)
	}

	var data bestScoreFile
	if err := json.Unmarshal(content, &data); err != nil {
		return 0, fmt.Errorf("parse score file: %w", err)
	}
	if data.BestScore < 0 {
		return 0, fmt.Errorf("invalid best score in file: %d", data.BestScore)
	}
	return data.BestScore, nil
}

func saveBestScore(path string, score int) error {
	if score < 0 {
		return fmt.Errorf("invalid score: %d", score)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create score directory: %w", err)
	}

	content, err := json.MarshalIndent(bestScoreFile{BestScore: score}, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal score file: %w", err)
	}

	if err := os.WriteFile(path, content, 0o644); err != nil {
		return fmt.Errorf("write score file: %w", err)
	}

	return nil
}
