package example_test

import (
	"fmt"
	"math/rand"
	"sync"
	"testing"

	"github.com/8treenet/gcache"
	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/mysql"
)

var (
	db          *gorm.DB
	cachePlugin gcache.Plugin
)

type TestUser struct {
	gorm.Model
	UserName string `gorm:"size:32"`
	Password string `gorm:"size:32"`
	Age      int
	Status   int
}

type TestEmail struct {
	gorm.Model
	TypeID     int
	Subscribed bool
	TestUserID int
}

func init() {
	var e error
	addr := "root:123123@tcp(127.0.0.1:3306)/freedom?charset=utf8&parseTime=True&loc=Local"
	db, e = gorm.Open("mysql", addr)
	if e != nil {
		panic(e)
	}
	db.AutoMigrate(&TestUser{})
	db.AutoMigrate(&TestEmail{})

	opt := gcache.DefaultOption{}
	opt.Expires = 300              // Cache duration, default 60 seconds. Range 30-900
	opt.Level = gcache.LevelSearch // Cache level, default LevelSearch. LevelDisable: disables caching, LevelModel: model caching, LevelSearch: query caching
	opt.AsyncWrite = false         // Asynchronous cache updates, default false. Whether to asynchronously update the cache after successful insert, update, or delete operations
	opt.PenetrationSafe = false    // Enable anti-penetration, default false.

	//Cache middleware injected into Gorm
	cachePlugin = gcache.AttachDB(db, &opt, &gcache.RedisOption{Addr: "localhost:6379"})

	InitData()
	//Debug, view logs
	db.LogMode(true)
	cachePlugin.Debug()
}

func InitData() {
	cachePlugin.FlushDB()
	db.Exec("truncate test_users")
	db.Exec("truncate test_emails")
	for index := 1; index < 21; index++ {
		user := &TestUser{}
		user.UserName = fmt.Sprintf("%s_%d", "name", index)
		user.Password = fmt.Sprintf("%s_%d", "password", index)
		user.Age = 20 + index
		user.Status = rand.Intn(3)
		db.Save(user)

		email := &TestEmail{}
		email.TypeID = index
		email.TestUserID = index
		db.Save(email)
	}
}

func Two(fun func()) {
	fmt.Println("one:")
	fun()
	fmt.Print("\n\n\n\n\n")
	fmt.Println("two:")
	fun()
}

/*
Simple primary key model query
Same query condition, first query misses, second query hits

ps: Two(func()) : Executes twice
*/
func TestQuerySimple(t *testing.T) {
	Two(func() {
		var tcs []*TestUser
		var tcs2 []TestUser
		db.Find(&tcs, []int{1, 2})
		fmt.Println("1", tcs)
		db.Find(&tcs2, []int{1, 2})
		fmt.Println("2", tcs2)

		var tc TestUser
		db.First(&tc, 1)
		fmt.Println("3", tc)
		db.Last(&tc, 1)
		fmt.Println("4", tc)
		db.Where("id = ?", 1, &tc)
		fmt.Println("5", tc)
	})
}

/*
Related model query
*/
func TestQueryRelated(t *testing.T) {
	Two(func() {
		var tc TestUser
		var ems []TestEmail
		db.First(&tc, 1).Related(&ems)
		fmt.Println(tc, ems)
	})
}

/*
Conditional Query
1. When using the "where" clause in a query, the query condition and query parameters must be strictly separated.。
*/
func TestQueryWhere(t *testing.T) {
	Two(func() {
		var tc TestUser
		var tcs []TestUser
		var tcs2 []*TestUser
		var count int
		// Wrong way db.Where("user_name = name_1").First(&tc)
		db.Where("user_name = ?", "name_1").First(&tc)
		fmt.Println("where 1", tc)
		tc = TestUser{}

		db.Where("user_name LIKE ?", "%_2%").Order("age desc").Find(&tcs)
		fmt.Println("where 2", tcs)
		tcs = []TestUser{}

		db.Where("password = ? and age = ?", "password_2", 22).First(&tc)
		fmt.Println("where 3", tc)
		tc = TestUser{}

		db.Where(&TestUser{UserName: "name_14", Age: 34}).First(&tc)
		fmt.Println("where 4", tc)
		tc = TestUser{}

		db.Where("user_name in (?)", []string{"name_17", "name_18", "name_19", "name_20"}).Limit(3).Find(&tcs).Count(&count)
		fmt.Println("where 5", tcs, count)
		tcs = []TestUser{}

		db.Where(map[string]interface{}{"user_name": "name_20", "password": "password_20"}).Find(&tcs).Count(&count)
		fmt.Println("where 6", tcs, count)
		tcs = []TestUser{}

		db.Find(&tcs, "user_name = ?", "name_11")
		fmt.Println("where 7", tcs)
		tcs = []TestUser{}

		db.Find(&tcs, &TestUser{UserName: "name_11"})
		fmt.Println("where 8", tcs)
		tcs = []TestUser{}

		db.First(&tc, "user_name =? and age = ?", "name_7", 27)
		fmt.Println("where 9", tc)
		tc = TestUser{}

		db.Find(&tcs2, &TestUser{UserName: "name_11"})
		fmt.Println("where 10", tcs2)
		tcs2 = []*TestUser{}

		db.Where("user_name in (?)", []string{"name_17", "name_18", "name_19", "name_20"}).Limit(3).Find(&tcs2).Count(&count)
		fmt.Println("where 11", tcs2, count)
		tcs2 = []*TestUser{}
	})
}

