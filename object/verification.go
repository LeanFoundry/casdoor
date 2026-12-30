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
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/LeanFoundry/door/conf"
	"github.com/LeanFoundry/door/i18n"
	"github.com/LeanFoundry/door/util"
	"github.com/xorm-io/core"
)

type VerifyResult struct {
	Code int
	Msg  string
}

type verifyCodeErrorInfo struct {
	wrongTimes    int
	lastWrongTime time.Time
}

var (
	ResetLinkReg           *regexp.Regexp
	verifyCodeErrorMap     = map[string]*verifyCodeErrorInfo{}
	verifyCodeErrorMapLock sync.Mutex
)

const (
	VerificationSuccess = iota
	wrongCodeError
	noRecordError
	timeoutError
)

const (
	VerifyTypeEmail = "email"
)

// the purpose of a code, a code is only accepted for the one it was sent for
const (
	SignupPurpose    = "signup"
	ResetPurpose     = "reset"
	LoginPurpose     = "login"
	ForgetPurpose    = "forget"
	MfaSetupPurpose  = "mfaSetup"
	MfaAuthPurpose   = "mfaAuth"
	MagicLinkPurpose = "magicLink"
)

func init() {
	ResetLinkReg = regexp.MustCompile("(?s)<reset-link>(.*?)</reset-link>")
}

type VerificationRecord struct {
	Owner       string `xorm:"varchar(100) notnull pk" json:"owner"`
	Name        string `xorm:"varchar(100) notnull pk" json:"name"`
	CreatedTime string `xorm:"varchar(100)" json:"createdTime"`

	RemoteAddr string `xorm:"varchar(100)" json:"remoteAddr"`
	Type       string `xorm:"varchar(10)" json:"type"`
	User       string `xorm:"varchar(100) notnull" json:"user"`
	Provider   string `xorm:"varchar(100) notnull" json:"provider"`
	Receiver   string `xorm:"varchar(100) index notnull" json:"receiver"`
	Code       string `xorm:"varchar(10) notnull" json:"code"`
	Purpose    string `xorm:"varchar(20)" json:"purpose"`
	Time       int64  `xorm:"notnull" json:"time"`
	IsUsed     bool   `xorm:"notnull" json:"isUsed"`
}

func IsAllowSend(user *User, remoteAddr, recordType string, application *Application, lang string) error {
	userId := ""
	if user != nil {
		userId = user.GetId()
	}

	// the "user" condition has to be spelled out: as a struct field an empty user is
	// dropped from the WHERE, and an anonymous send is then throttled by every other
	// user's record coming from the same address
	record := VerificationRecord{}
	has, err := ormer.Engine.Where("remote_addr = ? and type = ?", remoteAddr, recordType).
		And(fmt.Sprintf("%s = ?", quoteColumn("user")), userId).
		Desc("created_time").Get(&record)
	if err != nil {
		return err
	}

	// Get timeout from application, or use default
	resendTimeoutInSeconds := int64(60)
	if application != nil && application.CodeResendTimeout > 0 {
		resendTimeoutInSeconds = int64(application.CodeResendTimeout)
	}

	now := time.Now().Unix()
	if has && now-record.Time < resendTimeoutInSeconds {
		return fmt.Errorf(i18n.Translate(lang, "verification:you can only send one code in %ds"), resendTimeoutInSeconds)
	}

	return nil
}

