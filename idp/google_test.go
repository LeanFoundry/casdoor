// Copyright 2026 The Casdoor Authors. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package idp

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"io"
	"math/big"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type certTransport string

func (body certTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(string(body)))}, nil
}

func TestGoogleOneTap(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	encode := base64.RawURLEncoding.EncodeToString
	certs, err := json.Marshal(map[string]any{"keys": []map[string]string{{"kid": "k", "kty": "RSA", "alg": "RS256", "n": encode(key.N.Bytes()), "e": encode(big.NewInt(int64(key.E)).Bytes())}}})
	if err != nil {
		t.Fatal(err)
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"iss": "https://accounts.google.com", "aud": "client", "sub": "1", "exp": time.Now().Add(time.Hour).Unix(), "iat": time.Now().Unix(),
		"email": "a@corp.example", "email_verified": true, "hd": "corp.example",
	})
	token.Header["kid"] = "k"
	credential, err := token.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}

	provider := NewGoogleIdProvider("client", "secret", "")
	provider.SetHttpClient(&http.Client{Transport: certTransport(certs)})
	oauthToken, err := provider.GetToken(GoogleIdTokenKey + `-{"credential": "` + credential + `"}`)
	if err != nil {
		t.Fatal(err)
	}
	userInfo, err := provider.GetUserInfo(oauthToken)
	if err != nil {
		t.Fatal(err)
	}
	if userInfo.Email != "a@corp.example" || !userInfo.EmailVerified || userInfo.Extra["hd"] != "corp.example" {
		t.Errorf("unexpected user info %+v", userInfo)
	}
}
