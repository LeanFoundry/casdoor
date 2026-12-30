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

package object

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/LeanFoundry/door/i18n"
	"github.com/LeanFoundry/door/idp"
	"github.com/LeanFoundry/door/util"
	"github.com/beego/beego/v2/server/web/context"
	"github.com/xorm-io/core"
)

type Provider struct {
	Owner       string `xorm:"varchar(100) notnull pk" json:"owner"`
	Name        string `xorm:"varchar(100) notnull pk unique" json:"name"`
	CreatedTime string `xorm:"varchar(100)" json:"createdTime"`

	DisplayName       string            `xorm:"varchar(100)" json:"displayName"`
	Category          string            `xorm:"varchar(100)" json:"category"`
	Type              string            `xorm:"varchar(100)" json:"type"`
	SubType           string            `xorm:"varchar(100)" json:"subType"`
	Method            string            `xorm:"varchar(100)" json:"method"`
	ClientId          string            `xorm:"varchar(200)" json:"clientId"`
	ClientSecret      string            `xorm:"varchar(3000)" json:"clientSecret"`
	ClientId2         string            `xorm:"varchar(100)" json:"clientId2"`
	ClientSecret2     string            `xorm:"varchar(500)" json:"clientSecret2"`
	Cert              string            `xorm:"varchar(100)" json:"cert"`
	CustomAuthUrl     string            `xorm:"varchar(200)" json:"customAuthUrl"`
	CustomTokenUrl    string            `xorm:"varchar(200)" json:"customTokenUrl"`
	CustomUserInfoUrl string            `xorm:"varchar(200)" json:"customUserInfoUrl"`
	CustomLogoutUrl   string            `xorm:"varchar(200)" json:"customLogoutUrl"`
	CustomLogo        string            `xorm:"varchar(200)" json:"customLogo"`
	Scopes            string            `xorm:"varchar(200)" json:"scopes"`
	UserMapping       map[string]string `xorm:"varchar(500)" json:"userMapping"`
	HttpHeaders       map[string]string `xorm:"varchar(500)" json:"httpHeaders"`

	Host       string `xorm:"varchar(100)" json:"host"`
	Port       int    `json:"port"`
	DisableSsl bool   `json:"disableSsl"`                  // Deprecated: Use SslMode instead. If the provider type is WeChat, DisableSsl means EnableQRCode, if type is Google, it means sync phone number
	SslMode    string `xorm:"varchar(100)" json:"sslMode"` // "Auto" (empty means Auto), "Enable", "Disable"
	Title      string `xorm:"varchar(100)" json:"title"`
	Content    string `xorm:"mediumtext" json:"content"` // If provider type is WeChat, Content means QRCode string by Base64 encoding
	Receiver   string `xorm:"varchar(100)" json:"receiver"`

	RegionId     string `xorm:"varchar(100)" json:"regionId"`
	SignName     string `xorm:"varchar(100)" json:"signName"`
	TemplateCode string `xorm:"varchar(100)" json:"templateCode"`
	BodyTemplate string `xorm:"mediumtext" json:"bodyTemplate"` // If provider type is Custom HTTP SMS, BodyTemplate is the request body with {phoneNumber}, {code} and {content} placeholders
	AppId        string `xorm:"varchar(100)" json:"appId"`

	Endpoint         string `xorm:"varchar(1000)" json:"endpoint"`
	IntranetEndpoint string `xorm:"varchar(100)" json:"intranetEndpoint"`
	Domain           string `xorm:"varchar(100)" json:"domain"`
	Bucket           string `xorm:"varchar(100)" json:"bucket"`
	PathPrefix       string `xorm:"varchar(100)" json:"pathPrefix"`

	Metadata               string `xorm:"mediumtext" json:"metadata"`
	IdP                    string `xorm:"mediumtext" json:"idP"`
	IssuerUrl              string `xorm:"varchar(100)" json:"issuerUrl"`
	EnableSignAuthnRequest bool   `json:"enableSignAuthnRequest"`
	EmailRegex             string `xorm:"varchar(200)" json:"emailRegex"`

	ProviderUrl string `xorm:"varchar(200)" json:"providerUrl"`
	EnableProxy bool   `json:"enableProxy"`
	EnablePkce  bool   `json:"enablePkce"`

	RequireMessageAuthenticator bool `json:"requireMessageAuthenticator"`

	State string `xorm:"varchar(100)" json:"state"`
}

