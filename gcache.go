package gcache

import (
	"github.com/8treenet/gcache/internal"
	"github.com/8treenet/gcache/option"
	"github.com/jinzhu/gorm"
)

const (
	LevelDisable = option.LevelDisable
	LevelModel   = option.LevelModel
	LevelSearch  = option.LevelSearch
	MinExpires   = option.MinExpires
	MaxExpires   = option.MaxExpires
)

type (
	// RedisOption .
	RedisOption = option.RedisOption
	// ModelOption .
	ModelOption = option.ModelOption
	// DefaultOption .
	DefaultOption = option.DefaultOption
)

// Plugin .
type Plugin interface {
	// Clear the database
	FlushDB() error
	// Delete the model cache
	DeleteModel(model interface{}, primarys ...interface{}) error
	// Delete the query cache
	DeleteSearch(model interface{}) error
	// INSERT, SELECT, UPDATE, DELETE will skip cache processing
	SkipCache() *gorm.DB

	// For joins and subqueries, a model must be passed.
	CreateRelative(...interface{}) *gorm.DB
	SetRelative(*gorm.DB, ...interface{}) *gorm.DB

	//tag
	CreateTag(...interface{}) *gorm.DB
	SetTag(*gorm.DB, ...interface{}) *gorm.DB
	Debug()
}

// AttachDB .
func AttachDB(db *gorm.DB, opt *option.DefaultOption, redisOption *option.RedisOption) Plugin {
	return internal.InjectGorm(db, opt, redisOption)
}
