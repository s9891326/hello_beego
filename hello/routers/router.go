package routers

import (
	beego "github.com/beego/beego/v2/server/web"
	"hello/controllers"
)

func init() {
	beego.Router("/", &controllers.MainController{})
	beego.Router("/about", &controllers.AboutController{})
	beego.Router("/myuser", &controllers.MyUserController{}, "get:GetAll")
	beego.Router("/myuser/create", &controllers.MyUserController{}, "get:GetAddForm")
	beego.Router("/myuser/create", &controllers.MyUserController{}, "post:PostAddForm")
}
