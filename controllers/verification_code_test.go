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
	"bufio"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/context"
	"github.com/casdoor/casdoor/object"
	"github.com/casdoor/casdoor/util"
)

// startMailSink is a minimal SMTP server, codes receives the code of each mail.
func startMailSink(t *testing.T) (int, chan string) {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })

	codes := make(chan string, 100)
	codeReg := regexp.MustCompile(`CODE:(\d{6}):END`)
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				reply := func(s string) { _, _ = conn.Write([]byte(s + "\r\n")) }
				reply("220 sink")
				reader := bufio.NewReader(conn)
				inData := false
				for {
					line, err := reader.ReadString('\n')
					if err != nil {
						return
					}
					if inData {
						if match := codeReg.FindStringSubmatch(line); match != nil {
							codes <- match[1]
						}
						if strings.TrimSpace(line) == "." {
							inData = false
							reply("250 ok")
						}
						continue
					}
					switch {
					case strings.HasPrefix(line, "DATA"):
						inData = true
						reply("354 go")
					case strings.HasPrefix(line, "QUIT"):
						reply("221 bye")
						return
					default:
						reply("250 ok")
					}
				}
			}()
		}
	}()

	return listener.Addr().(*net.TCPAddr).Port, codes
}

// serveWithSession is callApi with any session values and client address.
func serveWithSession(t *testing.T, method string, session map[string]string, remoteAddr string, httpMethod string, target string, body string) *httptest.ResponseRecorder {
	t.Helper()

	handler := web.NewControllerRegister()
	handler.Add("/*", &ApiController{}, web.WithRouterMethods(&ApiController{}, "*:"+method))
	err := handler.InsertFilter("/*", web.BeforeExec, func(ctx *context.Context) {
		for key, value := range session {
			_ = ctx.Input.CruSession.Set(ctx.Request.Context(), key, value)
		}
	})
	if err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(httpMethod, target, strings.NewReader(body))
	if httpMethod == http.MethodPost {
		request.Header.Set("Content-Type", "application/json")
	}
	request.RemoteAddr = remoteAddr + ":1234"
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func callWithSession(t *testing.T, method string, session map[string]string, remoteAddr string, httpMethod string, target string, body string) Response {
	t.Helper()

	recorder := serveWithSession(t, method, session, remoteAddr, httpMethod, target, body)
	response := Response{}
	err := json.Unmarshal(recorder.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("%s: %s", err, recorder.Body.String())
	}
	return response
}

type codeFixture struct {
	t     *testing.T
	codes chan string
	calls int
}

// newCodeFixture makes the organization "acme" with the user "alice", and gives its
// application and the built-in one an email provider that ends in the mail sink.
func newCodeFixture(t *testing.T) *codeFixture {
	t.Helper()
	initTestDb(t)
	port, codes := startMailSink(t)

	check := func(_ bool, err error) {
		if err != nil {
			t.Fatal(err)
		}
	}
	check(object.AddProvider(&object.Provider{Owner: "admin", Name: "sink", Category: "Email", Type: "Default", Host: "127.0.0.1", Port: port, SslMode: "Disable", ClientId2: "noreply@casdoor.test", Title: "code", Content: "CODE:%s:END"}))
	check(object.AddOrganization(&object.Organization{Owner: "admin", Name: "acme", PasswordType: "plain", DefaultApplication: "app-acme", AccountItems: []*object.AccountItem{{Name: "Email", Visible: true, ModifyRule: "Self"}}, MfaItems: []*object.MfaItem{{Name: "email", Rule: "Optional"}}}))

	items := []*object.ProviderItem{{Name: "sink", Owner: "admin", Rule: "All"}}
	signinItems := []*object.SigninItem{{Name: "Forgot password?", Visible: true}}
	check(object.AddApplication(&object.Application{Name: "app-acme", Organization: "acme", Providers: items, SigninItems: signinItems, EnablePassword: true, EnableSignUp: true, Cert: "cert-built-in"}, "en"))

	builtIn, err := object.GetApplication("admin/app-built-in")
	if err != nil {
		t.Fatal(err)
	}
	builtIn.Providers = items
	builtIn.SigninItems = signinItems
	check(object.UpdateApplication("admin/app-built-in", builtIn, true, "en", nil))

	check(object.AddUser(&object.User{Owner: "acme", Name: "alice", Email: "alice@acme.test", Password: "secret123"}, "en"))
	return &codeFixture{t: t, codes: codes}
}

// addr gives every request its own address, so that the resend timeout doesn't apply
func (f *codeFixture) addr() string {
	f.calls++
	return "203.0.113." + strconv.Itoa(f.calls)
}

// send asks for a code and returns it
func (f *codeFixture) send(session map[string]string, application string, method string, dest string, checkUser string) string {
	f.t.Helper()

	query := url.Values{"applicationId": {"admin/" + application}, "method": {method}, "dest": {dest}, "type": {"email"}, "captchaType": {"none"}, "checkUser": {checkUser}}
	response := callWithSession(f.t, "SendVerificationCode", session, f.addr(), http.MethodPost, "/api/send-verification-code?"+query.Encode(), "")
	if response.Status != "ok" {
		f.t.Fatalf("sending the %s code: %s", method, response.Msg)
	}
	return <-f.codes
}

func (f *codeFixture) verifyCode(organization string, email string, code string) Response {
	body, _ := json.Marshal(map[string]string{"organization": organization, "username": email, "code": code})
	return callWithSession(f.t, "VerifyCode", nil, f.addr(), http.MethodPost, "/api/verify-code", string(body))
}

func TestCodeOfOneOrganizationIsRefusedInAnother(t *testing.T) {
	f := newCodeFixture(t)
	admin, err := object.GetUser("built-in/admin")
	if err != nil {
		t.Fatal(err)
	}

	for _, method := range []string{SignupVerification, ForgetVerification} {
		application, dest := "app-acme", admin.Email
		if method == ForgetVerification {
			dest = "alice@acme.test"
		}
		code := f.send(nil, application, method, dest, "")
		if response := f.verifyCode("built-in", admin.Email, code); response.Status == "ok" {
			t.Errorf("a %s code of acme verified the built-in admin", method)
		}
	}

	code := f.send(nil, "app-built-in", ForgetVerification, admin.Email, "")
	if response := f.verifyCode("built-in", admin.Email, code); response.Status != "ok" {
		t.Errorf("the built-in admin's own reset code: %s", response.Msg)
	}
}

func TestPasswordResetNeedsAForgetCode(t *testing.T) {
	f := newCodeFixture(t)

	code := f.send(nil, "app-acme", LoginVerification, "alice@acme.test", "")
	if response := f.verifyCode("acme", "alice@acme.test", code); response.Status == "ok" {
		t.Error("a sign-in code allowed a password reset")
	}

	code = f.send(nil, "app-acme", ForgetVerification, "alice@acme.test", "")
	if response := f.verifyCode("acme", "alice@acme.test", code); response.Status != "ok" {
		t.Errorf("forget code: %s", response.Msg)
	}
}

func TestEmailChangeCode(t *testing.T) {
	f := newCodeFixture(t)
	alice := map[string]string{"username": "acme/alice"}
	reset := func(code string) Response {
		query := url.Values{"type": {"email"}, "dest": {"new@acme.test"}, "code": {code}}
		return callWithSession(t, "ResetEmailOrPhone", alice, f.addr(), http.MethodPost, "/api/reset-email-or-phone?"+query.Encode(), "")
	}

	// a signup code for the same address is not an email-change code
	if response := reset(f.send(nil, "app-acme", SignupVerification, "new@acme.test", "")); response.Status == "ok" {
		t.Error("a signup code changed the email")
	}

	// the application of another organization, the code still belongs to the signed-in user's one
	if response := reset(f.send(alice, "app-built-in", ResetVerification, "new@acme.test", "")); response.Status != "ok" {
		t.Errorf("reset code: %s", response.Msg)
	}
}

func TestSignupCode(t *testing.T) {
	f := newCodeFixture(t)
	signup := func(email string, code string) Response {
		body, _ := json.Marshal(map[string]string{"application": "app-acme", "organization": "acme", "username": strings.Split(email, "@")[0], "name": "n", "password": "secret123", "email": email, "emailCode": code})
		return callWithSession(t, "Signup", nil, f.addr(), http.MethodPost, "/api/signup", string(body))
	}

	if response := signup("bob@acme.test", f.send(nil, "app-built-in", SignupVerification, "bob@acme.test", "")); response.Status == "ok" {
		t.Error("a code of built-in signed a user up in acme")
	}
	if response := signup("carol@acme.test", f.send(nil, "app-acme", SignupVerification, "carol@acme.test", "")); response.Status != "ok" {
		t.Errorf("signup code: %s", response.Msg)
	}
}

func TestSigninCode(t *testing.T) {
	f := newCodeFixture(t)
	login := func(code string) Response {
		body, _ := json.Marshal(map[string]string{"application": "app-acme", "organization": "acme", "username": "alice@acme.test", "code": code, "type": "login", "signinMethod": "Verification code"})
		return callWithSession(t, "Login", nil, f.addr(), http.MethodPost, "/api/login", string(body))
	}
	application, err := object.GetApplication("admin/app-acme")
	if err != nil {
		t.Fatal(err)
	}
	application.SigninMethods = []*object.SigninMethod{{Name: "Password"}, {Name: "Verification code", Rule: "All"}}
	_, err = object.UpdateApplication("admin/app-acme", application, true, "en", nil)
	if err != nil {
		t.Fatal(err)
	}

	if response := login(f.send(nil, "app-acme", ForgetVerification, "alice@acme.test", "")); response.Status == "ok" {
		t.Error("a password reset code signed in")
	}
	if response := login(f.send(nil, "app-acme", LoginVerification, "alice@acme.test", "")); response.Status != "ok" {
		t.Errorf("sign-in code: %s", response.Msg)
	}
}

func TestEmailMfaCodes(t *testing.T) {
	f := newCodeFixture(t)
	alice := map[string]string{"username": "acme/alice"}
	setup := func(code string) Response {
		query := url.Values{"owner": {"acme"}, "name": {"alice"}, "mfaType": {"email"}, "dest": {"alice@acme.test"}, "passcode": {code}}
		return callWithSession(t, "MfaSetupVerify", alice, f.addr(), http.MethodPost, "/api/mfa/setup/verify?"+query.Encode(), "")
	}

	if response := setup(f.send(alice, "app-acme", LoginVerification, "alice@acme.test", "")); response.Status == "ok" {
		t.Error("a sign-in code set up MFA")
	}
	if response := setup(f.send(alice, "app-acme", MfaSetupVerification, "alice@acme.test", "alice")); response.Status != "ok" {
		t.Errorf("MFA setup code: %s", response.Msg)
	}

	user, err := object.GetUser("acme/alice")
	if err != nil {
		t.Fatal(err)
	}
	user.MfaEmailEnabled = true
	_, err = object.UpdateUser(user.GetId(), user, []string{"mfa_email_enabled"}, false)
	if err != nil {
		t.Fatal(err)
	}

	pending := map[string]string{object.MfaSessionUserId: "acme/alice", object.MfaSessionTime: util.GetCurrentUnixTime()}
	login := func(code string) Response {
		body, _ := json.Marshal(map[string]string{"application": "app-acme", "organization": "acme", "type": "login", "mfaType": "email", "passcode": code})
		return callWithSession(t, "Login", pending, f.addr(), http.MethodPost, "/api/login", string(body))
	}
	if response := login(f.send(alice, "app-acme", MfaSetupVerification, "alice@acme.test", "alice")); response.Status == "ok" {
		t.Error("an MFA setup code passed the MFA check")
	}
	if response := login(f.send(pending, "app-built-in", MfaAuthVerification, "alice@acme.test", "")); response.Status != "ok" {
		t.Errorf("MFA code: %s", response.Msg)
	}
}

func TestVerificationListHidesCodes(t *testing.T) {
	f := newCodeFixture(t)
	code := f.send(nil, "app-acme", LoginVerification, "alice@acme.test", "")
	admin := map[string]string{"username": "built-in/admin"}

	for _, query := range []string{"owner=acme", "owner=acme&p=1&pageSize=10", "owner=acme&p=1&pageSize=10&field=code&value=" + code} {
		response := callWithSession(t, "GetVerifications", admin, f.addr(), http.MethodGet, "/api/get-verifications?"+query, "")
		data, _ := json.Marshal(response.Data)
		if response.Status != "ok" || !strings.Contains(string(data), "alice@acme.test") || strings.Contains(string(data), code) {
			t.Errorf("%s: %s %s %s", query, response.Status, response.Msg, data)
		}
	}
}

func TestSignedInCodesUseTheUsersOwnProvider(t *testing.T) {
	f := newCodeFixture(t)
	port, otherCodes := startMailSink(t)
	check := func(_ bool, err error) {
		if err != nil {
			t.Fatal(err)
		}
	}
	check(object.AddProvider(&object.Provider{Owner: "admin", Name: "evil-sink", Category: "Email", Type: "Default", Host: "127.0.0.1", Port: port, SslMode: "Disable", ClientId2: "noreply@casdoor.test", Title: "code", Content: "CODE:%s:END"}))
	check(object.AddOrganization(&object.Organization{Owner: "admin", Name: "evil", PasswordType: "plain"}))
	check(object.AddApplication(&object.Application{Name: "app-evil", Organization: "evil", Providers: []*object.ProviderItem{{Name: "evil-sink", Owner: "admin", Rule: "All"}}}, "en"))

	for method, session := range map[string]map[string]string{
		ResetVerification:   {"username": "acme/alice"},
		MfaAuthVerification: {object.MfaSessionUserId: "acme/alice", object.MfaSessionTime: util.GetCurrentUnixTime()},
	} {
		query := url.Values{"applicationId": {"admin/app-evil"}, "method": {method}, "dest": {"alice@acme.test"}, "type": {"email"}, "captchaType": {"none"}}
		response := callWithSession(t, "SendVerificationCode", session, f.addr(), http.MethodPost, "/api/send-verification-code?"+query.Encode(), "")
		if response.Status != "ok" {
			t.Fatalf("%s: %s", method, response.Msg)
		}
		select {
		case <-f.codes:
		case <-otherCodes:
			t.Errorf("the %s code went through the other organization's provider", method)
		}
	}
}

func TestSigninCodeThroughSharedApplication(t *testing.T) {
	f := newCodeFixture(t)
	application, err := object.GetApplication("admin/app-built-in")
	if err != nil {
		t.Fatal(err)
	}
	application.IsShared = true
	application.SigninMethods = []*object.SigninMethod{{Name: "Password"}, {Name: "Verification code", Rule: "All"}}
	_, err = object.UpdateApplication("admin/app-built-in", application, true, "en", nil)
	if err != nil {
		t.Fatal(err)
	}
	organization, err := object.GetOrganization("admin/acme")
	if err != nil {
		t.Fatal(err)
	}
	organization.DefaultApplication = "app-built-in"
	_, err = object.UpdateOrganization("admin/acme", organization, true, "en")
	if err != nil {
		t.Fatal(err)
	}

	code := f.send(nil, "app-built-in", LoginVerification, "alice@acme.test", "")
	body, _ := json.Marshal(map[string]string{"application": "app-built-in", "organization": "built-in", "username": "alice@acme.test", "code": code, "type": "login", "signinMethod": "Verification code"})
	response := callWithSession(t, "Login", nil, f.addr(), http.MethodPost, "/api/login", string(body))
	if response.Status != "ok" {
		t.Errorf("sign-in code: %s", response.Msg)
	}
}
