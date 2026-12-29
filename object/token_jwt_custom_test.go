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

package object

import (
	"testing"
)

func TestCustomClaimsKeepProtocolClaims(t *testing.T) {
	names := []string{"iss", "sub", "aud", "azp", "exp", "nbf", "iat", "jti", "nonce", "scope", "tokenType", "auth_time", "at_hash", "c_hash", "sid"}
	attributes := []*JwtItem{}
	fields := []string{}
	properties := map[string]string{}
	for _, name := range names {
		attributes = append(attributes, &JwtItem{Name: name, Category: "Static Value", Value: "forged", Type: "String"})
		fields = append(fields, "Properties."+name)
		properties[name] = "forged"
	}
	claims := Claims{User: &User{Properties: properties}}

	for source, res := range map[string]map[string]interface{}{
		"token attribute": getClaimsCustom(claims, nil, attributes),
		"property field":  getClaimsCustom(claims, fields, nil),
	} {
		for _, name := range names {
			if res[name] == "forged" {
				t.Errorf("%s replaced the claim %s", source, name)
			}
		}
	}
}
