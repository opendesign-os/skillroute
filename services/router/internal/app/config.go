package app

import (
	"cmp"
	"errors"
	"strings"
	"time"

	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/config"
	"github.com/opendesign-os/skillroute/services/router/internal/services"
)

type Config struct {
	Listen          string           `yaml:"listen"`
	URL             string           `yaml:"url"`
	Database        string           `yaml:"database"`
	Storage         string           `yaml:"storage"`
	Encoder         string           `yaml:"encoder"`
	Identity        *access.Identity `yaml:"identity"`
	Retention       time.Duration    `yaml:"retention"`
	Redact          []string         `yaml:"redact"`
	services.Policy `yaml:",inline"`
}

func Load(path string) (Config, error) {
	c := Config{Listen: "127.0.0.1:8300", Retention: 30 * 24 * time.Hour, Policy: services.Defaults()}
	if err := config.Load(path, &c); err != nil {
		return c, err
	}
	c.URL = strings.TrimSuffix(cmp.Or(c.URL, "http://"+c.Listen), "/")
	return c, c.check()
}

func (c *Config) check() error {
	switch {
	case c.Database == "":
		return errors.New("database 必填：路由服务读取入库服务写入的数据库")
	case c.Storage == "":
		return errors.New("storage 必填：路由服务从内容层读取技能文件")
	case c.Identity == nil:
		return errors.New("identity 必填：接口用身份提供方签发的令牌认证，本地开发用测试身份提供方")
	case c.Retention < 24*time.Hour:
		return errors.New("retention 不能少于 24h：运行记录按天汇总")
	}
	return c.Check()
}
