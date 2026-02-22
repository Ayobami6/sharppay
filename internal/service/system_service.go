package service

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"sharppay/internal/model"
	"strings"
	"time"
)

type SystemService interface {
	GetLatestLog(ctx context.Context) (*model.SystemLog, error)
}

type systemService struct {
	logFilePath string
}

func NewSystemService(logFilePath string) SystemService {
	return &systemService{logFilePath: logFilePath}
}

type zapLogEntry struct {
	Level   string  `json:"level"`
	TS      string  `json:"ts"`
	Msg     string  `json:"msg"`
	Latency float64 `json:"latency"`
	Status  int     `json:"status"`
	Method  string  `json:"method"`
	Path    string  `json:"path"`
}

func (s *systemService) GetLatestLog(ctx context.Context) (*model.SystemLog, error) {
	file, err := os.Open(s.logFilePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lastLine string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			lastLine = line
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	if lastLine == "" {
		return &model.SystemLog{
			Timestamp: time.Now().Format(time.RFC3339),
			Source:    "system",
			Level:     "INFO",
			Message:   "No logs found",
			Metadata: model.LogMetadata{
				Environment: "production",
			},
		}, nil
	}

	var entry model.SystemLog
	if err := json.Unmarshal([]byte(lastLine), &entry); err != nil {
		// Fallback for non-JSON lines or parse errors
		return &model.SystemLog{
			Timestamp: time.Now().Format(time.RFC3339),
			Source:    "system",
			Level:     "ERROR",
			Message:   lastLine,
			Metadata: model.LogMetadata{
				Environment: "production",
			},
		}, nil
	}

	return &entry, nil
}
