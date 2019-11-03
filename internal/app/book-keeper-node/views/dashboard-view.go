package views

import (
	"bitbucket.org/project-alkemi/book-keeper-node/internal/app/book-keeper-node/util"
	"github.com/labstack/echo/v4"
	"net/http"
)

func DashboardView(c echo.Context) error {

	cc := c.(*util.EndpointContext)

	loggedError := util.CheckIfLoggedIn(cc.Context)

	if loggedError != nil {
		return loggedError
	}

	return cc.Context.Render(http.StatusOK, "dashboard.html", map[string]interface{}{})
}