package controllers

import (
	beego "github.com/beego/beego/v2/server/web"
)

// AboutController operations for About
type AboutController struct {
	beego.Controller
}

// URLMapping ...
func (c *AboutController) URLMapping() {
	c.Mapping("Get", c.Get)

	//c.Mapping("Post", c.Post)
	//c.Mapping("GetOne", c.GetOne)
	//c.Mapping("GetAll", c.GetAll)
	//c.Mapping("Put", c.Put)
	//c.Mapping("Delete", c.Delete)
}

func (c *AboutController) Get() {
	// View (Template) 裡要用到的變數
	c.Data["Name"] = "John Doe"
	// 指定 View (Template) 檔名
	c.TplName = "about.tpl"
}

// Post ...
// @Title Create
// @Description create About
// @Param	body		body 	models.About	true		"body for About content"
// @Success 201 {object} models.About
// @Failure 403 body is empty
// @router / [post]
func (c *AboutController) Post() {

}

// GetOne ...
// @Title GetOne
// @Description get About by id
// @Param	id		path 	string	true		"The key for staticblock"
// @Success 200 {object} models.About
// @Failure 403 :id is empty
// @router /:id [get]
func (c *AboutController) GetOne() {

}

// GetAll ...
// @Title GetAll
// @Description get About
// @Param	query	query	string	false	"Filter. e.g. col1:v1,col2:v2 ..."
// @Param	fields	query	string	false	"Fields returned. e.g. col1,col2 ..."
// @Param	sortby	query	string	false	"Sorted-by fields. e.g. col1,col2 ..."
// @Param	order	query	string	false	"Order corresponding to each sortby field, if single value, apply to all sortby fields. e.g. desc,asc ..."
// @Param	limit	query	string	false	"Limit the size of result set. Must be an integer"
// @Param	offset	query	string	false	"Start position of result set. Must be an integer"
// @Success 200 {object} models.About
// @Failure 403
// @router / [get]
func (c *AboutController) GetAll() {

}

// Put ...
// @Title Put
// @Description update the About
// @Param	id		path 	string	true		"The id you want to update"
// @Param	body		body 	models.About	true		"body for About content"
// @Success 200 {object} models.About
// @Failure 403 :id is not int
// @router /:id [put]
func (c *AboutController) Put() {

}

// Delete ...
// @Title Delete
// @Description delete the About
// @Param	id		path 	string	true		"The id you want to delete"
// @Success 200 {string} delete success!
// @Failure 403 id is empty
// @router /:id [delete]
func (c *AboutController) Delete() {

}