func TestQueryNot(t *testing.T) {
	Two(func() {
		var tc TestUser
		var tcs []TestUser
		var count int
		db.Not("user_name", "not_1_yangshu").Order("id,age desc").Limit(5).Find(&tcs).Count(&count)
		db.Not("user_name = ?", "not_2_yangshu").First(&tc)

		fmt.Println(tcs, count)
		fmt.Println(tc)
	})
}

func TestQueryOr(t *testing.T) {
	Two(func() {
		var tcs []TestUser
		var count int
		db.Where("age = ?", 21).Or("age = ?", 30).Find(&tcs).Count(&count)
		fmt.Println(tcs, count)
	})
}

func TestQueryOrder(t *testing.T) {
	Two(func() {
		var tcs []TestUser
		var count int
		var ages []int64
		db.Where("user_name = ?", "Yangshu").Order("id desc").Offset(0).Limit(10).Find(&tcs).Count(&count)
		fmt.Println(tcs, count, ages)
	})
}

/*
Join query cache
cachePlugin.CreateRelative(model ...interface{}) : Pass in the model to join, and the auxiliary cache creates the association.
*/
func TestQueryJoin(t *testing.T) {
	Two(func() {
		var tcs []TestUser
		var count int
		cachePlugin.CreateRelative(&TestEmail{}).Joins("left join test_emails on test_emails.test_user_id = test_users.id").Where("type_id > ?", 18).Find(&tcs).Count(&count)
		fmt.Println(tcs, count)
	})
}

/*
Subquery Cache
cachePlugin.CreateRelative(model ...interface{}) : Pass in the model to be subqueried, and the auxiliary cache creates the relation.
*/
func TestSelect(t *testing.T) {
	Two(func() {
		var count int
		var tcs []TestUser
		cachePlugin.CreateRelative(&TestEmail{}).Where("id in(select test_user_id from test_emails where type_id > ?)", 18).Find(&tcs).Count(&count)
		fmt.Println(tcs, count)
	})
}

/*
Use the model cache configuration separately. Change opt.Level = gcache.LevelDisable to see the output.
*/
func TestModelOpt(t *testing.T) {
	Two(func() {
		var te TestEmail
		db.Where("type_id >= ?", 18).First(&te)
		fmt.Println(te)
	})
}

// Cache Rewrite model individual configuration items
func (te *TestEmail) Cache(opt *gcache.ModelOption) {
	opt.Expires = 600
	opt.Level = gcache.LevelSearch
	opt.AsyncWrite = false
	opt.PenetrationSafe = false
}

/*
Cache invalidation after update
*/
func TestUpdateInvalid1(t *testing.T) {
	var tcs []TestUser
	Two(func() {
		db.Where("age = ?", 39).Or("age = ?", 40).Find(&tcs)
		fmt.Println("Query 1", tcs)
	})

	for index := 0; index < len(tcs); index++ {
		// Trigger cache invalidation
		//ps: Only invalidate the query cache affected by the age field
		db.Model(&tcs[index]).Update("age", tcs[index].Age+1)
	}

	tcs = []TestUser{}
	Two(func() {
		var count int
		db.Where("age = ?", 40).Or("age = ?", 41).Find(&tcs).Count(&count)
		fmt.Println("Query 2", tcs, count)
	})

	for index := 0; index < len(tcs); index++ {
		//Trigger cache invalidation
		db.Model(&tcs[index]).Updates(map[string]interface{}{"age": tcs[index].Age - 1, "password": "1111"})
	}
}

/*
TestUpdateInvalid2 join failure
*/
func TestUpdateInvalid2(t *testing.T) {
	//join query fill cache
	Two(func() {
		var tcs []TestUser
		var count int
		cachePlugin.CreateRelative(&TestEmail{}).Joins("left join test_emails on test_emails.test_user_id = test_users.id").Where("type_id >= ?", 18).Find(&tcs).Count(&count)
		fmt.Println(tcs, count)
	})

	//update is not working
	var te TestEmail
	//The join query uses the test_emails.type_id field, and updating the test_emails.type_id triggers the invalidation of the join
	db.Where("type_id >= ?", 18).First(&te).Update("type_id", te.TypeID+30)
}

/*
TestUpdateInvalid3
If it is not a primary key update condition, delete the relevant cache model
*/
func TestUpdateInvalid3(t *testing.T) {
	// Primary key queries populate the cache
	var tcs []TestUser
	db.Find(&tcs, []int{1, 2, 3, 4, 5, 6, 7, 8, 9})

	/*
		Trigger cache invalidation, internal execution order.
		1. Select id from test_users where (update condition) => idList
		2. Perform SQL update
		3. Delete the cache redis delete idList
	*/
	db.Model(&TestUser{}).Where("age < ?", 30).Update("age", 100)

	/*
		If there is a lot of condition data, it is recommended to update the external loop
		for {
			db.Model(&TestUser{}).Where("age < ?", 30).Limit(20).Update("age", 100)
		}
	*/
}

