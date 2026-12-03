package integrationTest

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	oauthEndpointHTTP "server/internal/modules/oauth/endpoint/http"
	oauthModel "server/internal/modules/oauth/model"
	oauthNetwork "server/internal/modules/oauth/network"
	oauthService "server/internal/modules/oauth/service"
	mcpTransport "server/internal/utils/mcp"
)

const (
	testClientID = "obsi-test"                               // client_id провайдера в тестах
	testKeyID    = "test-key"                                // kid ключа подписи в тестах
	testRedirect = "https://claude.ai/api/mcp/auth_callback" // Адрес возврата в тестах
)

// testLoopbackPaths — пути возврата локальных клиентов в тестах, как в проде
var testLoopbackPaths = []string{"/callback", "/mcp-oauth-callback"}

// noRedirectClient не следует за редиректами: нужен их адрес
var noRedirectClient = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }} //nolint:exhaustruct

// authServer — MCP с фасадом и поддельный Authentik в тесте
type authServer struct {
	url       string          // Адрес MCP
	issuer    string          // issuer поддельного провайдера
	tokenURL  string          // Адрес выдачи токенов поддельного провайдера
	key       *rsa.PrivateKey // Ключ подписи провайдера
	jwksCalls *int            // Сколько раз MCP читал JWKS
}

// newAuthServer поднимает поддельный Authentik и MCP с фасадом, как в main.go
func newAuthServer(t *testing.T, server *sdk.Server) (*httptest.Server, *authServer) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	provider := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		calls++
		json.NewEncoder(writer).Encode(map[string]any{"keys": []map[string]string{{
			"kid": testKeyID, "kty": "RSA", "use": "sig", "alg": "RS256",
			"n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
			"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
		}}})
	}))
	t.Cleanup(provider.Close)

	mux := http.NewServeMux()
	testServer := httptest.NewServer(mux)
	auth := &authServer{
		url: testServer.URL, issuer: provider.URL + "/application/o/obsi-test/",
		tokenURL: provider.URL + "/application/o/token/", key: key, jwksCalls: &calls,
	}
	service := oauthService.NewOAuthService(oauthNetwork.NewOAuthNetwork(provider.URL+"/jwks/"), oauthModel.Config{
		PublicURL: testServer.URL, Issuer: auth.issuer, ClientID: testClientID,
		AuthorizeURL: provider.URL + "/application/o/authorize/", TokenURL: auth.tokenURL,
		LoopbackRedirects: testLoopbackPaths,
	})
	oauthEndpointHTTP.NewOAuthEndpoint(service).Register(mux)
	mux.Handle("GET "+mcpTransport.ResourceMetadataPath, mcpTransport.NewResourceMetadataHandler(testServer.URL))
	mux.Handle("/", mcpTransport.NewHandler(server, service, testServer.URL))
	return testServer, auth
}

