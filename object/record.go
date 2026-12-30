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
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"regexp"
	"strings"

	"github.com/LeanFoundry/door/conf"
	"github.com/LeanFoundry/door/util"
	"github.com/beego/beego/v2/server/web/context"
)

var (
	logPostOnly          bool
	secretJsonRegex      *regexp.Regexp
	secretFormRegex      *regexp.Regexp
	secretMultipartRegex *regexp.Regexp
)

var secretRecordKeys = []string{
	"password", "oldPassword", "newPassword", "masterPassword", "defaultPassword", "passwordSalt", "passwordObfuscatorKey",
	"clientSecret", "client_secret", "clientSecret2", "accessSecret", "secret", "secretKey", "privateKey", "sslKey", "kerberosKeytab",
	"token", "accessToken", "access_token", "refreshToken", "refresh_token", "idToken", "id_token", "registrationAccessToken",
	"originalToken", "originalRefreshToken", "totpSecret", "masterVerificationCode",
	"code_verifier", "passcode", "recoveryCode", "recoveryCodes",
	"id_token_hint", "subject_token", "actor_token", "client_assertion", "assertion", "code", "emailCode",
}

// secretRecordKeyPatterns match the per-provider OAuth tokens kept in a user's properties
var secretRecordKeyPatterns = []string{`oauth_[^"&=]*_(?:accessToken|refreshToken)`}

// alwaysLoggedActions lists the actions that are always recorded, even for GET
// requests when "logPostOnly" is enabled. These endpoints accept GET by design
// (OIDC RP-Initiated Logout navigates the browser to them), so filtering them
// out would silently drop security-relevant audit rows and their webhooks.
// Add an action here when losing its audit trail matters more than the noise.
var alwaysLoggedActions = map[string]bool{
	"logout":     true,
	"sso-logout": true,
}

func init() {
	logPostOnly = conf.GetConfigBool("logPostOnly")
	keys := strings.Join(append(append([]string{}, secretRecordKeys...), secretRecordKeyPatterns...), "|")
	jsonString := `"(?:[^"\\]|\\.)*"`
	secretJsonRegex = regexp.MustCompile(`(?i)"(` + keys + `)"\s*:\s*(?:` + jsonString + `|\[(?:` + jsonString + `|[^\]"])*\])`)
	secretFormRegex = regexp.MustCompile(`(?i)(^|&)(` + keys + `)=[^&]*`)
	secretMultipartRegex = regexp.MustCompile(`(?i)(name="(?:` + keys + `)"\r?\n\r?\n)[^\r\n]*`)
}

type Record struct {
	Id int `xorm:"int notnull pk autoincr" json:"id"`

	Owner       string `xorm:"varchar(100) index" json:"owner"`
	Name        string `xorm:"varchar(100) index" json:"name"`
	CreatedTime string `xorm:"varchar(100)" json:"createdTime"`

	Organization string `xorm:"varchar(100)" json:"organization"`
	ClientIp     string `xorm:"varchar(100)" json:"clientIp"`
	User         string `xorm:"varchar(100)" json:"user"`
	Method       string `xorm:"varchar(100)" json:"method"`
	RequestUri   string `xorm:"varchar(1000)" json:"requestUri"`
	Action       string `xorm:"varchar(1000)" json:"action"`
	Language     string `xorm:"varchar(100)" json:"language"`

	Object     string `xorm:"mediumtext" json:"object"`
	Response   string `xorm:"mediumtext" json:"response"`
	StatusCode int    `json:"statusCode"`

	Detail string `xorm:"varchar(100)" json:"detail"`

	IsTriggered bool `json:"isTriggered"`

	// the hash chain of an organization with tamper-proof records, see record_chain.go
	PrevHash string `xorm:"varchar(100)" json:"prevHash"`
	Hash     string `xorm:"varchar(100)" json:"hash"`
}

type Response struct {
	Status string `json:"status"`
	Msg    string `json:"msg"`

	Data interface{} `json:"data"`
}

func maskSecrets(recordString string) string {
	recordString = secretJsonRegex.ReplaceAllString(recordString, `"$1":"***"`)
	recordString = secretFormRegex.ReplaceAllString(recordString, "${1}${2}=***")
	return secretMultipartRegex.ReplaceAllString(recordString, "${1}***")
}

// summarizeMultipartBody keeps the form fields of a multipart request and replaces the content
// of each uploaded file with its size, so that uploads do not store whole files in "record".
func summarizeMultipartBody(contentType string, body []byte) (string, bool) {
	mediaType, params, err := mime.ParseMediaType(contentType)
	if err != nil || !strings.HasPrefix(mediaType, "multipart/") || params["boundary"] == "" {
		return "", false
	}

	var sb strings.Builder
	reader := multipart.NewReader(bytes.NewReader(body), params["boundary"])
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", false
		}

		content, err := io.ReadAll(part)
		if err != nil {
			return "", false
		}

		sb.WriteString("--" + params["boundary"] + "\r\n")
		if part.FileName() != "" {
			sb.WriteString(fmt.Sprintf("Content-Disposition: form-data; name=\"%s\"; filename=\"%s\"\r\n\r\n[%d bytes]\r\n", part.FormName(), part.FileName(), len(content)))
		} else {
			sb.WriteString(fmt.Sprintf("Content-Disposition: form-data; name=\"%s\"\r\n\r\n%s\r\n", part.FormName(), content))
		}
	}
	sb.WriteString("--" + params["boundary"] + "--\r\n")
	return sb.String(), true
}

