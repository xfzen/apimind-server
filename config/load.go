package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
)

type LookupEnv func(string) (string, bool)

func Load(path string, lookupEnv LookupEnv) (Config, error) {
	if lookupEnv == nil {
		lookupEnv = os.LookupEnv
	}

	var cfg Config
	if err := conf.Load(path, &cfg); err != nil {
		return Config{}, fmt.Errorf("load config %q: %w", path, err)
	}

	applyString(lookupEnv, "APIMIND_MONGO_URI", &cfg.Mongo.URI)
	applyString(lookupEnv, "APIMIND_MONGO_DATABASE", &cfg.Mongo.Database)
	applyString(lookupEnv, "APIMIND_DEFAULT_USERNAME", &cfg.Yapi.DefaultUsername)
	applyString(lookupEnv, "APIMIND_DEFAULT_PASSWORD", &cfg.Yapi.DefaultPassword)
	applyString(lookupEnv, "APIMIND_MCP_PATH", &cfg.MCP.Path)

	if err := applyBool(lookupEnv, "APIMIND_DEFAULT_USER_ENABLED", &cfg.Yapi.DefaultUserEnabled); err != nil {
		return Config{}, err
	}
	if err := applyBool(lookupEnv, "APIMIND_MCP_ENABLED", &cfg.MCP.Enabled); err != nil {
		return Config{}, err
	}
	if err := applyBool(lookupEnv, "APIMIND_MCP_AUTH_ENABLED", &cfg.MCP.AuthEnabled); err != nil {
		return Config{}, err
	}
	if value, ok := lookupEnv("APIMIND_MCP_ALLOWED_ORIGINS"); ok {
		cfg.MCP.AllowedOrigins = splitList(value)
	}

	if strings.TrimSpace(cfg.Mongo.URI) == "" {
		return Config{}, fmt.Errorf("APIMIND_MONGO_URI is required")
	}
	if strings.TrimSpace(cfg.Mongo.Database) == "" {
		return Config{}, fmt.Errorf("APIMIND_MONGO_DATABASE is required")
	}
	if cfg.Yapi.DefaultUserEnabled {
		if strings.TrimSpace(cfg.Yapi.DefaultUsername) == "" {
			return Config{}, fmt.Errorf("APIMIND_DEFAULT_USERNAME is required when the default user is enabled")
		}
		if strings.TrimSpace(cfg.Yapi.DefaultPassword) == "" {
			return Config{}, fmt.Errorf("APIMIND_DEFAULT_PASSWORD is required when the default user is enabled")
		}
	}
	if cfg.MCP.Enabled && !strings.HasPrefix(cfg.MCP.Path, "/") {
		return Config{}, fmt.Errorf("APIMIND_MCP_PATH must start with /")
	}
	if cfg.MCP.Enabled && cfg.Mode == service.ProMode && !cfg.MCP.AuthEnabled {
		return Config{}, fmt.Errorf("MCP authentication is required in production mode")
	}

	return cfg, nil
}

func applyString(lookupEnv LookupEnv, key string, target *string) {
	if value, ok := lookupEnv(key); ok {
		*target = value
	}
}

func applyBool(lookupEnv LookupEnv, key string, target *bool) error {
	value, ok := lookupEnv(key)
	if !ok {
		return nil
	}
	parsed, err := strconv.ParseBool(strings.TrimSpace(value))
	if err != nil {
		return fmt.Errorf("%s must be a boolean: %w", key, err)
	}
	*target = parsed
	return nil
}

func splitList(value string) []string {
	var result []string
	for _, item := range strings.Split(value, ",") {
		if item = strings.TrimSpace(item); item != "" {
			result = append(result, item)
		}
	}
	return result
}
