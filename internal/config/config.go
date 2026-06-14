package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Server   ServerConfig   `toml:"server"`
	Database DatabaseConfig `toml:"database"`
	Security SecurityConfig `toml:"security"`
	Convert  ConvertConfig  `toml:"convert"`
	Log      LogConfig      `toml:"log"`
}

type ServerConfig struct {
	Address string `toml:"address"`
}

type DatabaseConfig struct {
	Path string `toml:"path"`
}

type SecurityConfig struct {
	InternalSecret string   `toml:"internal_secret"`
	AllowedOrigins []string `toml:"allowed_origins"`
}

type ConvertConfig struct {
	LibreOfficePath   string `toml:"libreoffice_path"`
	LibreOfficeAPIURL string `toml:"libreoffice_api_url"`   // 远程 LibreOffice HTTP 服务地址（留空=本地调用）
	LibreOfficeSecret string `toml:"libreoffice_secret"`    // 远程服务访问密钥
	TempDir           string `toml:"temp_dir"`
	MaxConcurrent     int    `toml:"max_concurrent"`
	CleanupAgeHours   int    `toml:"cleanup_age_hours"`
}

type LogConfig struct {
	Dir   string `toml:"dir"`
	Level string `toml:"level"`
}

func Default() *Config {
	return &Config{
		Server: ServerConfig{
			Address: ":8080",
		},
		Database: DatabaseConfig{
			Path: "./bandao.db",
		},
		Security: SecurityConfig{
			InternalSecret: "change-this-internal-secret",
			AllowedOrigins: []string{"https://bandao.it0731.cn", "http://localhost:3000"},
		},
		Convert: ConvertConfig{
			LibreOfficePath: "/usr/bin/libreoffice",
			TempDir:         "./convert_temp",
			MaxConcurrent:   3,
			CleanupAgeHours: 24,
		},
		Log: LogConfig{
			Dir:   "./logs",
			Level: "info",
		},
	}
}

func Load(path string) *Config {
	if path == "" {
		path = "config.toml"
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		cfg := Default()
		Save(path, cfg)
		return cfg
	}

	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("读取配置文件失败: %v，使用默认配置\n", err)
		return Default()
	}

	cfg := Default()
	if err := toml.Unmarshal(data, cfg); err != nil {
		fmt.Printf("解析配置文件失败: %v，使用默认配置\n", err)
		return Default()
	}

	return cfg
}

func Save(path string, cfg *Config) {
	tomlStr := `# 办到后端服务配置

[server]
# 监听地址
address = "%s"

[database]
# 数据库文件路径（建议放在项目外，防止升级误删）
path = "%s"

[security]
# 与 Next.js 共享的内部密钥，Go 只信任此密钥来源的请求
internal_secret = "%s"
# CORS 允许的来源
allowed_origins = [%s]

[convert]
# LibreOffice 路径（本地模式用，远程模式留空）
libreoffice_path = "%s"
# 远程 LibreOffice HTTP 服务地址（留空=本地模式，如 "http://192.168.1.100:9090"）
libreoffice_api_url = ""
# 远程服务访问密钥（与 Debian 端 --secret 一致）
libreoffice_secret = ""
# 临时文件目录
temp_dir = "%s"
# 最大并发转换数
max_concurrent = %d
# 临时文件清理时间（小时）
cleanup_age_hours = %d

[log]
# 日志目录
dir = "%s"
# 日志级别: debug, info, warn, error
level = "%s"
`
	quotedOrigins := make([]string, len(cfg.Security.AllowedOrigins))
	for i, o := range cfg.Security.AllowedOrigins {
		quotedOrigins[i] = fmt.Sprintf("%q", o)
	}

	content := fmt.Sprintf(tomlStr,
		cfg.Server.Address,
		cfg.Database.Path,
		cfg.Security.InternalSecret,
		strings.Join(quotedOrigins, ", "),
		cfg.Convert.LibreOfficePath,
		cfg.Convert.TempDir,
		cfg.Convert.MaxConcurrent,
		cfg.Convert.CleanupAgeHours,
		cfg.Log.Dir,
		cfg.Log.Level,
	)

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		fmt.Printf("保存配置文件失败: %v\n", err)
	}
}
