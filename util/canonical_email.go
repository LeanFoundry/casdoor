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

package util

import (
	"fmt"
	"strings"
)

// CanonicalEmail maps an email that an upstream IdP vouches for to the
// organization's canonical address <local part>@canonicalDomain.
//
// workspaceDomains lists the email domains that must also be proven by the
// IdP's hosted-domain claim (Google "hd"): a consumer account can be registered
// on any address, so for a company domain the email suffix alone proves nothing.
func CanonicalEmail(email string, emailVerified bool, hostedDomain string, canonicalDomain string, workspaceDomains []string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	canonicalDomain = strings.ToLower(strings.TrimSpace(canonicalDomain))
	if canonicalDomain == "" {
		return "", fmt.Errorf("no canonical email domain is configured")
	}

	at := strings.LastIndex(email, "@")
	if at <= 0 || at == len(email)-1 {
		return "", fmt.Errorf("the identity provider returned no valid email")
	}
	local, domain := email[:at], email[at+1:]

	if !emailVerified {
		return "", fmt.Errorf("the identity provider has not verified the email %s", email)
	}

	for _, workspaceDomain := range workspaceDomains {
		if domain == workspaceDomain && !strings.EqualFold(strings.TrimSpace(hostedDomain), domain) {
			return "", fmt.Errorf("the email %s is not an account of the %s organization", email, domain)
		}
	}

	return local + "@" + canonicalDomain, nil
}

// ParseDomainList splits a comma-separated list of domains, lowercased, without blanks.
func ParseDomainList(s string) []string {
	res := []string{}
	for _, domain := range strings.Split(s, ",") {
		domain = strings.ToLower(strings.TrimSpace(domain))
		if domain != "" {
			res = append(res, domain)
		}
	}
	return res
}
