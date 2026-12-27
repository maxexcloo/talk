// Package config reads talk.yaml.
package config

import (
	"bytes"
	"fmt"
	"net"
	"os"
	"strconv"
	"time"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	Server struct {
		Host string `yaml:"host"`
		Port int    `yaml:"port"`
	} `yaml:"server"`
	Radiance struct {
		URL string `yaml:"url"`
		// APIKeyEnv names the environment variable that holds the key.
		APIKeyEnv        string `yaml:"api-key-env"`
		RecognitionModel string `yaml:"recognition-model"`
		SpeechModel      string `yaml:"speech-model"`
		TranslationModel string `yaml:"translation-model"`
	} `yaml:"radiance"`
	// MaxSessions is how many phones may talk at once.
	MaxSessions int32 `yaml:"max-sessions"`
	// SessionIdle ends a conversation in which nobody has spoken for this long.
	SessionIdle time.Duration `yaml:"session-idle"`
}

// Read loads the file, which must set every key.
func Read(path string) (Config, error) {
	var c Config
	data, err := os.ReadFile(path)
	if err != nil {
		return c, err
	}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&c); err != nil {
		return c, fmt.Errorf("%s: %w", path, err)
	}
	for key, missing := range map[string]bool{
		"max-sessions":               c.MaxSessions <= 0,
		"radiance.api-key-env":       c.Radiance.APIKeyEnv == "",
		"radiance.recognition-model": c.Radiance.RecognitionModel == "",
		"radiance.speech-model":      c.Radiance.SpeechModel == "",
		"radiance.translation-model": c.Radiance.TranslationModel == "",
		"radiance.url":               c.Radiance.URL == "",
		"server.host":                c.Server.Host == "",
		"server.port":                c.Server.Port == 0,
		"session-idle":               c.SessionIdle <= 0,
	} {
		if missing {
			return c, fmt.Errorf("%s: set %s", path, key)
		}
	}
	return c, nil
}

func (c Config) Address() string { return net.JoinHostPort(c.Server.Host, strconv.Itoa(c.Server.Port)) }
