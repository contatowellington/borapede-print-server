package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Config armazena as configurações do assistente de impressão.
// O formato JSON é compatível com o formato salvo pelo assistente C#.
type Config struct {
	APIEndpoint      string `json:"api_endpoint"`
	DeviceToken      string `json:"device_token"`
	Printer          string `json:"printer_name"`
	PollSeconds      int    `json:"poll_seconds"`
	StartWithWindows bool   `json:"start_with_windows"`
}

// IsValid retorna true se os campos obrigatórios estão preenchidos.
func (c Config) IsValid() bool {
	return c.DeviceToken != "" && c.APIEndpoint != ""
}

// NormalizedPollSeconds retorna o intervalo de polling em segundos (mín 3, máx 60).
func (c Config) NormalizedPollSeconds() int {
	if c.PollSeconds < 3 {
		return 5
	}
	if c.PollSeconds > 60 {
		return 60
	}
	return c.PollSeconds
}

// configDir retorna o diretório de configuração do assistente.
func configDir() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	return filepath.Join(dir, "BoraPede", "PrintAgent")
}

// configPath retorna o caminho completo do arquivo de configuração.
func configPath() string {
	return filepath.Join(configDir(), "settings.json")
}

// defaultConfig retorna a configuração padrão.
func defaultConfig() Config {
	return Config{
		APIEndpoint:      "https://borapede.com.br/api/print_jobs.php",
		PollSeconds:      5,
		StartWithWindows: true,
	}
}

// loadConfig lê a configuração do disco. Se não existir, retorna os defaults.
func loadConfig() (Config, error) {
	cfg := defaultConfig()

	data, err := os.ReadFile(configPath())
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return cfg, fmt.Errorf("ler config: %w", err)
	}

	if err := json.Unmarshal(data, &cfg); err != nil {
		return defaultConfig(), fmt.Errorf("config inválida: %w", err)
	}

	if cfg.APIEndpoint == "" {
		cfg.APIEndpoint = defaultConfig().APIEndpoint
	}

	return cfg, nil
}

// saveConfig persiste a configuração no disco.
func saveConfig(cfg Config) error {
	if err := os.MkdirAll(configDir(), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configPath(), data, 0600)
}
