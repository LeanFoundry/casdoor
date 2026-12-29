// Copyright 2026 The Casdoor Authors. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package object

import (
	"strings"
	"testing"

	"github.com/beego/beego/v2/core/logs"
)

type captureLogger struct{ messages *[]string }

func (l captureLogger) Init(string) error                { return nil }
func (l captureLogger) Destroy()                         {}
func (l captureLogger) Flush()                           {}
func (l captureLogger) SetFormatter(f logs.LogFormatter) {}
func (l captureLogger) WriteMsg(m *logs.LogMsg) error {
	*l.messages = append(*l.messages, m.OldStyleFormat())
	return nil
}

func TestLostMfaUsersAreLogged(t *testing.T) {
	initTestDb(t)
	if _, err := AddOrganization(&Organization{Owner: "admin", Name: "lab-a"}); err != nil {
		t.Fatal(err)
	}
	if _, err := AddApplication(&Application{Owner: "admin", Name: "app-lab-a", Organization: "lab-a"}, "en"); err != nil {
		t.Fatal(err)
	}
	for name, codes := range map[string][]string{"with-codes": {"code-1"}, "without-codes": nil} {
		ok, err := AddUser(&User{Owner: "lab-a", Name: name, Type: "normal-user", PreferredMfaType: "sms"}, "en")
		if !ok || err != nil {
			t.Fatal(ok, err)
		}
		ok, err = UpdateUser("lab-a/"+name, &User{Owner: "lab-a", Name: name, PreferredMfaType: "sms", RecoveryCodes: codes}, []string{"preferred_mfa_type", "recovery_codes"}, true)
		if !ok || err != nil {
			t.Fatal(ok, err)
		}
	}

	messages := []string{}
	logs.Register("capture", func() logs.Logger { return captureLogger{&messages} })
	if err := logs.SetLogger("capture"); err != nil {
		t.Fatal(err)
	}
	defer logs.GetBeeLogger().DelLogger("capture")
	LogLostMfaUsers()

	for name, refused := range map[string]bool{"lab-a/with-codes": false, "lab-a/without-codes": true} {
		found := ""
		for _, message := range messages {
			if strings.Contains(message, name) {
				found = message
			}
		}
		if found == "" || strings.Contains(found, "refused") != refused {
			t.Errorf("%s: %q", name, found)
		}
	}
}
