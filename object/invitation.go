// Copyright 2023 The Casdoor Authors. All Rights Reserved.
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
	"strings"
	"time"

	"github.com/LeanFoundry/door/i18n"
	"github.com/LeanFoundry/door/util"
	"github.com/xorm-io/core"
)

type Invitation struct {
	Owner       string `xorm:"varchar(100) notnull pk" json:"owner"`
	Name        string `xorm:"varchar(100) notnull pk" json:"name"`
	CreatedTime string `xorm:"varchar(100)" json:"createdTime"`
	UpdatedTime string `xorm:"varchar(100)" json:"updatedTime"`
	DisplayName string `xorm:"varchar(100)" json:"displayName"`

	Code      string `xorm:"varchar(100) index" json:"code"`
	IsRegexp  bool   `json:"isRegexp"`
	Quota     int    `json:"quota"`
	UsedCount int    `json:"usedCount"`

	Application string `xorm:"varchar(100)" json:"application"`
	Username    string `xorm:"varchar(100)" json:"username"`
	Email       string `xorm:"varchar(100)" json:"email"`

	SignupGroup string `xorm:"varchar(100)" json:"signupGroup"`
	DefaultCode string `xorm:"varchar(100)" json:"defaultCode"`

	ExpireTime string `xorm:"varchar(100)" json:"expireTime"`
	State      string `xorm:"varchar(100)" json:"state"`
}

func GetInvitationCount(owner, field, value string) (int64, error) {
	session := GetSession(owner, -1, -1, field, value, "", "")
	return session.Count(&Invitation{})
}

func GetInvitations(owner string) ([]*Invitation, error) {
	invitations := []*Invitation{}
	err := ormer.Engine.Desc("created_time").Find(&invitations, &Invitation{Owner: owner})
	if err != nil {
		return invitations, err
	}

	return invitations, nil
}

func GetPaginationInvitations(owner string, offset, limit int, field, value, sortField, sortOrder string) ([]*Invitation, error) {
	invitations := []*Invitation{}
	session := GetSession(owner, offset, limit, field, value, sortField, sortOrder)
	err := session.Find(&invitations)
	if err != nil {
		return invitations, err
	}

	return invitations, nil
}

func getInvitation(owner string, name string) (*Invitation, error) {
	if owner == "" || name == "" {
		return nil, nil
	}

	invitation := Invitation{Owner: owner, Name: name}
	existed, err := ormer.Engine.Get(&invitation)
	if err != nil {
		return nil, err
	}

	if existed {
		return &invitation, nil
	} else {
		return nil, nil
	}
}

func GetInvitation(id string) (*Invitation, error) {
	owner, name, err := util.GetOwnerAndNameFromIdWithError(id)
	if err != nil {
		return nil, err
	}
	return getInvitation(owner, name)
}

func GetInvitationByCode(code string, organizationName string, lang string) (*Invitation, string) {
	invitations, err := GetInvitations(organizationName)
	if err != nil {
		return nil, err.Error()
	}
	errMsg := ""
	for _, invitation := range invitations {
		if isValid, msg := invitation.SimpleCheckInvitationCode(code, lang); isValid {
			return invitation, msg
		} else if msg != "" && errMsg == "" {
			errMsg = msg
		}
	}

	if errMsg != "" {
		return nil, errMsg
	} else {
		return nil, i18n.Translate(lang, "check:Invitation code is invalid")
	}
}

func GetMaskedInvitation(invitation *Invitation) *Invitation {
	if invitation == nil {
		return nil
	}

	invitation.CreatedTime = ""
	invitation.UpdatedTime = ""
	invitation.Code = "***"
	invitation.DefaultCode = "***"
	invitation.IsRegexp = false
	invitation.Quota = -1
	invitation.UsedCount = -1
	invitation.SignupGroup = ""

	return invitation
}

func UpdateInvitation(id string, invitation *Invitation, lang string) (bool, error) {
	owner, name, err := util.GetOwnerAndNameFromIdWithError(id)
	if err != nil {
		return false, err
	}
	if p, err := getInvitation(owner, name); err != nil {
		return false, err
	} else if p == nil {
		return false, nil
	}

	if isRegexp, err := util.IsRegexp(invitation.Code); err != nil {
		return false, err
	} else {
		invitation.IsRegexp = isRegexp
	}

	err = CheckInvitationDefaultCode(invitation.Code, invitation.DefaultCode, lang)
	if err != nil {
		return false, err
	}

	err = invitation.checkExpireTime()
	if err != nil {
		return false, err
	}

	// used_count is only counted up by sign-ups, the edit page holds the number it loaded
	affected, err := ormer.Engine.ID(core.PK{owner, name}).AllCols().Omit("used_count").Update(invitation)
	if err != nil {
		return false, err
	}

	return affected != 0, nil
}

