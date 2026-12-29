// Copyright 2021 The Casdoor Authors. All Rights Reserved.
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
	"net/mail"
	"net/url"
	"regexp"
	"strings"
)

var (
	ReWhiteSpace               *regexp.Regexp
	ReFieldWhiteList           *regexp.Regexp
	ReFieldWhiteListIdentifier *regexp.Regexp
	ReUserName                 *regexp.Regexp
	ReUserNameWithEmail        *regexp.Regexp
	ReUserNameStored           *regexp.Regexp
)

func init() {
	ReWhiteSpace, _ = regexp.Compile(`\s`)
	ReFieldWhiteList, _ = regexp.Compile(`^[A-Za-z0-9]+$`)
	ReFieldWhiteListIdentifier, _ = regexp.Compile(`^[A-Za-z][A-Za-z0-9_]*$`)
	ReUserName, _ = regexp.Compile("^[a-zA-Z0-9]+([-._][a-zA-Z0-9]+)*$")
	ReUserNameWithEmail, _ = regexp.Compile(`^(?:[a-zA-Z0-9]+([-._][a-zA-Z0-9]+)*|[a-zA-Z0-9._%+'-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,})$`) // Add support for email formats
	// looser than the two above and not anchored at both ends: what users created by sign-ups, syncers and init data keep
	ReUserNameStored, _ = regexp.Compile(`^([a-zA-Z0-9]+([-._][a-zA-Z0-9]+)*)|([a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,})$`)
}

func IsEmailValid(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}

func IsRegexp(s string) (bool, error) {
	if _, err := regexp.Compile(s); err != nil {
		return false, err
	}
	return regexp.QuoteMeta(s) != s, nil
}

func IsInvitationCodeMatch(pattern string, invitationCode string) (bool, error) {
	// the group keeps ^ and $ around the whole pattern when it has alternatives
	return regexp.MatchString("^(?:"+pattern+")$", invitationCode)
}

var secretFields = []string{
	"password", "passwordsalt", "clientsecret", "clientsecret2", "accesssecret", "secretkey",
	"privatekey", "totpsecret", "recoverycodes", "masterpassword", "masterverificationcode",
	"defaultpassword", "passwordobfuscatorkey", "sshpassword", "faceids",
	"refreshtoken", "refreshtokenhash", "idtoken", "idtokenhash", "originaltoken",
	"originalrefreshtoken", "registrationaccesstoken", "codechallenge", "accesstokenhash",
	"managedaccounts", "mfaaccounts", "httpheaders", "kerberoskeytab",
}

func FilterField(field string) bool {
	if !ReFieldWhiteList.MatchString(field) {
		return false
	}
	return !InSlice(secretFields, strings.ToLower(field))
}

// FilterSQLIdentifier validates that field is a safe SQL column identifier.
// It allows letters, digits, and underscores (e.g. "id_card", "created_time"),
// and requires the name to start with a letter to block numeric/special-char attacks.
func FilterSQLIdentifier(field string) bool {
	return ReFieldWhiteListIdentifier.MatchString(field)
}

func IsValidOrigin(origin string) (bool, error) {
	urlObj, err := url.Parse(origin)
	if err != nil {
		return false, err
	}
	if urlObj == nil {
		return false, nil
	}

	originHostOnly := ""
	if urlObj.Host != "" {
		originHostOnly = fmt.Sprintf("%s://%s", urlObj.Scheme, urlObj.Hostname())
	}

	res := originHostOnly == "http://localhost" || originHostOnly == "https://localhost" || originHostOnly == "http://127.0.0.1"
	return res, nil
}