/*
TestDeleteInvalid
Delete the data to invalidate the cache
*/
func TestDeleteInvalid(t *testing.T) {
	//join query to fill the cache
	var tcs []TestUser
	var count int
	cachePlugin.CreateRelative(&TestEmail{}).Joins("left join test_emails on test_emails.test_user_id = test_users.id").Where("type_id >= ?", 18).Find(&tcs).Count(&count)

	//Normal queries populate the cache
	var te TestEmail
	db.Where("type_id >= ?", 18).First(&te)

	//Triggers cache invalidation
	db.Delete(&te)
}

/*
TestCreateInvalid
Add data to invalidate the cache
*/
func TestCreateInvalid(t *testing.T) {
	//join query to fill the cache
	var tcs []TestUser
	var count int
	cachePlugin.CreateRelative(&TestEmail{}).Joins("left join test_emails on test_emails.test_user_id = test_users.id").Where("type_id >= ?", 18).Find(&tcs).Count(&count)

	//Normal queries populate the cache
	var te TestEmail
	db.Where("type_id >= ?", 18).First(&te)

	//New data triggers cache invalidation
	email := &TestEmail{}
	email.TypeID = 1101
	email.TestUserID = 1234
	db.Save(email)
}

/*
Tag test
cachePlugin.CreateTag(... inteface{}) : Pass in tag data
*/
func TestTag(t *testing.T) {
	var tcs1 []TestUser
	var count1 int
	//Fill the cache with tag '1'
	cachePlugin.SetTag(db.Where("status = ?", 1), 1, 345).Find(&tcs1).Count(&count1)

	fmt.Println("tcs1", tcs1, count1)

	var tcs2 []TestUser
	var count2 int
	//Fill the cache with tag '2'
	cachePlugin.CreateTag(2).Where("status = ?", 2).Find(&tcs2).Count(&count2)
	fmt.Println("tcs2", tcs2, count2)
	if len(tcs2) == 0 {
		return
	}

	//update Invalidates tag'2
	fmt.Println("update", cachePlugin.CreateTag(2).Model(&tcs2[0]).Update("status", 6).RowsAffected)
	//delete Invalidates tag'2
	fmt.Println("delete", cachePlugin.CreateTag(2).Delete(&tcs2[0]).RowsAffected)

	//save invalidates tag '2'
	tcs2[0].ID = 0
	fmt.Println("save", cachePlugin.CreateTag(2).Save(&tcs2[0]).RowsAffected)
}

/*
Anti-breakdown test
*/
func TestSingleFlight(t *testing.T) {
	wait := new(sync.WaitGroup)
	for index := 0; index < 200; index++ {
		go func() {
			wait.Add(1)
			var tcs []TestUser
			db.Where([]int{1, 2}).Find(&tcs)
			fmt.Println(tcs)

			var count int
			tcs = []TestUser{}
			cachePlugin.CreateRelative(&TestEmail{}).Joins("left join test_emails on test_emails.test_user_id = test_users.id").Where("type_id >= ?", 18).Find(&tcs).Count(&count)
			fmt.Println(tcs, count)
			wait.Done()
		}()
	}
	wait.Wait()
}

/*
Anti-penetration test, annotation and annotation can observe the effect.
Enable anti-penetration: Data that does not exist in the query database will also be entered into the cache
*/
func TestPenetration(t *testing.T) {
	Two(func() {
		var tcs []TestUser
		var count int
		db.Find(&tcs, []int{100, 200})
		fmt.Println(tcs)

		tcs = []TestUser{}
		db.Where("user_name = ?", "不存在").Find(&tcs).Count(&count)
		fmt.Println(tcs, count)
	})
}

// Cache Rewrite the model individually configuration items
func (te *TestUser) Cache(opt *gcache.ModelOption) {
	//Annotation turns on anti-penetration
	//opt.PenetrationSafe = true
}

/*
Manually deleted
*/
func TestPlugin(t *testing.T) {
	// Delete the model cache via the primary key
	cachePlugin.DeleteModel(&TestEmail{}, 1)
	// Delete all query caches for the model
	cachePlugin.DeleteSearch(&TestEmail{})
	// Delete the library
	cachePlugin.FlushDB()
}

/*
Add, delete, check and change Skip cache processing
*/
func TestSkipCache(t *testing.T) {
	var tc TestUser
	var ems []TestEmail
	cachePlugin.SkipCache().First(&tc, 1).Related(&ems)

	cachePlugin.SkipCache().Model(&tc).Update("age", tc.Age+1)

	cachePlugin.SkipCache().Delete(&tc)

	email := &TestEmail{}
	email.TypeID = 2101
	email.TestUserID = 2234
	cachePlugin.SkipCache().Save(email)
}
