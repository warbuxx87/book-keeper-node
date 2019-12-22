package api

import (
	"bitbucket.org/project-alkemi/book-keeper-node/internal/app/book-keeper-node/forms"
	"bitbucket.org/project-alkemi/book-keeper-node/internal/app/book-keeper-node/responses"
	"bitbucket.org/project-alkemi/book-keeper-node/internal/app/book-keeper-node/util"
	"github.com/getsentry/raven-go"
	"github.com/gorilla/sessions"
	"github.com/labstack/echo-contrib/session"
	"github.com/labstack/echo/v4"
	"net/http"
)

// Login godoc
// @Summary Login and receive JWT token.
// @Description Login endpoint to receive a JWT token to authorize against protected endpoints.
// @Accept  json
// @Produce  json
// @Tags Public
// @Param user_credentials body forms.LoginForm true "User Credentials"
// @Success 200 {object} responses.LoginResponse ""
// @Failure 200 {object} responses.LoginResponse ""
// @Router /v1/login [post]
func LoginAction(c echo.Context) error {

	cc := c.(*util.EndpointContext)

	loginForm := new(forms.LoginForm)

	jsonBindError := cc.Context.Bind(loginForm)

	if jsonBindError != nil {
		raven.CaptureError(jsonBindError, nil)
		return c.JSON(http.StatusOK, &responses.SuccessFailureResponse{ErrorMessage: util.StrNotCurrentlyLoggedIn, Success: false})
	}

	userModel, userModelError := util.RetrieveUserModelByUsername(cc.AppContext.Database, loginForm.Username)

	if userModelError != nil {
		raven.CaptureError(userModelError, nil)
		return c.JSON(http.StatusOK, &responses.SuccessFailureResponse{ErrorMessage: util.StrUserNotFoundError, Success: false})
	}

	if err := util.BCryptVerifyPassword(loginForm.Password, userModel.PasswordHash); err != nil {

		dateSession, dateSessionError := session.Get("date-session", cc.Context)

		if dateSessionError != nil {
			return dateSessionError
		}

		dateSession.Options = &sessions.Options{
			Path:     "/",
			MaxAge:   86400 * 7,
			HttpOnly: true,
		}
		dateSession.Values["loggedIn"] = true
		dateSession.Values["userModel"] = userModel
		saveFailed := dateSession.Save(cc.Context.Request(), cc.Context.Response())

		if saveFailed != nil {
			raven.CaptureError(saveFailed, nil)
			return saveFailed
		}

		return cc.Context.Redirect(http.StatusFound, "/dashboard")
	}

	return cc.Context.Redirect(http.StatusFound, "/login")
}

func LogoutAction(c echo.Context) error {

	cc := c.(*util.EndpointContext)

	dateSession, dateSessionError := session.Get("date-session", cc.Context)

	if dateSessionError != nil {
		return dateSessionError
	}

	dateSession.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	}
	dateSession.Values["loggedIn"] = false
	dateSession.Values["userModel"] = nil
	saveFailed := dateSession.Save(cc.Context.Request(), cc.Context.Response())

	if saveFailed != nil {
		raven.CaptureError(saveFailed, nil)
		return saveFailed
	}

	return cc.Context.Redirect(http.StatusFound, "/login")
}
