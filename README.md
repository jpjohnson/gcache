

# gcache
[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](https://github.com/8treenet/freedom/blob/master/LICENSE) [![Go Report Card](https://goreportcard.com/badge/github.com/8treenet/freedom)](https://goreportcard.com/report/github.com/8treenet/freedom) [![Build Status](https://travis-ci.org/8treenet/gotree.svg?branch=master)](https://travis-ci.org/8treenet/gotree) [![GoDoc](https://godoc.org/github.com/8treenet/freedom?status.svg)](https://godoc.org/github.com/8treenet/freedom)

###### gcache is gorm's middleware. Once inserted, gorm will have a cache immediately.

Forked from [gorm-cache](https://github.com/8treenet/gcache)

Overview
- Plug and Play
- Bypass Cache
- Data source uses Redis
- Anti-penetration
- Anti-penetration

#### Install
```sh
$ go get github.com/jpjohnson/gcache
```
#### Quick Use
```go
import (
    "github.com/jpjohnson/gcache"
    "github.com/jinzhu/gorm"
    "github.com/jpjohnson/gcache/option"
)

func init() {
    //Create gorm.DB
    db, _ = gorm.Open("mysql", "")

    opt := option.DefaultOption{}
    opt.Expires = 300 //Cache time, default 120 seconds. Range 30-43200
    opt.Level = option.LevelSearch //Cache level, default is LevelSearch. LevelDisable: disable cache, LevelModel: model cache, LevelSearch: query cache
    opt.AsyncWrite = false //Asynchronous cache update, defaults to false. Whether to asynchronously update the cache after a successful insert, update, or delete. ps: If affected is not 0, no update is triggered.
    opt.PenetrationSafe = false // Enable anti-penetration, default is false. ps: Anti-penetration is forced to be enabled globally.
    
    //Cache middleware attached to gorm.DB
    gcache.AttachDB(db, &opt, &option.RedisOption{Addr:"localhost:6379"})
}
```

#### Agreement
- Models must specify a primary key `gorm:"primary_key"`
- Group is not supported
- Having is not supported
- Separation of query conditions and query parameters


#### [Example](https://github.com/jpjohnson/gcache/blob/master/example/example_test.go)
```shell script
    # See example_test.go for more information.
    more src/github.com/jpjohnson/gcache/example/example_test.go
```

Change Log:
Translated comments, etc from Chinese to English