package test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/beego/beego/v2/core/logs"

	_ "hello/routers"

	beego "github.com/beego/beego/v2/server/web"
	. "github.com/smartystreets/goconvey/convey"
)

// TestBeego is a sample to run an endpoint test
func TestBeego(t *testing.T) {
	r, _ := http.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	beego.BeeApp.Handlers.ServeHTTP(w, r)

	logs.Trace("testing", "TestBeego", "Code[%d]\n%s", w.Code, w.Body.String())
	Convey("Status Code Should Be 200", func() {
		So(w.Code, ShouldEqual, 200)
	})
	Convey("The Result Should Not Be Empty", func() {
		So(w.Body.Len(), ShouldBeGreaterThan, 0)
	})
}
