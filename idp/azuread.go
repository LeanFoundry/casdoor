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
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"golang.org/x/oauth2"
)

// Azure AD (Microsoft Entra ID) sign-in through the v2.0 endpoints of one
// pinned tenant. The tenant is the provider's Domain field: a tenant ID or a
// verified domain of the tenant. The multi-tenant aliases are refused, so only
// accounts of that tenant can sign in, and guests of the tenant are refused, so
// the returned email (the userPrincipalName) is always on a domain the tenant
// has verified.

var (
	azureAdLoginUrl = "https://login.microsoftonline.com"
	azureAdGraphUrl = "https://graph.microsoft.com/v1.0/me?$select=id,userPrincipalName,displayName,mail,userType"
)

var azureAdTenantRegex = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.-]*$`)

// CheckAzureAdTenant reports why tenant can't pin an Azure AD provider, or nil.
func CheckAzureAdTenant(tenant string) error {
	switch strings.ToLower(tenant) {
	case "":
		return fmt.Errorf("the Azure AD provider needs a tenant ID")
	case "common", "organizations", "consumers":
		return fmt.Errorf("the Azure AD tenant %q accepts accounts of any tenant; set the tenant ID or a verified domain of the tenant", tenant)
	}
	if !azureAdTenantRegex.MatchString(tenant) {
		return fmt.Errorf("the Azure AD tenant %q is not a tenant ID or domain", tenant)
	}
	return nil
}

type AzureAdIdProvider struct {
	Client       *http.Client
	Config       *oauth2.Config
	Tenant       string
	CodeVerifier string
}

func NewAzureAdIdProvider(idpInfo *ProviderInfo, redirectUrl string) *AzureAdIdProvider {
	tenant := strings.TrimSpace(idpInfo.HostUrl)
	base := azureAdLoginUrl + "/" + url.PathEscape(tenant) + "/oauth2/v2.0"
	return &AzureAdIdProvider{
		Tenant:       tenant,
		CodeVerifier: idpInfo.CodeVerifier,
		Config: &oauth2.Config{
			ClientID:     idpInfo.ClientId,
			ClientSecret: idpInfo.ClientSecret,
			RedirectURL:  redirectUrl,
			Scopes:       []string{"openid", "profile", "email", "User.Read"},
			Endpoint: oauth2.Endpoint{
				AuthURL:   base + "/authorize",
				TokenURL:  base + "/token",
				AuthStyle: oauth2.AuthStyleInParams,
			},
		},
	}
}

func (idp *AzureAdIdProvider) SetHttpClient(client *http.Client) {
	idp.Client = client
}

func (idp *AzureAdIdProvider) GetToken(code string) (*oauth2.Token, error) {
	if err := CheckAzureAdTenant(idp.Tenant); err != nil {
		return nil, err
	}

	opts := []oauth2.AuthCodeOption{}
	if idp.CodeVerifier != "" {
		opts = append(opts, oauth2.VerifierOption(idp.CodeVerifier))
	}
	ctx := context.Background()
	if idp.Client != nil {
		ctx = context.WithValue(ctx, oauth2.HTTPClient, idp.Client)
	}
	return idp.Config.Exchange(ctx, code, opts...)
}

type azureAdUser struct {
	Id                string `json:"id"`
	UserPrincipalName string `json:"userPrincipalName"`
	DisplayName       string `json:"displayName"`
	Mail              string `json:"mail"`
	UserType          string `json:"userType"`
}

func (idp *AzureAdIdProvider) GetUserInfo(token *oauth2.Token) (*UserInfo, error) {
	req, err := http.NewRequest(http.MethodGet, azureAdGraphUrl, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token.AccessToken)

	client := idp.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Microsoft Graph returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var user azureAdUser
	if err = json.Unmarshal(body, &user); err != nil {
		return nil, err
	}
	if user.Id == "" || user.UserPrincipalName == "" {
		return nil, fmt.Errorf("Microsoft Graph returned no user ID or user principal name")
	}
	// A guest's UPN is <their address with @ as _>#EXT#@<tenant>.onmicrosoft.com:
	// their real address belongs to another tenant or to no tenant at all.
	if strings.EqualFold(user.UserType, "Guest") || strings.Contains(strings.ToUpper(user.UserPrincipalName), "#EXT#") {
		return nil, fmt.Errorf("the account %s is a guest of the tenant; only member accounts can sign in", user.UserPrincipalName)
	}

	upn := strings.ToLower(user.UserPrincipalName)
	return &UserInfo{
		Id:          user.Id,
		Username:    upn,
		DisplayName: user.DisplayName,
		Email:       upn,
		// A member's UPN suffix must be a domain the tenant has verified.
		EmailVerified: true,
		Extra: map[string]string{
			"tenant": idp.Tenant,
			"upn":    upn,
			"mail":   strings.ToLower(user.Mail),
		},
	}, nil
}
