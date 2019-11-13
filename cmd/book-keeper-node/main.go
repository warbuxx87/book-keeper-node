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
	"fmt"
	"github.com/awnumar/memguard"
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

	memguard.CatchInterrupt()

	// Purge the session when we return
	defer memguard.Purge()

	util.ShowBanner()

	logrus.SetLevel(logrus.InfoLevel)
	logrus.Info("Log Level: Info")

	dev := flag.Bool("dev", false, "Use '-dev' to use rinkeby test net ")
	prod := flag.Bool("prod", false, "Use '-prod' to ethereum main net")
	url := flag.String("url", "", "Use '-url' to point to your own node")
	dataUrl := flag.String("dataUrl", "localhost:7771", "Use '-dataUrl' to point to the data relays")
	web := flag.Bool("web", false, "Use '-web' to use web frontend")
	export := flag.Bool("export", false, "Use '-export' to export ethereum wallet info")
	initNode := flag.Bool("init", false, "Use '-init' to initialize the node")
	forceInitNode := flag.Bool("forceInit", false, "Use '-forceInit' to re initialize a node")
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
	} else if *url != "" {
		ethereumManager.EthereumUrl = *url
	} else if *export == true {
		logrus.Info("Export option selected")
	} else if *initNode == true {
		logrus.Info("Initialization option selected")
	} else {
		logrus.Fatal("No network selected")
	}

	// Create the data context
	dataContext := util.DataContext{}

	dataContext.Database = databaseConnection
	dataContext.EthManager = &ethereumManager

	dataRelayClient := managers.CreateDataRelayClient(*dataUrl)

	dataContext.DataRelayClient = dataRelayClient

	// Check if the ethereum data model is initialized
	ethereumDataModel, ethereumDataModelError := util.GetEthereumDataModel(dataContext.Database)

	if ethereumDataModelError != nil {
		logrus.Fatal(ethereumDataModelError)
	}

	if ethereumDataModel.Initialized != true {
		generateWallet(&dataContext, ethereumDataModel)
		return
	}
	
	if ethereumDataModel.Initialized == true && *initNode == true && *forceInitNode == false {
		logrus.Warn("Node is already initialized..")
		logrus.Warn("If you want to reinitialize please pass the -forceInit flag")
		return
	}

	if *initNode == true && *forceInitNode == true {
		generateWallet(&dataContext, ethereumDataModel)
		return
	}

	unlockWalletPassword := strings.TrimSuffix(takePasswordInput("Please enter password to unlock password"), "\n")

	decodedSecretKeyBytes, decodedSecretKeyBytesError := base64.RawStdEncoding.DecodeString(ethereumDataModel.SecretKey)

	if decodedSecretKeyBytesError != nil {
		logrus.Fatal(decodedSecretKeyBytesError)
	}

	encryptedData, encryptError := util.DecryptData(decodedSecretKeyBytes, unlockWalletPassword)

	if encryptError != nil {
		logrus.Error(encryptError)
		logrus.Fatal("Could not decrypt wallet")
	}

	dataContext.EthManager.EthereumAddress = ethereumDataModel.PublicKey
	dataContext.EthManager.EthereumPrivateKey = memguard.NewEnclave(encryptedData)

	logrus.Info("Wallet unlocked")

	logrus.Info("Checking for required amount in smart contract")

	smartContractResult, smartContractResultError := verifySmartContract(dataContext)

	if smartContractResultError != nil {
		logrus.Fatal(smartContractResultError)
	}

	if smartContractResult != true {
		logrus.Fatal("Smart contract is currently invalid check amount")
	}

	logrus.Info("Smart contract valid proceeding")

	if *export == true {

		exportKeys(&dataContext)

	} else {

		dataRelayConnectError := dataContext.DataRelayClient.Connect()

		if dataRelayConnectError != nil {
			logrus.Fatal(dataRelayConnectError)
		}

		go dataContext.DataRelayClient.Process()

		defer func() {
			dataRelayClientDisconnectError := dataContext.DataRelayClient.Disconnect()

			if dataRelayClientDisconnectError != nil {
				logrus.Error(dataRelayClientDisconnectError)
			}
		}()

		if *web == true {
			startWebServer(&dataContext)
		} else {
			startCLI(&dataContext)
		}
	}

}

func generateWallet(dataContext *util.DataContext, ethereumDataModel *models.EthereumDataModel) {

	logrus.Info("Initializing Ethereum Wallet / Contract")

	firstPassword := strings.TrimSuffix(takePasswordInput("Please input a password for the wallet"), "\n")
	secondPassword := strings.TrimSuffix(takePasswordInput("Please repeat the password"), "\n")

	if firstPassword != secondPassword {
		logrus.Fatal("Passwords do not match")
	}

	logrus.Info("Generating new ethereum wallet")
	recoveryPassword := uuid.NewV4().String()

	ethPublicKey, ethPrivateKey := dataContext.EthManager.CreateNewEthWallet()
	encryptedData, encryptError := util.EncryptData([]byte(ethPrivateKey), firstPassword)
	recoveryData, recoveryDataError := util.EncryptData([]byte(ethPrivateKey), recoveryPassword)

	if encryptError != nil {
		logrus.Fatal(encryptError)
	}

	if recoveryDataError != nil {
		logrus.Fatal(recoveryDataError)
	}

	ethereumDataModel.PublicKey = ethPublicKey
	ethereumDataModel.SecretKey = base64.RawStdEncoding.EncodeToString(encryptedData)
	ethereumDataModel.RecoveryKey = base64.RawStdEncoding.EncodeToString(recoveryData)

	ethereumDataModel.Initialized = true

	dataContext.Database.Save(ethereumDataModel)

	logrus.Info("Please save this backup key it will not be shown again")
	logrus.Info("Recovery Password: ", recoveryPassword)
}

func exportKeys(dataContext *util.DataContext) {
	privateKeyUnlocked, privateKeyOpenError := dataContext.EthManager.EthereumPrivateKey.Open()

	if privateKeyOpenError != nil {
		logrus.Fatal(privateKeyOpenError)
	}

	fmt.Println()
	logrus.Info("Ethereum - Export")
	logrus.Info("#####################################")
	_, _ = os.Stderr.WriteString("Public: " + dataContext.EthManager.EthereumAddress)
	_, _ = os.Stderr.WriteString("\n")
	_, _ = os.Stderr.WriteString("Private: " + privateKeyUnlocked.String())
	_, _ = os.Stderr.WriteString("\n")
	logrus.Info("#####################################")

	defer privateKeyUnlocked.Seal()
}

func startCLI(dataContext *util.DataContext) {

	logrus.Info(dataContext.EthManager.GetEthWalletBalance())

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

func verifySmartContract(dataContext util.DataContext) (bool, error) {

	return true, nil
}