func GetMaskedProvider(provider *Provider, isMaskEnabled bool) *Provider {
	if !isMaskEnabled {
		return provider
	}

	if provider == nil {
		return nil
	}

	if provider.ClientSecret != "" {
		provider.ClientSecret = "***"
	}

	if provider.Category != "Email" {
		if provider.ClientSecret2 != "" {
			provider.ClientSecret2 = "***"
		}
	}

	provider.HttpHeaders = getMaskedHttpHeaders(provider.HttpHeaders)

	if isProviderMetadataSecret(provider) && provider.Metadata != "" {
		provider.Metadata = "***"
	}

	return provider
}

func isProviderMetadataSecret(provider *Provider) bool {
	return provider.Type == "Google Chat"
}

func getMaskedHttpHeaders(headers map[string]string) map[string]string {
	if headers == nil {
		return nil
	}

	res := map[string]string{}
	for key, value := range headers {
		if value != "" {
			value = "***"
		}
		res[key] = value
	}
	return res
}

func IsHttpHeadersMasked(headers map[string]string) bool {
	for _, value := range headers {
		if value == "***" {
			return true
		}
	}
	return false
}

func RestoreMaskedHttpHeaders(headers map[string]string, oldHeaders map[string]string) map[string]string {
	for key, value := range headers {
		if value == "***" {
			headers[key] = oldHeaders[key]
		}
	}
	return headers
}

func GetMaskedProviders(providers []*Provider, isMaskEnabled bool) []*Provider {
	if !isMaskEnabled {
		return providers
	}

	for _, provider := range providers {
		provider = GetMaskedProvider(provider, isMaskEnabled)
	}
	return providers
}

func getProviderFilterField(field string) string {
	if strings.EqualFold(field, "content") || strings.EqualFold(field, "metadata") {
		return ""
	}
	return field
}

func GetProviderCount(owner, field, value string) (int64, error) {
	session := GetSession("", -1, -1, getProviderFilterField(field), value, "", "")
	return session.Where("owner = ? or owner = ? ", "admin", owner).Count(&Provider{})
}

func GetGlobalProviderCount(field, value string) (int64, error) {
	session := GetSession("", -1, -1, field, value, "", "")
	return session.Count(&Provider{})
}

func GetProviders(owner string) ([]*Provider, error) {
	providers := []*Provider{}
	err := ormer.Engine.Where("owner = ? or owner = ? ", "admin", owner).Desc("created_time").Find(&providers, &Provider{})
	if err != nil {
		return providers, err
	}

	return providers, nil
}

func GetProvidersByCategory(owner string, category string) ([]*Provider, error) {
	providers := []*Provider{}
	err := ormer.Engine.Where("(owner = ? or owner = ?) and category = ?", "admin", owner, category).Desc("created_time").Find(&providers, &Provider{})
	if err != nil {
		return providers, err
	}

	return providers, nil
}

func GetGlobalProviders() ([]*Provider, error) {
	providers := []*Provider{}
	err := ormer.Engine.Desc("created_time").Find(&providers)
	if err != nil {
		return providers, err
	}

	return providers, nil
}

func GetPaginationProviders(owner string, offset, limit int, field, value, sortField, sortOrder string) ([]*Provider, error) {
	providers := []*Provider{}
	session := GetSession("", offset, limit, getProviderFilterField(field), value, sortField, sortOrder)
	err := session.Where("owner = ? or owner = ? ", "admin", owner).Find(&providers)
	if err != nil {
		return providers, err
	}

	return providers, nil
}

func GetPaginationGlobalProviders(offset, limit int, field, value, sortField, sortOrder string) ([]*Provider, error) {
	providers := []*Provider{}
	session := GetSession("", offset, limit, field, value, sortField, sortOrder)
	err := session.Find(&providers)
	if err != nil {
		return providers, err
	}

	return providers, nil
}

func getProvider(owner string, name string) (*Provider, error) {
	if owner == "" || name == "" {
		return nil, nil
	}

	provider := Provider{Name: name}
	existed, err := ormer.Engine.Get(&provider)
	if err != nil {
		return &provider, err
	}

	if existed {
		return &provider, nil
	} else {
		return nil, nil
	}
}

func GetProvider(id string) (*Provider, error) {
	owner, name, err := util.GetOwnerAndNameFromIdWithError(id)
	if err != nil {
		return nil, err
	}
	return getProvider(owner, name)
}