func SendVerificationCodeToEmail(organization *Organization, user *User, provider *Provider, remoteAddr string, dest string, method string, host string, applicationName string, application *Application, lang string) error {
	sender := organization.DisplayName
	title := provider.Title

	code := getRandomCode(6)
	// if organization.MasterVerificationCode != "" {
	//	code = organization.MasterVerificationCode
	// }

	// "You have requested a verification code at Door. Here is your code: %s, please enter in 10 minutes."
	content := strings.Replace(provider.Content, "%s", code, 1)

	originFrontend, isOriginTrusted := getTrustedOriginFrontend(host)
	if method == ForgetPurpose && isOriginTrusted {
		query := url.Values{}
		query.Add("code", code)
		query.Add("username", user.Name)
		query.Add("dest", util.GetMaskedEmail(dest))
		forgetURL := originFrontend + "/forget/" + applicationName + "?" + query.Encode()

		content = strings.Replace(content, "%link", forgetURL, -1)
		content = strings.Replace(content, "<reset-link>", "", -1)
		content = strings.Replace(content, "</reset-link>", "", -1)
	} else {
		matchContent := ResetLinkReg.Find([]byte(content))
		content = strings.Replace(content, string(matchContent), "", -1)
	}

	userString := "Hi"
	if user != nil {
		userString = user.GetFriendlyName()
	}
	content = strings.Replace(content, "%{user.friendlyName}", userString, 1)

	err := IsAllowSend(user, remoteAddr, provider.Category, application, lang)
	if err != nil {
		return err
	}

	err = SendEmail(provider, title, content, []string{dest}, sender)
	if err != nil {
		return err
	}

	// the code belongs to the organization of the account it is about, which may differ from the
	// application's: the signed-in one, or one that signs in through a shared application
	owner := organization.Name
	isSharedSignin := method == LoginPurpose && application != nil && application.IsShared && organization.Name == "built-in"
	if user != nil && (method == ResetPurpose || method == MfaAuthPurpose || isSharedSignin) {
		owner = user.Owner
	}

	err = AddToVerificationRecord(user, provider, owner, remoteAddr, provider.Category, method, dest, code)
	if err != nil {
		return err
	}

	return nil
}

func AddToVerificationRecord(user *User, provider *Provider, owner, remoteAddr, recordType, purpose, dest, code string) error {
	var record VerificationRecord
	record.RemoteAddr = remoteAddr
	record.Type = recordType
	if user != nil {
		record.User = user.GetId()
	}
	record.Owner = owner
	record.Name = util.GenerateId()
	record.CreatedTime = util.GetCurrentTime()

	record.Provider = provider.Name
	record.Receiver = dest
	record.Code = code
	record.Purpose = purpose
	record.Time = time.Now().Unix()
	record.IsUsed = false

	_, err := ormer.Engine.Insert(record)
	if err != nil {
		return err
	}

	return nil
}

func filterRecordIn24Hours(record *VerificationRecord) *VerificationRecord {
	if record == nil {
		return nil
	}

	now := time.Now().Unix()
	if now-record.Time > 60*60*24 {
		return nil
	}

	return record
}

func findVerificationRecord(organization, dest string, purposes []string, unusedOnly bool) (*VerificationRecord, error) {
	session := ormer.Engine.Desc("time").Where("owner = ? and receiver = ?", organization, dest).In("purpose", purposes)
	if unusedOnly {
		session = session.And("is_used = ?", false)
	}

	record := &VerificationRecord{}
	has, err := session.Get(record)
	if err != nil || !has {
		return nil, err
	}

	return filterRecordIn24Hours(record), nil
}

func getVerificationRecord(organization, dest string, purposes []string) (*VerificationRecord, error) {
	if dest == "" {
		return nil, nil
	}

	record, err := findVerificationRecord(organization, dest, purposes, true)
	if err != nil || record != nil {
		return record, err
	}

	return findVerificationRecord(organization, dest, purposes, false)
}

func getUnusedVerificationRecord(organization, dest string, purposes []string) (*VerificationRecord, error) {
	if dest == "" {
		return nil, nil
	}

	return findVerificationRecord(organization, dest, purposes, true)
}

