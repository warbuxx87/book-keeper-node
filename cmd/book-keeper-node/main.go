package main

import (
	"bitbucket.org/project-alkemi/book-keeper-node/internal/app/book-keeper-node/api"
	"bitbucket.org/project-alkemi/book-keeper-node/internal/app/book-keeper-node/managers"
	"bitbucket.org/project-alkemi/book-keeper-node/internal/app/book-keeper-node/models"
	"bitbucket.org/project-alkemi/book-keeper-node/internal/app/book-keeper-node/util"
	"bitbucket.org/project-alkemi/book-keeper-node/internal/app/book-keeper-node/views"
	"encoding/base64"
	"encoding/gob"
	"flag"
	"github.com/gorilla/sessions"
	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/sqlite"
	"github.com/labstack/echo-contrib/session"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	uuid "github.com/satori/go.uuid"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/ssh/terminal"
	"html/template"
	"os"
	"strings"
	"syscall"
)

func connectToDatabase() (*gorm.DB, error) {

	database, databaseError := gorm.Open("sqlite3", "datacache.db")

	if databaseError != nil {
		return nil, databaseError
	}

	database.AutoMigrate(&models.UserModel{})
	database.AutoMigrate(&models.EthereumDataModel{})

	// Check to see if the default user exit
	util.CheckForDefaultUser(database)
	util.CheckForEthereumDataModel(database)

	return database, nil

}

func init() {

	logrus.SetOutput(os.Stdout)

	logrus.SetLevel(logrus.InfoLevel)
}

func takePasswordInput(text string) string {

	logrus.Info(text)
	input, _ := terminal.ReadPassword(int(syscall.Stdin))
	return string(input)
}

func main() {

	util.ShowBanner()

	logrus.SetLevel(logrus.InfoLevel)
	logrus.Info("Log Level: Info")

	dev := flag.Bool("dev", false, "Use '$go run ./cmd/... -dev' to set to true, set to use rinkeby test net ")
	prod := flag.Bool("prod", false, "Use '$go run ./cmd/... -prod' to set to true, set to use ethereum prod net")
	flag.Parse()

	databaseConnection, databaseError := connectToDatabase()

	if databaseError != nil {
		logrus.Error(databaseError, nil)
		return
	} else {
		logrus.Info("Successfully connected to database")
	}

	ethereumManager := managers.EthereumManager{}

	if *dev == true {
		ethereumManager.EthereumUrl = "https://rinkeby.infura.io/"
	} else if *prod == true {
		ethereumManager.EthereumUrl = "https://mainnet.infura.io"
	} else {
		logrus.Fatal("No network selected")
	}

	// Create the data context
	dataContext := util.DataContext{}

	dataContext.Database = databaseConnection
	dataContext.EthManager = &ethereumManager

	// Check if the ethereum data model is initialized
	ethereumDataModel, ethereumDataModelError := util.GetEthereumDataModel(dataContext.Database)

	if ethereumDataModelError != nil {
		logrus.Fatal(ethereumDataModelError)
	}

	if ethereumDataModel.Initialized != true {
		logrus.Info("Ethereum Wallet / Contract no initialized")

		firstPassword := strings.TrimSuffix(takePasswordInput("Please input a password for the wallet"), "\n")
		secondPassword := strings.TrimSuffix(takePasswordInput("Please repeat the password"), "\n")

		if firstPassword != secondPassword {
			logrus.Fatal("Passwords do not match")
		}

		logrus.Info("Generating new ethereum wallet")
		recoveryPassword := uuid.NewV4().String()

		ethPublicKey, ethPrivateKey := ethereumManager.CreateNewEthWallet()
		encryptedData, encryptError := util.EncryptData([]byte(ethPrivateKey), firstPassword)
		recoveryData, recoveryDataError := util.EncryptData([]byte(ethPrivateKey), recoveryPassword)

		if encryptError != nil {
			logrus.Fatal(encryptError)
		}

		if recoveryDataError != nil {
			logrus.Fatal(recoveryDataError)
		}

		ethereumDataModel.PublicKey = ethPublicKey
		ethereumDataModel.SecretKey = base64.StdEncoding.EncodeToString(encryptedData)
		ethereumDataModel.RecoveryKey = base64.StdEncoding.EncodeToString(recoveryData)

		ethereumDataModel.Initialized = true

		dataContext.Database.Save(ethereumDataModel)

		logrus.Info("Please save this backup key it will not be shown again")
		logrus.Info("Recovery Password: ", recoveryPassword)
	}

}

func startWebServer(dataContext *util.DataContext) {

	e := echo.New()
	e.Debug = true

	// Register our custom app context
	e.Use(func(h echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			cc := &util.EndpointContext{Context: c, AppContext: dataContext}
			return h(cc)
		}
	})

	e.Static("/static", "assets")

	e.Use(session.Middleware(sessions.NewCookieStore([]byte(uuid.NewV4().String()))))
	e.Use(middleware.Logger())

	templates := make(map[string]*template.Template)

	templates["login.html"] = template.Must(template.ParseFiles("templates/login.html", "templates/base.html"))
	templates["dashboard.html"] = template.Must(template.ParseFiles("templates/dashboard.html", "templates/base.html"))

	e.Renderer = &util.TemplateRegistry{
		Templates: templates,
	}

	gob.Register(models.UserModel{})

	e.HideBanner = true

	e.GET("/", views.RedirectView)
	e.GET("/login", views.LoginView)
	e.GET("/dashboard", views.DashboardView)

	e.GET("/action/logout", api.LogoutAction)
	e.POST("/action/login", api.LoginAction)

	e.Logger.Fatal(e.Start("127.0.0.1:9999"))
}