func UpdateProvider(id string, provider *Provider) (bool, error) {
	owner, name, err := util.GetOwnerAndNameFromIdWithError(id)
	if err != nil {
		return false, err
	}
	p, err := getProvider(owner, name)
	if err != nil {
		return false, err
	} else if p == nil {
		return false, nil
	}

	provider.HttpHeaders = RestoreMaskedHttpHeaders(provider.HttpHeaders, p.HttpHeaders)

	if provider.EmailRegex != "" {
		_, err := regexp.Compile(provider.EmailRegex)
		if err != nil {
			return false, err
		}
	}

	if provider.Type == "AzureAD" {
		provider.Domain = strings.TrimSpace(provider.Domain)
		if err := idp.CheckAzureAdTenant(provider.Domain); err != nil {
			return false, err
		}
	}

	if provider.Type == ProviderTypeLocalFileSystem {
		for _, component := range strings.Split(provider.PathPrefix, "/") {
			if component == ".." {
				return false, fmt.Errorf("the pathPrefix: %s is not allowed", provider.PathPrefix)
			}
		}
	}

	if name != provider.Name {
		err := providerChangeTrigger(owner, name, provider.Name)
		if err != nil {
			return false, err
		}
	}

	session := ormer.Engine.ID(core.PK{owner, provider.Name}).AllCols()
	if provider.ClientSecret == "***" {
		session = session.Omit("client_secret")
	}
	if provider.ClientSecret2 == "***" {
		session = session.Omit("client_secret2")
	}
	if provider.Metadata == "***" && isProviderMetadataSecret(provider) {
		session = session.Omit("metadata")
	}

	if provider.Type == "Tencent Cloud COS" {
		provider.Endpoint = util.GetEndPoint(provider.Endpoint)
		provider.IntranetEndpoint = util.GetEndPoint(provider.IntranetEndpoint)
	}

	affected, err := session.Update(provider)
	if err != nil {
		return false, err
	}

	return affected != 0, nil
}

func AddProvider(provider *Provider) (bool, error) {
	if provider.Type == "Tencent Cloud COS" {
		provider.Endpoint = util.GetEndPoint(provider.Endpoint)
		provider.IntranetEndpoint = util.GetEndPoint(provider.IntranetEndpoint)
	}

	if provider.EmailRegex != "" {
		_, err := regexp.Compile(provider.EmailRegex)
		if err != nil {
			return false, err
		}
	}

	if provider.Type == "AzureAD" {
		provider.Domain = strings.TrimSpace(provider.Domain)
		if err := idp.CheckAzureAdTenant(provider.Domain); err != nil {
			return false, err
		}
	}

	if provider.Type == ProviderTypeLocalFileSystem {
		for _, component := range strings.Split(provider.PathPrefix, "/") {
			if component == ".." {
				return false, fmt.Errorf("the pathPrefix: %s is not allowed", provider.PathPrefix)
			}
		}
	}

	affected, err := ormer.Engine.Insert(provider)
	if err != nil {
		return false, err
	}

	return affected != 0, nil
}

func DeleteProvider(provider *Provider) (bool, error) {
	affected, err := ormer.Engine.ID(core.PK{provider.Owner, provider.Name}).Delete(&Provider{})
	if err != nil {
		return false, err
	}

	return affected != 0, nil
}

func (p *Provider) GetId() string {
	return fmt.Sprintf("%s/%s", p.Owner, p.Name)
}

func GetCaptchaProviderByOwnerName(applicationId, lang string) (*Provider, error) {
	owner, name, err := util.GetOwnerAndNameFromIdWithError(applicationId)
	if err != nil {
		return nil, err
	}
	provider := Provider{Owner: owner, Name: name, Category: "Captcha"}
	existed, err := ormer.Engine.Get(&provider)
	if err != nil {
		return nil, err
	}

	if !existed {
		return nil, fmt.Errorf(i18n.Translate(lang, "provider:the provider: %s does not exist"), applicationId)
	}

	return &provider, nil
}

func GetCaptchaProviderByApplication(applicationId, isCurrentProvider, lang string) (*Provider, error) {
	if isCurrentProvider == "true" {
		return GetCaptchaProviderByOwnerName(applicationId, lang)
	}
	application, err := GetApplication(applicationId)
	if err != nil {
		return nil, err
	}

	if application == nil || len(application.Providers) == 0 {
		return nil, errors.New(i18n.Translate(lang, "provider:Invalid application id"))
	}

	providerItem := GetCaptchaProviderItem(application)
	if providerItem == nil {
		return nil, nil
	}
	return GetCaptchaProviderByOwnerName(util.GetId(providerItem.Provider.Owner, providerItem.Provider.Name), lang)
}