func NewRecord(ctx *context.Context) (*Record, error) {
	clientIp := strings.Replace(util.GetClientIpFromRequest(ctx.Request), ": ", "", -1)
	action := strings.Replace(ctx.Request.URL.Path, "/api/", "", -1)

	requestUri := util.FilterQuery(ctx.Request.RequestURI, secretRecordKeys)
	if len(requestUri) > 1000 {
		requestUri = requestUri[0:1000]
	}

	object := ""
	if ctx.Input.RequestBody != nil && len(ctx.Input.RequestBody) != 0 {
		object = string(ctx.Input.RequestBody)
		if summary, ok := summarizeMultipartBody(ctx.Request.Header.Get("Content-Type"), ctx.Input.RequestBody); ok {
			object = summary
		}
		object = maskSecrets(object)
	}

	// the data of the answer is left out, and nothing is converted for a record that AddRecord drops
	var resp struct {
		Status string `json:"status"`
		Msg    string `json:"msg"`
	}
	if !isRecordDropped(ctx.Request.Method, action) {
		respBytes, err := json.Marshal(ctx.Input.Data()["json"])
		if err != nil {
			return nil, err
		}

		err = json.Unmarshal(respBytes, &resp)
		if err != nil {
			return nil, err
		}
	}

	languageCode := conf.GetAcceptLanguage(ctx.Request.Header.Get("Accept-Language"))

	record := Record{
		Name:        util.GenerateId(),
		CreatedTime: util.GetCurrentTime(),
		ClientIp:    clientIp,
		User:        "",
		Method:      ctx.Request.Method,
		RequestUri:  requestUri,
		Action:      action,
		Language:    languageCode,
		Object:      object,
		StatusCode:  200,
		Response:    fmt.Sprintf("{status:\"%s\", msg:\"%s\"}", resp.Status, resp.Msg),
		IsTriggered: false,
	}
	return &record, nil
}

// SetUser sets the record's organization and user from the subject's user ID. An M2M
// credential ("app/<name>" or "app-dcr/<name>") is recorded in the application's organization,
// because the pseudo organizations "app" and "app-dcr" are shown by no organization's audit log.
func (record *Record) SetUser(userId string) error {
	if IsAppUser(userId) {
		_, name := util.GetOwnerAndNameFromIdNoCheck(userId)
		application, err := getAppUserApplication(name)
		if err != nil {
			return err
		}

		if application != nil {
			record.Organization, record.User = application.Organization, userId
			return nil
		}
	}

	owner, name, err := util.GetOwnerAndNameFromIdWithError(userId)
	if err != nil {
		return err
	}

	record.Organization, record.User = owner, name
	return nil
}

func isRecordDropped(method string, action string) bool {
	return logPostOnly && method == "GET" && !alwaysLoggedActions[action]
}

func addRecord(record *Record) (int64, error) {
	affected, err := ormer.Engine.Insert(record)
	return affected, err
}

// cleanRecordText removes what Postgres refuses to store, the text comes from the request and a failed insert would
// keep the request out of the audit log. It also drops the half character left by cutting the request URI
func cleanRecordText(record *Record) {
	for _, field := range []*string{
		&record.Owner, &record.Organization, &record.ClientIp, &record.User, &record.Method, &record.RequestUri,
		&record.Action, &record.Language, &record.Object, &record.Response, &record.Detail,
	} {
		*field = strings.ReplaceAll(strings.ToValidUTF8(*field, ""), "\x00", "")
	}
}

func AddRecord(record *Record) bool {
	if isRecordDropped(record.Method, record.Action) {
		return false
	}

	// an empty owner matches no audit log query and no retention policy
	if record.Organization == "" {
		record.Organization = "built-in"
	}
	record.Owner = record.Organization
	record.Object = maskSecrets(record.Object)
	cleanRecordText(record)

	affected, err := addRecord(record)
	if err != nil {
		panic(err)
	}

	return affected != 0
}

func GetRecordCount(field, value string, filterRecord *Record) (int64, error) {
	session := GetSession("", -1, -1, field, value, "", "")
	return session.Count(filterRecord)
}

func GetRecords(organization string) ([]*Record, error) {
	records := []*Record{}
	err := ormer.Engine.Desc("id").Find(&records, &Record{Organization: organization})
	if err != nil {
		return records, err
	}

	return records, nil
}

func GetPaginationRecords(offset, limit int, field, value, sortField, sortOrder string, filterRecord *Record) ([]*Record, error) {
	records := []*Record{}

	if sortField == "" || sortOrder == "" {
		sortField = "id"
		sortOrder = "descend"
	}

	session := GetSession("", offset, limit, field, value, sortField, sortOrder)
	err := session.Find(&records, filterRecord)
	if err != nil {
		return records, err
	}

	return records, nil
}

// GetRecordsByField returns the newest limit records that match the fields set in record
func GetRecordsByField(record *Record, limit int) ([]*Record, error) {
	records := []*Record{}
	err := ormer.Engine.Desc("id").Limit(limit).Find(&records, record)
	if err != nil {
		return records, err
	}

	return records, nil
}

func CopyRecord(record *Record) *Record {
	res := &Record{
		Owner:        record.Owner,
		Name:         record.Name,
		CreatedTime:  record.CreatedTime,
		Organization: record.Organization,
		ClientIp:     record.ClientIp,
		User:         record.User,
		Method:       record.Method,
		RequestUri:   record.RequestUri,
		Action:       record.Action,
		Language:     record.Language,
		Object:       record.Object,
		Response:     record.Response,
		Detail:       record.Detail,
		IsTriggered:  record.IsTriggered,
	}
	return res
}
