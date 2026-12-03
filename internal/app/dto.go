package app

import (
	"aidomainminer/internal/config"
	"aidomainminer/internal/miner"
	"aidomainminer/internal/store"
	"aidomainminer/internal/update"
)

type SettingsInput struct {
	Settings           config.Settings `json:"settings"`
	AIAPIKey           string          `json:"aiApiKey"`
	AliyunAccessSecret string          `json:"aliyunAccessSecret"`
	ClearAIKey         bool            `json:"clearAiKey"`
	ClearAliyunSecret  bool            `json:"clearAliyunSecret"`
}

type Bootstrap struct {
	Version                string          `json:"version"`
	Platform               string          `json:"platform"`
	AppName                string          `json:"appName"`
	DBPath                 string          `json:"dbPath"`
	DataDir                string          `json:"dataDir"`
	LogDir                 string          `json:"logDir"`
	BackupDir              string          `json:"backupDir"`
	Settings               config.Settings `json:"settings"`
	State                  miner.Snapshot  `json:"state"`
	Stats                  store.Stats     `json:"stats"`
	AIKeyConfigured        bool            `json:"aiKeyConfigured"`
	AliyunSecretConfigured bool            `json:"aliyunSecretConfigured"`
	AutostartEnabled       bool            `json:"autostartEnabled"`
	ProviderLabel          string          `json:"providerLabel"`
	MockMode               bool            `json:"mockMode"`
	DatabaseSizeBytes      int64           `json:"databaseSizeBytes"`
	Update                 update.Status   `json:"update"`
}

type ExportRequest struct {
	Query      store.DomainQuery `json:"query"`
	IDs        []int64           `json:"ids"`
	PrefixOnly bool              `json:"prefixOnly"`
}

type ExportResult struct {
	Cancelled bool   `json:"cancelled"`
	Path      string `json:"path"`
	Count     int    `json:"count"`
}

type ImportResult struct {
	Cancelled  bool   `json:"cancelled"`
	Path       string `json:"path"`
	Inserted   int    `json:"inserted"`
	Duplicates int    `json:"duplicates"`
	Invalid    int    `json:"invalid"`
	Total      int    `json:"total"`
}

type RestoreResult struct {
	Path         string `json:"path"`
	Mode         string `json:"mode"`
	Imported     int64  `json:"imported"`
	SafetyBackup string `json:"safetyBackup"`
}

type BackupInfo struct {
	Path       string `json:"path"`
	CreatedAt  string `json:"createdAt"`
	AppVersion string `json:"appVersion"`
	Schema     int    `json:"schemaVersion"`
	Domains    int64  `json:"domains"`
	Prompts    int64  `json:"prompts"`
	Tokens     int64  `json:"tokens"`
	SizeBytes  int64  `json:"sizeBytes"`
}