// CheckVerificationCode checks the code that organization sent to dest for one of the purposes
func CheckVerificationCode(organization, dest, code, lang string, purposes ...string) (*VerifyResult, error) {
	record, err := getVerificationRecord(organization, dest, purposes)
	if err != nil {
		return nil, err
	}
	if record == nil {
		return &VerifyResult{noRecordError, i18n.Translate(lang, "verification:The verification code has not been sent yet!")}, nil
	} else if record.IsUsed {
		return &VerifyResult{noRecordError, i18n.Translate(lang, "verification:The verification code has already been used!")}, nil
	}

	timeoutInMinutes := conf.GetVerificationCodeTimeout()

	now := time.Now().Unix()
	if now-record.Time > timeoutInMinutes*60 {
		return &VerifyResult{timeoutError, fmt.Sprintf(i18n.Translate(lang, "verification:You should verify your code in %d min!"), timeoutInMinutes)}, nil
	}

	if record.Code == "" {
		return &VerifyResult{wrongCodeError, i18n.Translate(lang, "verification:Wrong verification code!")}, nil
	}

	if record.Code != code {
		return &VerifyResult{wrongCodeError, i18n.Translate(lang, "verification:Wrong verification code!")}, nil
	}

	return &VerifyResult{VerificationSuccess, ""}, nil
}

func DisableVerificationCode(organization, dest string, purposes ...string) error {
	record, err := getUnusedVerificationRecord(organization, dest, purposes)
	if err != nil {
		return err
	}
	if record == nil {
		return nil
	}

	record.IsUsed = true
	_, err = ormer.Engine.ID(core.PK{record.Owner, record.Name}).AllCols().Update(record)
	return err
}

func CheckSigninCode(user *User, dest, code, lang string) error {
	defer lockTries("signin:" + user.GetId())()
	if err := reloadSigninErrorInfo(user); err != nil {
		return err
	}

	// check the login error times
	err := checkSigninErrorTimes(user, lang)
	if err != nil {
		return err
	}

	result, err := CheckVerificationCode(user.Owner, dest, code, lang, LoginPurpose)
	if err != nil {
		return err
	}

	switch result.Code {
	case VerificationSuccess:
		return resetUserSigninErrorTimes(user)
	case wrongCodeError:
		return recordSigninErrorInfo(user, lang)
	default:
		return errors.New(result.Msg)
	}
}

// getVerifyCodeErrorKey builds the in-memory key for verify-code failed attempt tracking
func getVerifyCodeErrorKey(user *User, dest string) string {
	if user == nil {
		return dest
	}

	return fmt.Sprintf("%s:%s", user.GetId(), dest)
}

func checkVerifyCodeErrorTimes(user *User, dest, lang string) error {
	failedSigninLimit, failedSigninFrozenTime, err := GetFailedSigninConfigByUser(user)
	if err != nil {
		return err
	}

	key := getVerifyCodeErrorKey(user, dest)

	verifyCodeErrorMapLock.Lock()
	defer verifyCodeErrorMapLock.Unlock()

	errorInfo, ok := verifyCodeErrorMap[key]
	if !ok || errorInfo == nil {
		return nil
	}

	if errorInfo.wrongTimes < failedSigninLimit {
		return nil
	}

	minutes := failedSigninFrozenTime - int(time.Now().UTC().Sub(errorInfo.lastWrongTime).Minutes())
	if minutes > 0 {
		return fmt.Errorf(i18n.Translate(lang, "check:You have entered the wrong password or code too many times, please wait for %d minutes and try again"), minutes)
	}

	delete(verifyCodeErrorMap, key)
	return nil
}

func recordVerifyCodeErrorInfo(user *User, dest, lang string) error {
	failedSigninLimit, failedSigninFrozenTime, err := GetFailedSigninConfigByUser(user)
	if err != nil {
		return err
	}

	key := getVerifyCodeErrorKey(user, dest)

	verifyCodeErrorMapLock.Lock()
	defer verifyCodeErrorMapLock.Unlock()

	errorInfo, ok := verifyCodeErrorMap[key]
	if !ok || errorInfo == nil {
		errorInfo = &verifyCodeErrorInfo{}
		verifyCodeErrorMap[key] = errorInfo
	}

	if errorInfo.wrongTimes < failedSigninLimit {
		errorInfo.wrongTimes++
	}

	if errorInfo.wrongTimes >= failedSigninLimit {
		errorInfo.lastWrongTime = time.Now().UTC()
	}

	leftChances := failedSigninLimit - errorInfo.wrongTimes
	if leftChances >= 0 {
		return fmt.Errorf(i18n.Translate(lang, "check:password or code is incorrect, you have %s remaining chances"), strconv.Itoa(leftChances))
	}

	return fmt.Errorf(i18n.Translate(lang, "check:You have entered the wrong password or code too many times, please wait for %d minutes and try again"), failedSigninFrozenTime)
}

