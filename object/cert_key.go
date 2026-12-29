// Copyright 2025 The Casdoor Authors. All Rights Reserved.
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

package object

import (
	"fmt"

	"github.com/go-jose/go-jose/v4"
	"github.com/golang-jwt/jwt/v5"
	dsig "github.com/russellhaering/goxmldsig"
)

// getJwtSigningKey parses the private key of a cert for the signing method of a token
func getJwtSigningKey(method jwt.SigningMethod, cert *Cert) (interface{}, error) {
	privateKey := []byte(cert.PrivateKey)
	switch method.(type) {
	case *jwt.SigningMethodECDSA:
		return jwt.ParseECPrivateKeyFromPEM(privateKey)
	case *jwt.SigningMethodEd25519:
		return jwt.ParseEdPrivateKeyFromPEM(privateKey)
	case *jwt.SigningMethodRSA, *jwt.SigningMethodRSAPSS:
		return jwt.ParseRSAPrivateKeyFromPEM(privateKey)
	}
	return nil, fmt.Errorf("unexpected signing method: %s", method.Alg())
}

func signJwtToken(token *jwt.Token, key interface{}) (string, error) {
	return token.SignedString(key)
}

// getJwtVerifyKey parses the certificate of a cert for the signing method of a token being verified
func getJwtVerifyKey(token *jwt.Token, certificate string) (interface{}, error) {
	switch token.Method.(type) {
	case *jwt.SigningMethodRSA:
		return jwt.ParseRSAPublicKeyFromPEM([]byte(certificate))
	case *jwt.SigningMethodECDSA:
		return jwt.ParseECPublicKeyFromPEM([]byte(certificate))
	}
	return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
}

// newCertXmlSigningContext returns the XML signing context of a cert for SAML
func newCertXmlSigningContext(cert *Cert, certificate string) (*dsig.SigningContext, error) {
	return dsig.NewDefaultSigningContext(&X509Key{PrivateKey: cert.PrivateKey, X509Certificate: certificate}), nil
}

// GetKeyId is the "kid" of the tokens the cert signs: the cert name unless a key id was set
func (p *Cert) GetKeyId() string {
	if p.KeyId != "" {
		return p.KeyId
	}
	return p.Name
}

// getCertificateByKeyId picks the public key that verifies a token: the previous key for the tokens it signed,
// otherwise the current one
func (p *Cert) getCertificateByKeyId(kid string) string {
	if kid != "" && p.PreviousCertificate != "" && kid == p.PreviousKeyId && kid != p.GetKeyId() {
		return p.PreviousCertificate
	}
	return p.Certificate
}

func getPreviousJsonWebKey(cert *Cert) *jose.JSONWebKey {
	if cert.Type != "x509" || cert.PreviousCertificate == "" || cert.PreviousKeyId == "" || cert.PreviousKeyId == cert.GetKeyId() {
		return nil
	}
	return newJsonWebKey(cert, cert.PreviousCertificate, cert.PreviousKeyId)
}