// sign подписывает токен; change правит поля до подписи
func (a *authServer) sign(t *testing.T, change func(jwt.MapClaims), key *rsa.PrivateKey, keyID string) string {
	t.Helper()
	claims := jwt.MapClaims{
		"iss": a.issuer, "aud": testClientID, "sub": "user",
		"exp": time.Now().Add(10 * time.Minute).Unix(), "iat": time.Now().Unix(),
	}
	if change != nil {
		change(claims)
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = keyID
	signed, err := token.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return signed
}

// token выдаёт действующий access-токен провайдера
func (a *authServer) token(t *testing.T) string {
	t.Helper()
	return a.sign(t, nil, a.key, testKeyID)
}

// bareAuth поднимает MCP без инструментов
func bareAuth(t *testing.T) *authServer {
	t.Helper()
	testServer, auth := newAuthServer(t, mcpTransport.NewServer("test"))
	t.Cleanup(testServer.Close)
	return auth
}

// mcpStatus отправляет ping с токеном и возвращает код ответа
func (a *authServer) mcpStatus(t *testing.T, token string) int {
	t.Helper()
	request, _ := http.NewRequest(http.MethodPost, a.url+"/", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json, text/event-stream")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	return response.StatusCode
}

// getJSON читает JSON по адресу
func getJSON(t *testing.T, address string) map[string]any {
	t.Helper()
	response, err := http.Get(address)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var body map[string]any
	json.NewDecoder(response.Body).Decode(&body)
	return body
}

// register регистрирует клиента и возвращает код ответа и client_id
func (a *authServer) register(t *testing.T, redirect string) (int, string) {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"client_name": "test", "redirect_uris": []string{redirect}})
	response, err := http.Post(a.url+"/oauth/register", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var res map[string]any
	json.NewDecoder(response.Body).Decode(&res)
	clientID, _ := res["client_id"].(string)
	return response.StatusCode, clientID
}

func TestDiscovery(t *testing.T) {
	auth := bareAuth(t)
	resource := getJSON(t, auth.url+mcpTransport.ResourceMetadataPath)
	if servers, _ := resource["authorization_servers"].([]any); len(servers) != 1 || servers[0] != auth.url {
		t.Fatalf("authorization_servers: %v", resource["authorization_servers"])
	}
	metadata := getJSON(t, auth.url+"/.well-known/oauth-authorization-server")
	if metadata["issuer"] != auth.url || metadata["registration_endpoint"] != auth.url+"/oauth/register" ||
		metadata["authorization_endpoint"] != auth.url+"/oauth/authorize" || metadata["token_endpoint"] != auth.tokenURL {
		t.Fatalf("metadata: %v", metadata)
	}
	response, err := http.Post(auth.url+"/", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if !strings.Contains(response.Header.Get("WWW-Authenticate"), "resource_metadata=") {
		t.Fatalf("WWW-Authenticate: %q", response.Header.Get("WWW-Authenticate"))
	}
}

func TestRegisterGivesProviderClient(t *testing.T) {
	auth := bareAuth(t)
	for _, redirect := range []string{testRedirect, "http://localhost:5555/callback", "http://127.0.0.1:1/mcp-oauth-callback"} {
		if status, clientID := auth.register(t, redirect); status != http.StatusCreated || clientID != testClientID {
			t.Errorf("%s: %d %q", redirect, status, clientID)
		}
	}
	for _, redirect := range []string{"https://evil.example/cb", "http://localhost:5555/other", "http://evil.example/callback", "https://claude.ai/other"} {
		if status, _ := auth.register(t, redirect); status != http.StatusBadRequest {
			t.Errorf("%s: %d", redirect, status)
		}
	}
}

func TestAuthorizeRedirectsToAuthentik(t *testing.T) {
	auth := bareAuth(t)
	query := url.Values{
		"client_id": {testClientID}, "redirect_uri": {testRedirect}, "response_type": {"code"},
		"code_challenge": {"abc"}, "code_challenge_method": {"S256"}, "state": {"s1"},
		"scope": {"profile"}, "resource": {auth.url},
	}
	response, err := noRedirectClient.Get(auth.url + "/oauth/authorize?" + query.Encode())
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusFound {
		t.Fatalf("status %d", response.StatusCode)
	}
	location, _ := url.Parse(response.Header.Get("Location"))
	params := location.Query()
	if !strings.HasSuffix(location.Path, "/application/o/authorize/") {
		t.Errorf("path %s", location.Path)
	}
	if params.Get("scope") != "profile openid offline_access" {
		t.Errorf("scope %q", params.Get("scope"))
	}
	if params.Has("resource") {
		t.Error("resource must not go to Authentik")
	}
	for _, key := range []string{"client_id", "redirect_uri", "response_type", "code_challenge", "code_challenge_method", "state"} {
		if params.Get(key) != query.Get(key) {
			t.Errorf("%s: %q", key, params.Get(key))
		}
	}
}

func TestTokenChecks(t *testing.T) {
	auth := bareAuth(t)
	if status := auth.mcpStatus(t, auth.token(t)); status != http.StatusOK {
		t.Fatalf("valid token: %d", status)
	}
	otherKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	hmacToken, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"iss": auth.issuer, "aud": testClientID, "exp": time.Now().Add(time.Minute).Unix(),
	}).SignedString(auth.key.N.Bytes())
	cases := map[string]string{
		"чужой issuer":    auth.sign(t, func(c jwt.MapClaims) { c["iss"] = "https://auth.example/application/o/obsi-kss/" }, auth.key, testKeyID),
		"чужой client_id": auth.sign(t, func(c jwt.MapClaims) { c["aud"] = "obsi-kss" }, auth.key, testKeyID),
		"просрочен":       auth.sign(t, func(c jwt.MapClaims) { c["exp"] = time.Now().Add(-time.Minute).Unix() }, auth.key, testKeyID),
		"без срока":       auth.sign(t, func(c jwt.MapClaims) { delete(c, "exp") }, auth.key, testKeyID),
		"чужой ключ":      auth.sign(t, nil, otherKey, testKeyID),
		"незнакомый kid":  auth.sign(t, nil, otherKey, "other"),
		"HMAC":            hmacToken,
		"мусор":           "garbage",
	}
	for name, token := range cases {
		if status := auth.mcpStatus(t, token); status != http.StatusUnauthorized {
			t.Errorf("%s: %d", name, status)
		}
	}
}

func TestUnknownKeyIDDoesNotFloodAuthentik(t *testing.T) {
	auth := bareAuth(t)
	otherKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	auth.mcpStatus(t, auth.token(t))
	for range 5 {
		auth.mcpStatus(t, auth.sign(t, nil, otherKey, "other"))
	}
	if *auth.jwksCalls != 1 {
		t.Fatalf("JWKS read %d times", *auth.jwksCalls)
	}
}
