package global

import (
	"errors"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type runtime struct {
	Config *Config
	Db     *gorm.DB

	loaded bool
}

func (r *runtime) Load() error {
	// 防止二次执行
	if r.loaded {
		return nil
	}

	config, err := loadDefaultConfig()
	if err != nil {
		return err
	}

	if config == nil {
		return errors.New("config is nil")
	}

	r.Config = config

	dsn := config.Database.Sql.ToDsn()

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return err
	}

	r.Db = db
	return nil
}

// OverallRuntime 单例
var OverallRuntime runtime
