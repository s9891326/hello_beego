package main

import (
	"fmt"
	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"
	_ "github.com/lib/pq"
	"hello/config"
	_ "hello/routers"
)

func init() {
	timeZone := "Asia/Taipei"

	connectString := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=%s",
		config.Conf.DBHost,
		config.Conf.DBUser,
		config.Conf.DBPass,
		config.Conf.DBName,
		config.Conf.DBPort,
		timeZone,
	)

	fmt.Println(connectString)
	// set default database
	// connectString: host=127.0.0.1 user=pgroot password=pg_root dbname=beego port=8861 sslmode=disable TimeZone=Asia/Taipei NowFunc=2025-08-20 15:59:08.661888 +0800 CST
	orm.RegisterDataBase("default", config.Conf.Driver, connectString)
	orm.RunSyncdb("default", false, true)
}

func main() {
	beego.Run()
}
