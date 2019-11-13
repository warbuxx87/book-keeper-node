package managers

import (
	"bitbucket.org/project-alkemi/common-pkg/gen/messages"
	"bitbucket.org/project-alkemi/common-pkg/gen/services"
	"crypto/tls"
	"crypto/x509"
	"github.com/getsentry/raven-go"
	"github.com/sirupsen/logrus"
	"golang.org/x/net/context"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"time"
)

type DataRelayClient struct {
	DataUrl                string
	ClientConnection       *grpc.ClientConn
	DataRelayServiceClient *services.DataRelayServiceClient
	AlkemiMessageQueue     *chan messages.AlkemiMessage
}

func CreateDataRelayClient(dataUrl string, rawMessageQueue *chan messages.AlkemiMessage) *DataRelayClient {

	return &DataRelayClient{
		DataUrl:            dataUrl,
		AlkemiMessageQueue: rawMessageQueue,
	}
}

func (dataRelayClient *DataRelayClient) Connect() error {

	// Hardcoded certificate for cert pinning (Current Dev)
	clientCert := `-----BEGIN CERTIFICATE-----
MIID+TCCAuGgAwIBAgIUbMTrIQWdxdsMiSY0nHjSPFuclT8wDQYJKoZIhvcNAQEL
BQAwgYsxCzAJBgNVBAYTAlVTMRIwEAYDVQQIDAlsb2NhbGhvc3QxEjAQBgNVBAcM
CWxvY2FsaG9zdDESMBAGA1UECgwJbG9jYWxob3N0MRIwEAYDVQQLDAlsb2NhbGhv
c3QxEjAQBgNVBAMMCWxvY2FsaG9zdDEYMBYGCSqGSIb3DQEJARYJbG9jYWxob3N0
MB4XDTE5MDgxMDAzNTgzNVoXDTI5MDgwNzAzNTgzNVowgYsxCzAJBgNVBAYTAlVT
MRIwEAYDVQQIDAlsb2NhbGhvc3QxEjAQBgNVBAcMCWxvY2FsaG9zdDESMBAGA1UE
CgwJbG9jYWxob3N0MRIwEAYDVQQLDAlsb2NhbGhvc3QxEjAQBgNVBAMMCWxvY2Fs
aG9zdDEYMBYGCSqGSIb3DQEJARYJbG9jYWxob3N0MIIBIjANBgkqhkiG9w0BAQEF
AAOCAQ8AMIIBCgKCAQEAyv+K+MJS4hMwY9Vd80/lthUYk3X0W0rs2KqY7e53rFPR
2eRsRWvrRBqTTjxrLCwOmQi2qnkycNB/A2ItfmG3u2S65r66sUTvCe+8D36VkgVe
Em7yhwhBWM2NkJNUank6UgTE27GFl7ANPq4+wgyEfqUKtNxWaQCNis/I0ljMsRa5
ZUaTIreWhQ3z4fRs9QJgSfg9C3bL6CsYCpqh5IT5ji1hGLp36LnpQ8AAaWfa47ol
VlfsQtQG1FhidckDlaVhuvadggh9CPrHKy5BErySgxfWTyrkn06VqYFjzzEBHI1x
hlgsEty6b65yvxjfcR47C9lQsfsCa1UUABYPKVRWsQIDAQABo1MwUTAdBgNVHQ4E
FgQUp3T8UFomjKo3QqH2SZaVDY1SGEkwHwYDVR0jBBgwFoAUp3T8UFomjKo3QqH2
SZaVDY1SGEkwDwYDVR0TAQH/BAUwAwEB/zANBgkqhkiG9w0BAQsFAAOCAQEAiTfh
AeK41Nb5nZX/SYi53lt8tKQfDqOaNWTg2XhN7HXeA30yb1XT+Dw9Oga/ktgXi9Nj
6gRGcXa8k/oy567TVKAwZ95xHhOFCeGJzSwpUFsduNoDTt/08nygcBRPzeQntMn7
AiGKrQ47sjgfrkKphtdzc3eurp7uHJUJBtLBZY3rCECzERVTbTnNjW3LlfTGvFAe
yL6JdMd8zsJuwgtVzjgbo6kdhEe5jSzoGle+VwdUWkm6xEkYvKXr1tI3K7W+T8h0
6bcYXLDenHwhfvBzoU1Va7KRIJFX8bfDCDxEAqgzARFR7IxSBagRVThsGC4iif47
wasu9aeEr2v+4ofbJA==
-----END CERTIFICATE-----`

	certPool := x509.NewCertPool()
	certPool.AppendCertsFromPEM([]byte(clientCert))

	conf := &tls.Config{
		RootCAs: certPool,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, err := grpc.DialContext(ctx, dataRelayClient.DataUrl, grpc.WithTransportCredentials(credentials.NewTLS(conf)), grpc.WithBlock())

	if err != nil {
		return err
	}

	newDataRelayServiceClient := services.NewDataRelayServiceClient(conn)

	dataRelayClient.ClientConnection = conn
	dataRelayClient.DataRelayServiceClient = &newDataRelayServiceClient

	return nil
}

func (dataRelayClient *DataRelayClient) Disconnect() error {

	dataRelayCloseConnectionError := dataRelayClient.ClientConnection.Close()

	if dataRelayCloseConnectionError != nil {
		raven.CaptureError(dataRelayCloseConnectionError, nil)
		return dataRelayCloseConnectionError
	}

	return nil
}

func (dataRelayClient *DataRelayClient) Process() {

	stream, streamError := (*dataRelayClient.DataRelayServiceClient).ReceiveAlkemiCompletedOrders(context.Background(), &messages.Empty{})

	if streamError != nil {
		logrus.Error(streamError)
		return
	}

	for {
		message, messageError := stream.Recv()
		if messageError != nil {
			logrus.Error(messageError)
			// try and reconnect
			connectError := dataRelayClient.Connect()
			if connectError == nil {
				logrus.Info("reconnection successful!")
				go dataRelayClient.Process()
				break // destroy this goroutine for the new one we just created
			} else {
				continue
			}
		}

		logrus.Info("Data Relay Stream message: Type=%s", message.MessageType.String())
	}
}
