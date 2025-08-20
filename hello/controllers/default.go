package controllers

import (
	"fmt"
	beego "github.com/beego/beego/v2/server/web"
	"hello/models"
	"time"
)

type MainController struct {
	beego.Controller
}

func (c *MainController) Get() {
	c.Data["Website"] = "beego.vip"
	c.Data["Email"] = "astaxie@gmail.com"
	c.TplName = "index.tpl"

	userNotAdded := models.User{
		Name:     "Eddy",
		Birthday: time.Now(),
		Gender:   "M",
	}
	userId, err := models.AddUser(&userNotAdded)
	if err != nil {
		panic(err)
	}

	fmt.Println(userId)
}
