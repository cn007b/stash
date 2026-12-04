// @see: ed/sh/docker/examples.keycloak.sh
// @see: ed/l/go/examples/3rdparty/keycloak/http.server1.go
// @example:
// cd ed/l/go/examples/3rdparty/keycloak
// go run http.server2.go
//
// curl 'http://localhost:8082/health'
// curl -H "Authorization: Bearer $t" 'http://localhost:8082/healthWithAuth'

package main

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
)

const (
	KEY_CLOAK_BASE_URL = "http://localhost:8080"
	KEY_CLOAK_REALM    = "Test2"
)

func main() {
	http.HandleFunc("/health", health)
	http.HandleFunc("/healthWithAuth", healthWithAuth)

	_ = http.ListenAndServe(":8082", nil)
}

func s(w http.ResponseWriter, okFormat string, errFormat string, a ...any) {
	if okFormat != "" {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(fmt.Sprintf(`{"status": "ok", "data": `+okFormat+`}`, a...)))
		return
	}

	_, _ = w.Write([]byte(fmt.Sprintf(`{"status": "error", "data": `+errFormat+`}`, a...)))
}

func health(w http.ResponseWriter, r *http.Request) {
	s(w, `"Server 2 works."`, "")
}

func healthWithAuth(w http.ResponseWriter, r *http.Request) {
	t := r.Header.Get("Authorization")
	t = strings.TrimPrefix(t, "Bearer ")

	ctx := r.Context()
	u := fmt.Sprintf("%s/realms/%s", KEY_CLOAK_BASE_URL, KEY_CLOAK_REALM)
	provider, err := oidc.NewProvider(ctx, u)
	if err != nil {
		s(w, "", `"failed to create auth provider, err: %v"`, err)
		return
	}

	verifier := provider.Verifier(&oidc.Config{
		SkipClientIDCheck:    true,
		SupportedSigningAlgs: []string{oidc.RS256},
	})
	tok, err := verifier.Verify(r.Context(), t)
	if err != nil {
		s(w, "", `"failed to verify token, err: %v"`, err)
		return
	}

	// @TODO: Check Audience, tok.Claims, etc.

	_ = tok
	/*
		Value should look like this:
		{
		    "Issuer": "http://localhost:8080/realms/Test1",
		    "Audience": [ "broker", "account" ],
		    "Subject": "d0abcd25-5521-40cd-affe-0e1f110ce618",
		    "Expiry": "2026-12-02T18:51:53+01:00",
		    "IssuedAt": "2026-12-02T18:46:53+01:00",
		    "Nonce": "",
		    "AccessTokenHash": {"exp":1796233913,"iat":1796233613,"jti":"onrtcc:98b290f7-1f7f-59ec-54f0-26091dad8077","iss":"http://localhost:8080/realms/Test1","aud":["broker","account"],"sub":"d0abcd25-5521-40cd-affe-0e1f110ce618","typ":"Bearer","azp":"Service1ToService2","sid":"qoY26X8HKI4S0xNCsT-TJ6aU","acr":"1","allowed-origins":["/*"],"realm_access":{"roles":["offline_access","uma_authorization","default-roles-test1"]},"resource_access":{"broker":{"roles":["read-token"]},"account":{"roles":["manage-account","manage-account-links","view-profile"]}},"scope":"profile email","clientHost":"172.17.0.1","email_verified":false,"preferred_username":"service-account-service1toservice2","clientAddress":"172.17.0.1","client_id":"Service1ToService2"}
		}
	*/

	s(w, `"Server 2 works."`, "")
}
