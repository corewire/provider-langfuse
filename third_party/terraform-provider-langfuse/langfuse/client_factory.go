package langfuse

import "github.com/Breee/terraform-provider-langfuse/langfuse/publicapi"

func newPublicAPIClient(host, publicKey, privateKey string) *publicapi.ClientWithResponses {
	api, err := publicapi.NewClientWithResponses(host, publicapi.WithRequestEditorFn(basicAuth(publicKey, privateKey)))
	if err != nil {
		// Unreachable: only client options can fail, and WithRequestEditorFn never does.
		panic(err)
	}
	return api
}

type clientFactoryImpl struct {
	host             string
	adminApiKey      string
	projectPublicKey string
	projectSecretKey string
}

type ClientFactory interface {
	NewAdminClient() AdminClient
	NewOrganizationClient(publicKey, privateKey string) OrganizationClient
	NewLlmConnectionsClient(publicKey, privateKey string) LlmConnectionsClient
	// NewPublicAPIClient returns the generated public API client authenticated with the given API key pair.
	NewPublicAPIClient(publicKey, privateKey string) publicapi.ClientInterface
}

func NewClientFactory(host, adminApiKey string) ClientFactory {
	return &clientFactoryImpl{
		host:        host,
		adminApiKey: adminApiKey,
	}
}

// NewClientFactoryWithProjectKeys sets the project key pair used when a resource configures none.
func NewClientFactoryWithProjectKeys(host, adminApiKey, projectPublicKey, projectSecretKey string) ClientFactory {
	return &clientFactoryImpl{
		host:             host,
		adminApiKey:      adminApiKey,
		projectPublicKey: projectPublicKey,
		projectSecretKey: projectSecretKey,
	}
}

func (cf *clientFactoryImpl) NewAdminClient() AdminClient {
	return NewAdminClient(cf.host, cf.adminApiKey)
}

func (cf *clientFactoryImpl) NewOrganizationClient(publicKey, privateKey string) OrganizationClient {
	return NewOrganizationClient(cf.host, publicKey, privateKey)
}

func (cf *clientFactoryImpl) NewLlmConnectionsClient(publicKey, privateKey string) LlmConnectionsClient {
	publicKey, privateKey = cf.projectKeys(publicKey, privateKey)
	return NewLlmConnectionsClient(cf.host, publicKey, privateKey)
}

func (cf *clientFactoryImpl) NewPublicAPIClient(publicKey, privateKey string) publicapi.ClientInterface {
	publicKey, privateKey = cf.projectKeys(publicKey, privateKey)
	return newPublicAPIClient(cf.host, publicKey, privateKey).ClientInterface
}

func (cf *clientFactoryImpl) projectKeys(publicKey, privateKey string) (string, string) {
	if publicKey == "" && privateKey == "" {
		return cf.projectPublicKey, cf.projectSecretKey
	}
	return publicKey, privateKey
}