func providerChangeTrigger(owner string, oldName string, newName string) error {
	session := ormer.Engine.NewSession()
	defer session.Close()

	err := session.Begin()
	if err != nil {
		return err
	}

	// global ("admin") providers are visible to every organization, others only to their own
	var applications []*Application
	if owner == "admin" {
		err = session.Find(&applications)
	} else {
		err = session.Where("organization=?", owner).Find(&applications)
	}
	if err != nil {
		return err
	}
	for i := 0; i < len(applications); i++ {
		changed := false
		providers := applications[i].Providers
		for j := 0; j < len(providers); j++ {
			if providers[j].Name == oldName {
				providers[j].Name = newName
				changed = true
			}
		}
		if !changed {
			continue
		}
		applications[i].Providers = providers
		_, err = session.Where("owner=?", applications[i].Owner).And("name=?", applications[i].Name).Cols("providers").Update(applications[i])
		if err != nil {
			return err
		}
	}

	resourceSession := session.Where("provider=?", oldName)
	if owner != "admin" {
		resourceSession = resourceSession.And("owner=?", owner)
	}
	_, err = resourceSession.Cols("provider").Update(&Resource{Provider: newName})
	if err != nil {
		return err
	}

	// the owner of a link is the organization of its user
	linkSession := session.Where("provider_name = ?", oldName)
	if owner != "admin" {
		linkSession = linkSession.And("owner = ?", owner)
	}
	_, err = linkSession.Cols("provider_name").Update(&ThirdPartyLink{ProviderName: newName})
	if err != nil {
		return err
	}

	// the provider row moves in the same transaction, so a taken name rolls everything back
	_, err = session.Where("name=?", oldName).Cols("name").Update(&Provider{Name: newName})
	if err != nil {
		return err
	}

	return session.Commit()
}

func FromProviderToIdpInfo(ctx *context.Context, provider *Provider) (*idp.ProviderInfo, error) {
	providerInfo := &idp.ProviderInfo{
		Type:          provider.Type,
		SubType:       provider.SubType,
		ClientId:      provider.ClientId,
		ClientSecret:  provider.ClientSecret,
		ClientId2:     provider.ClientId2,
		ClientSecret2: provider.ClientSecret2,
		AppId:         provider.AppId,
		HostUrl:       provider.Host,
		TokenURL:      provider.CustomTokenUrl,
		AuthURL:       provider.CustomAuthUrl,
		UserInfoURL:   provider.CustomUserInfoUrl,
		UserMapping:   provider.UserMapping,
		DisableSsl:    provider.DisableSsl,
	}

	if provider.Type == "OIDC" || provider.Type == "AzureAD" {
		providerInfo.HostUrl = provider.Domain
	}

	return providerInfo, nil
}

// InvokeCustomProviderLogout iterates through the application's Custom OAuth2 providers
// and calls their logout endpoint (if configured) to terminate the upstream session.
func InvokeCustomProviderLogout(application *Application, accessToken string) {
	if application == nil {
		return
	}

	for _, providerItem := range application.Providers {
		provider := providerItem.Provider
		if provider == nil || provider.Category != "OAuth" || !IsCustomOAuthProvider(provider.Type) {
			continue
		}
		if provider.CustomLogoutUrl == "" {
			continue
		}

		go callProviderLogoutUrl(provider, accessToken)
	}
}

// callProviderLogoutUrl sends a logout/token-revocation request to the provider's logout URL.
// Supports RFC 7009 token revocation and Keycloak-style end_session endpoints.
func callProviderLogoutUrl(provider *Provider, accessToken string) {
	params := url.Values{}
	params.Set("token", accessToken)
	params.Set("client_id", provider.ClientId)
	params.Set("client_secret", provider.ClientSecret)

	resp, err := GetProviderHttpClient(provider).PostForm(provider.CustomLogoutUrl, params)
	if err != nil {
		util.LogWarning(nil, "InvokeCustomProviderLogout: failed to call logout URL %s for provider %s: %v", provider.CustomLogoutUrl, provider.Name, err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		util.LogWarning(nil, "InvokeCustomProviderLogout: logout URL %s returned status %d for provider %s", provider.CustomLogoutUrl, resp.StatusCode, provider.Name)
	}
}