func AddInvitation(invitation *Invitation, lang string) (bool, error) {
	if isRegexp, err := util.IsRegexp(invitation.Code); err != nil {
		return false, err
	} else {
		invitation.IsRegexp = isRegexp
	}

	err := CheckInvitationDefaultCode(invitation.Code, invitation.DefaultCode, lang)
	if err != nil {
		return false, err
	}

	err = invitation.checkExpireTime()
	if err != nil {
		return false, err
	}

	affected, err := ormer.Engine.Insert(invitation)
	if err != nil {
		return false, err
	}

	return affected != 0, nil
}

// AddUserWithInvitation adds a signed-up user and counts the use of the invitation, if there is one
func AddUserWithInvitation(user *User, invitation *Invitation, lang string) (bool, error) {
	if invitation == nil {
		return AddUser(user, lang)
	}

	// the use is taken first and in one statement, so that parallel sign-ups can't exceed the quota
	pk := core.PK{invitation.Owner, invitation.Name}
	taken, err := ormer.Engine.ID(pk).Where("used_count < quota").Incr("used_count").Update(&Invitation{})
	if err != nil {
		return false, err
	}
	if taken == 0 {
		return false, errors.New(i18n.Translate(lang, "check:Invitation code exhausted"))
	}

	affected, err := AddUser(user, lang)
	if err != nil || !affected {
		if _, releaseErr := ormer.Engine.ID(pk).Decr("used_count").Update(&Invitation{}); releaseErr != nil && err == nil {
			err = releaseErr
		}
	}
	return affected, err
}

func DeleteInvitation(invitation *Invitation) (bool, error) {
	affected, err := ormer.Engine.ID(core.PK{invitation.Owner, invitation.Name}).Delete(&Invitation{})
	if err != nil {
		return false, err
	}

	return affected != 0, nil
}

func (invitation *Invitation) GetId() string {
	return fmt.Sprintf("%s/%s", invitation.Owner, invitation.Name)
}

func (invitation *Invitation) checkExpireTime() error {
	if invitation.ExpireTime == "" {
		return nil
	}

	_, err := time.Parse(time.RFC3339, invitation.ExpireTime)
	if err != nil {
		return fmt.Errorf("invalid expireTime: %s, it should be in RFC 3339 format like 2026-01-02T15:04:05+08:00", invitation.ExpireTime)
	}
	return nil
}

func (invitation *Invitation) isExpired() bool {
	if invitation.ExpireTime == "" {
		return false
	}

	expireTime, err := time.Parse(time.RFC3339, invitation.ExpireTime)
	if err != nil {
		return false
	}
	return time.Now().After(expireTime)
}

func (invitation *Invitation) SimpleCheckInvitationCode(invitationCode string, lang string) (bool, string) {
	if matched, err := util.IsInvitationCodeMatch(invitation.Code, invitationCode); err != nil {
		return false, err.Error()
	} else if !matched {
		return false, ""
	}

	if invitation.State != "Active" {
		return false, i18n.Translate(lang, "check:Invitation code suspended")
	}
	if invitation.isExpired() {
		return false, i18n.Translate(lang, "check:Invitation code expired")
	}
	if invitation.UsedCount >= invitation.Quota {
		return false, i18n.Translate(lang, "check:Invitation code exhausted")
	}

	// Determine whether the invitation code is in the form of a regular expression other than pure numbers and letters
	if invitation.IsRegexp {
		user, _ := GetUserByInvitationCode(invitation.Owner, invitationCode)
		if user != nil {
			return false, i18n.Translate(lang, "check:The invitation code has already been used")
		}
	}
	return true, ""
}

func (invitation *Invitation) IsInvitationCodeValid(application *Application, invitationCode string, username string, email string, lang string) (bool, string) {
	if isValid, msg := invitation.SimpleCheckInvitationCode(invitationCode, lang); !isValid {
		return false, msg
	}
	if application.IsSignupItemVisible("Username") && invitation.Username != "" && invitation.Username != username {
		return false, i18n.Translate(lang, "check:Please register using the username corresponding to the invitation code")
	}
	if invitation.Email != "" && !strings.EqualFold(invitation.Email, email) {
		return false, i18n.Translate(lang, "check:Please register using the email corresponding to the invitation code")
	}
	return true, ""
}

func (invitation *Invitation) GetInvitationLink(host string, application string) string {
	frontEnd, _ := getOriginFromHost(host)
	return fmt.Sprintf("%s/signup/%s?invitationCode=%s", frontEnd, application, invitation.Code)
}