func resetVerifyCodeErrorTimes(user *User, dest string) {
	key := getVerifyCodeErrorKey(user, dest)

	verifyCodeErrorMapLock.Lock()
	defer verifyCodeErrorMapLock.Unlock()

	delete(verifyCodeErrorMap, key)
}

func CheckVerifyCodeWithLimit(user *User, dest, code, lang string, purposes ...string) error {
	defer lockTries("code:" + dest)()

	if err := checkVerifyCodeErrorTimes(user, dest, lang); err != nil {
		return err
	}

	result, err := CheckVerificationCode(user.Owner, dest, code, lang, purposes...)
	if err != nil {
		return err
	}

	switch result.Code {
	case VerificationSuccess:
		resetVerifyCodeErrorTimes(user, dest)
		return nil
	case wrongCodeError:
		return recordVerifyCodeErrorInfo(user, dest, lang)
	default:
		return errors.New(result.Msg)
	}
}

// IsUserVerifyDest checks that dest, the email a code is checked against, is the user's own:
// the user is looked up by name first, so it may not be the owner of the typed address
func IsUserVerifyDest(user *User, dest string) bool {
	return user.Email != "" && strings.EqualFold(user.Email, dest)
}

// From Casnode/object/validateCode.go line 116
var stdNums = []byte("0123456789")

func getRandomCode(length int) string {
	result := make([]byte, length)
	for i := 0; i < length; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(stdNums))))
		if err != nil {
			panic(err)
		}
		result[i] = stdNums[n.Int64()]
	}
	return string(result)
}

// the codes never leave the server: whoever reads one can use it as the owner of the address
func hideVerificationCodes(records []*VerificationRecord) []*VerificationRecord {
	for _, record := range records {
		record.Code = ""
	}
	return records
}

// filtering or sorting by the code would tell it just as well
func dropCodeField(field string) string {
	if strings.EqualFold(field, "code") {
		return ""
	}
	return field
}

func GetVerificationCount(owner, field, value string) (int64, error) {
	field = dropCodeField(field)
	session := GetSession(owner, -1, -1, field, value, "", "")
	return session.Count(&VerificationRecord{Owner: owner})
}

func GetVerifications(owner string) ([]*VerificationRecord, error) {
	verifications := []*VerificationRecord{}
	err := ormer.Engine.Desc("created_time").Find(&verifications, &VerificationRecord{Owner: owner})
	if err != nil {
		return nil, err
	}

	return hideVerificationCodes(verifications), nil
}

func GetUserVerifications(owner, user string) ([]*VerificationRecord, error) {
	verifications := []*VerificationRecord{}
	err := ormer.Engine.Desc("created_time").Find(&verifications, &VerificationRecord{Owner: owner, User: user})
	if err != nil {
		return nil, err
	}

	return hideVerificationCodes(verifications), nil
}

func GetPaginationVerifications(owner string, offset, limit int, field, value, sortField, sortOrder string) ([]*VerificationRecord, error) {
	verifications := []*VerificationRecord{}
	session := GetSession(owner, offset, limit, dropCodeField(field), value, dropCodeField(sortField), sortOrder)
	err := session.Find(&verifications, &VerificationRecord{Owner: owner})
	if err != nil {
		return nil, err
	}

	return hideVerificationCodes(verifications), nil
}

func getVerification(owner string, name string) (*VerificationRecord, error) {
	if owner == "" || name == "" {
		return nil, nil
	}

	verification := VerificationRecord{Owner: owner, Name: name}
	existed, err := ormer.Engine.Get(&verification)
	if err != nil {
		return nil, err
	}

	if existed {
		verification.Code = ""
		return &verification, nil
	} else {
		return nil, nil
	}
}

func GetVerification(id string) (*VerificationRecord, error) {
	owner, name, err := util.GetOwnerAndNameFromIdWithError(id)
	if err != nil {
		return nil, err
	}
	return getVerification(owner, name)
}
