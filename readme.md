```
go get github.com/astaxie/beego
go get github.com/beego/bee

bee new hello

// 可以修改部屬的模式
BEEGO_RUNMODE=prod

bee generate model User -fields="name:string,gender:string,birthday:datetime"
bee migrate

bee generate controller user
bee generate view user
```