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

package controllers

import (
	"fmt"
	"strings"

	"github.com/casdoor/casdoor/form"
	"github.com/casdoor/casdoor/idp"
	"github.com/casdoor/casdoor/object"
	"github.com/casdoor/casdoor/util"
)

// Canonical accounts for Google and Azure AD (Entra ID) logins (tiny-k8s): a login
// as b@gmail.com, b@<workspace domain> or b@<Entra domain> signs in as the local
// user b@<canonical email domain>, bound when it exists, created otherwise,
// with the email marked verified. A canonical user stays bound to the first of
// those accounts that signs in; the others are refused. Each organization can
// set its own domains; one without them uses these app.conf keys or environment
// variables of the same name (Organization.GetCanonicalEmailSettings):
//
//	oauthCanonicalEmailDomain  e.g. idp.example.com; empty keeps stock behavior
//	oauthWorkspaceDomains      comma-separated email domains that must carry Google's hd claim
//
// The allowed domains are each provider's emailRegex, checked before this; a
// Google provider without one is refused.

// canonicalProviderTypes lists the provider types that map to canonical
// accounts, with the user field that holds each one's account ID.
var canonicalProviderTypes = map[string]func(user *object.User) string{
	"Google":  func(user *object.User) string { return user.Google },
	"AzureAD": func(user *object.User) string { return user.AzureAD },
}

func isCanonicalEmailProvider(provider *object.Provider, organization *object.Organization) bool {
	if provider == nil || canonicalProviderTypes[provider.Type] == nil {
		return false
	}
	canonicalDomain, _ := organization.GetCanonicalEmailSettings()
	return canonicalDomain != ""
}

// checkProviderInvitationCode checks the invitation code of a provider sign-up. Such a sign-up fills in no
// username or email, the invitation is bound to the provider's.
func checkProviderInvitationCode(application *object.Application, organization *object.Organization, provider *object.Provider, userInfo *idp.UserInfo, authForm form.AuthForm, lang string) (*object.Invitation, string) {
	authForm.Username, authForm.Email = userInfo.Username, ""
	if userInfo.EmailVerified {
		authForm.Email = userInfo.Email
	}
	invitation, msg := object.CheckInvitationCode(application, organization, &authForm, lang)
	// the invitation may name the provider's own address, which userInfo no longer holds
	if msg != "" && isCanonicalEmailProvider(provider, organization) {
		authForm.Email = userInfo.Extra["email"]
		invitation, msg = object.CheckInvitationCode(application, organization, &authForm, lang)
	}
	return invitation, msg
}

// canonicalizeUserInfo rewrites userInfo to the canonical account. The provider's
// address is kept in userInfo.Extra["email"], which Casdoor stores in the user
// property oauth_<type>_extra.
func canonicalizeUserInfo(provider *object.Provider, organization *object.Organization, userInfo *idp.UserInfo) error {
	hostedDomain := ""
	if userInfo.Extra != nil {
		hostedDomain = userInfo.Extra["hd"]
	}
	// Google's hd claim proves a workspace account; an Azure AD member's UPN
	// domain is already verified by its tenant, which the provider pins.
	canonicalDomain, workspaceDomains := organization.GetCanonicalEmailSettings()
	if provider.Type != "Google" {
		workspaceDomains = nil
	}

	// without the regex any Google account name@<any domain> would become name@<canonical domain>
	if provider.Type == "Google" && provider.EmailRegex == "" {
		return fmt.Errorf("the provider %s needs an Email regex that limits the allowed domains before it can use canonical accounts", provider.Name)
	}

	email, err := util.CanonicalEmail(userInfo.Email, userInfo.EmailVerified, hostedDomain, canonicalDomain, workspaceDomains)
	if err != nil {
		return err
	}

	if userInfo.Extra == nil {
		userInfo.Extra = map[string]string{}
	}
	userInfo.Extra["email"] = strings.ToLower(userInfo.Email)
	userInfo.Email = email
	userInfo.EmailVerified = true
	userInfo.Username = email[:strings.LastIndex(email, "@")]
	return nil
}

// checkCanonicalBinding refuses a user that is already linked to another Google
// or Azure AD account, so the first account that signs in keeps the canonical
// user, and marks the canonical email verified; SetUserOAuthProperties saves
// the user afterwards.
func checkCanonicalBinding(user *object.User, provider *object.Provider, userInfo *idp.UserInfo) error {
	for providerType, getId := range canonicalProviderTypes {
		id := getId(user)
		if id != "" && (providerType != provider.Type || id != userInfo.Id) {
			return fmt.Errorf("the account %s is already linked to another %s account", user.Email, providerType)
		}
	}
	user.EmailVerified = true
	return nil
}
