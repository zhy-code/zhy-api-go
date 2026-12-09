// Package config loads process configuration from a JSON file on disk.
// The file is read at startup, so edits apply on the next start without a rebuild.
package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
)

// Config is the process configuration. Secrets come only from the config file.
type Config struct {
	HTTPAddr       string
	LogLevel       slog.Level
	TokenSecret    string
	Wechat         Wechat
	PoetryDB       MySQL
	SubscriptionDB MySQL
	AmapDB         MySQL
}

// MySQL is one database on the shared PHP host.
// An empty database name leaves that pool unconfigured; the process still boots.
type MySQL struct {
	Host     string
	Port     string
	User     string
	Password string
	Database string
	Socket   string
}

// Enabled reports whether there is enough information to open a connection.
// Password may be empty. Port defaults to 3306 when a TCP host is used.
func (p MySQL) Enabled() bool {
	if p.Database == "" || p.User == "" {
		return false
	}
	return p.Socket != "" || p.Host != ""
}

// Wechat holds credentials for the migrated endpoints.
// Empty values are allowed at boot; each handler checks what it needs.
type Wechat struct {
	MiniProgram  MiniProgram
	Subscription OfficialAccount
	Work         Work
}

// MiniProgram is the WeChat mini program used by GET /oauth/wechat/mini-program.
type MiniProgram struct {
	AppID  string
	Secret string
}

// OfficialAccount is the subscription account used by /wechat/subscription/server.
type OfficialAccount struct {
	AppID  string
	Secret string
	Token  string
	AESKey string
}

// Work is the WeCom corp plus the two apps migrated in the first slice.
type Work struct {
	CorpID     string
	Notice     WorkApp
	SearchWord WorkApp
}

// WorkApp is one WeCom application.
type WorkApp struct {
	AgentID int
	Secret  string
	Token   string
	AESKey  string
}

type fileConfig struct {
	HTTPAddr    string     `json:"http_addr"`
	LogLevel    string     `json:"log_level"`
	TokenSecret string     `json:"token_secret"`
	MySQL       fileMySQL  `json:"mysql"`
	Wechat      fileWechat `json:"wechat"`
}

type fileMySQL struct {
	Host      string    `json:"host"`
	Port      string    `json:"port"`
	Username  string    `json:"username"`
	Password  string    `json:"password"`
	Socket    string    `json:"socket"`
	Databases databases `json:"databases"`
}

type databases struct {
	Poetry       string `json:"poetry"`
	Subscription string `json:"subscription"`
	Amap         string `json:"amap"`
}

type fileWechat struct {
	MiniProgram  fileMini   `json:"mini_program"`
	Subscription fileOffice `json:"subscription"`
	Work         fileWork   `json:"work"`
}

type fileMini struct {
	AppID  string `json:"app_id"`
	Secret string `json:"secret"`
}

type fileOffice struct {
	AppID  string `json:"app_id"`
	Secret string `json:"secret"`
	Token  string `json:"token"`
	AESKey string `json:"aes_key"`
}

type fileWork struct {
	CorpID     string  `json:"corp_id"`
	Notice     fileApp `json:"notice"`
	SearchWord fileApp `json:"search_word"`
}

type fileApp struct {
	AgentID int    `json:"agent_id"`
	Secret  string `json:"secret"`
	Token   string `json:"token"`
	AESKey  string `json:"aes_key"`
}

// Resolve chooses the config file for this process.
// An explicit path must exist. Otherwise config.json beside the executable
// wins, then config.json in the working directory.
func Resolve(explicit string) (string, error) {
	exeDir := ""
	if exe, err := os.Executable(); err == nil {
		exeDir = filepath.Dir(exe)
	}
	wd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("working directory: %w", err)
	}
	return pickConfig(explicit, exeDir, wd, func(path string) bool {
		info, err := os.Stat(path)
		return err == nil && !info.IsDir()
	})
}

func pickConfig(explicit, exeDir, wd string, exists func(string) bool) (string, error) {
	if explicit != "" {
		if !exists(explicit) {
			return "", fmt.Errorf("config file %s: not found", explicit)
		}
		return explicit, nil
	}
	if exeDir != "" {
		beside := filepath.Join(exeDir, "config.json")
		if exists(beside) {
			return beside, nil
		}
	}
	local := filepath.Join(wd, "config.json")
	if exists(local) {
		return local, nil
	}
	return "", fmt.Errorf("config file not found: place config.json next to the binary or in the working directory, or pass -config")
}

// Load reads path and applies defaults. The file is not compiled into the binary.
func Load(path string) (Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config %s: %w", path, err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var file fileConfig
	if err := dec.Decode(&file); err != nil {
		return Config{}, fmt.Errorf("parse config %s: %w", path, err)
	}
	if dec.More() {
		return Config{}, fmt.Errorf("parse config %s: extra data after JSON value", path)
	}

	level := slog.LevelInfo
	if file.LogLevel != "" {
		if err := level.UnmarshalText([]byte(file.LogLevel)); err != nil {
			return Config{}, fmt.Errorf("log_level: %w", err)
		}
	}
	addr := file.HTTPAddr
	if addr == "" {
		addr = ":8080"
	}

	mysqlBase := MySQL{
		Host:     file.MySQL.Host,
		Port:     file.MySQL.Port,
		User:     file.MySQL.Username,
		Password: file.MySQL.Password,
		Socket:   file.MySQL.Socket,
	}
	poetryDB := mysqlBase
	poetryDB.Database = file.MySQL.Databases.Poetry
	subscriptionDB := mysqlBase
	subscriptionDB.Database = file.MySQL.Databases.Subscription
	amapDB := mysqlBase
	amapDB.Database = file.MySQL.Databases.Amap

	return Config{
		HTTPAddr:    addr,
		LogLevel:    level,
		TokenSecret: file.TokenSecret,
		Wechat: Wechat{
			MiniProgram: MiniProgram{
				AppID:  file.Wechat.MiniProgram.AppID,
				Secret: file.Wechat.MiniProgram.Secret,
			},
			Subscription: OfficialAccount{
				AppID:  file.Wechat.Subscription.AppID,
				Secret: file.Wechat.Subscription.Secret,
				Token:  file.Wechat.Subscription.Token,
				AESKey: file.Wechat.Subscription.AESKey,
			},
			Work: Work{
				CorpID: file.Wechat.Work.CorpID,
				Notice: WorkApp{
					AgentID: file.Wechat.Work.Notice.AgentID,
					Secret:  file.Wechat.Work.Notice.Secret,
					Token:   file.Wechat.Work.Notice.Token,
					AESKey:  file.Wechat.Work.Notice.AESKey,
				},
				SearchWord: WorkApp{
					AgentID: file.Wechat.Work.SearchWord.AgentID,
					Secret:  file.Wechat.Work.SearchWord.Secret,
					Token:   file.Wechat.Work.SearchWord.Token,
					AESKey:  file.Wechat.Work.SearchWord.AESKey,
				},
			},
		},
		PoetryDB:       poetryDB,
		SubscriptionDB: subscriptionDB,
		AmapDB:         amapDB,
	}, nil
}

// NewLogger returns a text logger on stdout at the configured level.
func NewLogger(level slog.Level) *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
}
