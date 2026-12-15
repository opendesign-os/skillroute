package app

import (
	"errors"
	"time"

	"github.com/opendesign-os/skillroute/services/ingest/internal/clients"
	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/config"
)

type Config struct {
	Listen   string           `yaml:"listen"`
	Database string           `yaml:"database"`
	Storage  string           `yaml:"storage"`
	Encoder  string           `yaml:"encoder"`
	Annotate clients.Endpoint `yaml:"annotate"`
	Domains  []string         `yaml:"domains"`
	Identity *access.Identity `yaml:"identity"`
	Webhook  string           `yaml:"webhook"`
	Console  string           `yaml:"console"`
	Git      clients.Git      `yaml:"git"`
	Grace    time.Duration    `yaml:"grace"`
}

var domains = []string{"development", "data", "documents", "devops", "security", "design", "product", "business", "finance", "research", "education", "productivity", "other"}

func Load(path string) (Config, error) {
	c := Config{Listen: "127.0.0.1:8200", Domains: domains, Grace: 7 * 24 * time.Hour}
	if err := config.Load(path, &c); err != nil {
		return c, err
	}
	return c, c.check()
}

func (c *Config) check() error {
	switch {
	case c.Database == "":
		return errors.New("database 必填：元数据层、派生层和后台任务都在 Postgres")
	case c.Storage == "":
		return errors.New("storage 必填：技能文件写入内容层")
	case c.Identity == nil:
		return errors.New("identity 必填：接口用身份提供方签发的令牌认证，本地开发用测试身份提供方")
	case c.Annotate.Model != "" && c.Annotate.URL == "":
		return errors.New("annotate.url 必填：生成元数据的模型的接口地址（OpenAI 兼容），如 https://api.openai.com/v1")
	case len(c.Domains) == 0:
		return errors.New("domains 不能为空")
	case c.Grace <= 0:
		return errors.New("grace 必须大于 0")
	}
	return nil
}
