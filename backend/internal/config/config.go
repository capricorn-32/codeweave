package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
	Compiler CompilerConfig
	Judge    JudgeConfig
}

type ServerConfig struct {
	Port         int
	Environment  string
	ReadTimeout  int
	WriteTimeout int
}

type DatabaseConfig struct {
	Host     string
	Port     int
	Name     string
	User     string
	Password string
	SSLMode  string
	MaxConns int
}

type JWTConfig struct {
	Secret          string
	AccessDuration  int
	RefreshDuration int
}

type CompilerConfig struct {
	CppTimeout        int
	PythonTimeout     int
	MaxMemory         int64
	ContainerMemory   string // e.g., "256m"
	ContainerCpus     float64
	ContainerPidsMax  int64
	ContainerFsizeMax int64
}

type JudgeConfig struct {
	Workers                  int
	QueueBufferSize          int
	ContainerCleanupInterval int // seconds
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port:         getEnvInt("PORT", 8080),
			Environment:  getEnvString("ENVIRONMENT", "development"),
			ReadTimeout:  getEnvInt("READ_TIMEOUT", 15),
			WriteTimeout: getEnvInt("WRITE_TIMEOUT", 15),
		},
		Database: DatabaseConfig{
			Host:     getEnvString("DB_HOST", "localhost"),
			Port:     getEnvInt("DB_PORT", 5432),
			Name:     getEnvString("DB_NAME", "codeweave"),
			User:     getEnvString("DB_USER", "postgres"),
			Password: getEnvString("DB_PASSWORD", "postgres"),
			SSLMode:  getEnvString("DB_SSLMODE", "disable"),
			MaxConns: getEnvInt("DB_MAX_CONNS", 25),
		},
		JWT: JWTConfig{
			Secret:          getEnvString("JWT_SECRET", "dev-secret-change-me"),
			AccessDuration:  getEnvInt("JWT_ACCESS_DURATION", 60),
			RefreshDuration: getEnvInt("JWT_REFRESH_DURATION", 24),
		},
		Compiler: CompilerConfig{
			CppTimeout:        getEnvInt("COMPILER_CPP_TIMEOUT", 5),
			PythonTimeout:     getEnvInt("COMPILER_PYTHON_TIMEOUT", 5),
			MaxMemory:         int64(getEnvInt("COMPILER_MAX_MEMORY", 268435456)),
			ContainerMemory:   getEnvString("DOCKER_MEMORY_LIMIT", "5g"),
			ContainerCpus:     getEnvFloat("DOCKER_CPU_LIMIT", 4.0),
			ContainerPidsMax:  int64(getEnvInt("DOCKER_PIDS_LIMIT", 50)),
			ContainerFsizeMax: int64(getEnvInt("DOCKER_FSIZE_LIMIT", 10485760)),
		},
		Judge: JudgeConfig{
			Workers:                  getEnvInt("JUDGE_WORKERS", 5),
			QueueBufferSize:          getEnvInt("JUDGE_QUEUE_SIZE", 1000),
			ContainerCleanupInterval: getEnvInt("JUDGE_CLEANUP_INTERVAL", 30),
		},
	}
}

func (c *Config) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Database.Host,
		c.Database.Port,
		c.Database.User,
		c.Database.Password,
		c.Database.Name,
		c.Database.SSLMode,
	)
}

func (c *Config) IsDevelopment() bool {
	return c.Server.Environment == "development"
}

func getEnvString(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		i, err := strconv.Atoi(v)
		if err == nil {
			return i
		}
	}
	return fallback
}

func getEnvFloat(key string, fallback float64) float64 {
	if v := os.Getenv(key); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err == nil {
			return f
		}
	}
	return fallback
}
