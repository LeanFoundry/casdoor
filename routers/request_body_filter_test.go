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

package routers

import (
	"bytes"
	"compress/gzip"
	stdcontext "context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/context"
	"github.com/beego/beego/v2/server/web/session"
)

func initTestSessions(t *testing.T) {
	t.Helper()

	name := web.BConfig.WebConfig.Session.SessionName
	manager, err := session.NewManager("memory", session.NewManagerConfig(session.CfgCookieName(name), session.CfgSetCookie(true), session.CfgGcLifeTime(3600), session.CfgMaxLifeTime(3600)))
	if err != nil {
		t.Fatal(err)
	}
	web.GlobalSessions = manager
}

func newUploadRequest(t *testing.T, url string, size int) *http.Request {
	t.Helper()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", "a.bin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = part.Write(make([]byte, size)); err != nil {
		t.Fatal(err)
	}
	if err = writer.Close(); err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, url, body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	return request
}

func TestRequestBodyLimits(t *testing.T) {
	initTestSessions(t)
	previousMemory, previousUpload, previousCopy := web.BConfig.MaxMemory, web.BConfig.MaxUploadSize, web.BConfig.CopyRequestBody
	t.Cleanup(func() {
		web.BConfig.MaxMemory, web.BConfig.MaxUploadSize, web.BConfig.CopyRequestBody = previousMemory, previousUpload, previousCopy
	})
	web.BConfig.CopyRequestBody = true
	SetRequestBodyLimits()

	handler := web.NewControllerRegister()
	if err := handler.InsertFilter("*", web.BeforeStatic, RequestBodyFilter); err != nil {
		t.Fatal(err)
	}
	// answers with the number of body or file bytes that reached the handler
	handler.Post("/*", func(ctx *context.Context) {
		size := int64(len(ctx.Input.RequestBody))
		if ctx.Input.IsUpload() {
			_, header, err := ctx.Request.FormFile("file")
			if err != nil {
				ctx.Output.SetStatus(http.StatusBadRequest)
				return
			}
			size = header.Size
		}
		_ = ctx.Output.Body([]byte(strconv.FormatInt(size, 10)))
	})

	sid := "0123456789abcdef0123456789abcdef"
	store, err := web.GlobalSessions.GetProvider().SessionRead(stdcontext.Background(), sid)
	if err != nil {
		t.Fatal(err)
	}
	if err = store.Set(stdcontext.Background(), "username", "built-in/admin"); err != nil {
		t.Fatal(err)
	}

	const mb = 1 << 20
	serve := func(request *http.Request, signedIn bool) *httptest.ResponseRecorder {
		if signedIn {
			request.AddCookie(&http.Cookie{Name: web.BConfig.WebConfig.Session.SessionName, Value: sid})
		}
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		return recorder
	}

	for _, test := range []struct {
		name     string
		url      string
		size     int
		signedIn bool
		accepted bool
	}{
		{"anonymous upload within the limit", "/api/upload-resource", mb, false, true},
		{"anonymous upload over the limit", "/api/upload-resource", 3 * mb, false, false},
		{"anonymous multipart to another API", "/api/login", 3 * mb, false, false},
		{"signed-in upload of a large file", "/api/upload-resource", 20 * mb, true, true},
		{"signed-in upload over the limit", "/api/upload-resource", 33 * mb, true, false},
		{"signed-in multipart to another API", "/api/upload-users", 3 * mb, true, false},
	} {
		response := serve(newUploadRequest(t, test.url, test.size), test.signedIn)
		if test.accepted && response.Body.String() != strconv.Itoa(test.size) {
			t.Errorf("%s: status %d, body %.100s", test.name, response.Code, response.Body.String())
		}
		if !test.accepted && response.Code != http.StatusRequestEntityTooLarge {
			t.Errorf("%s: status %d, want 413", test.name, response.Code)
		}
	}

	response := serve(httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewReader(make([]byte, 3*mb))), false)
	if response.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("3 MB plain body: status %d, want 413", response.Code)
	}

	for size, accepted := range map[int]bool{mb: true, 3 * mb: false} {
		compressed := &bytes.Buffer{}
		writer := gzip.NewWriter(compressed)
		_, _ = io.Copy(writer, bytes.NewReader(make([]byte, size)))
		_ = writer.Close()
		request := httptest.NewRequest(http.MethodPost, "/api/login", compressed)
		request.Header.Set("Content-Encoding", "gzip")
		response = serve(request, false)
		if accepted && response.Body.String() != strconv.Itoa(size) {
			t.Errorf("gzip body of %d bytes: status %d, body %.100s", size, response.Code, response.Body.String())
		}
		if !accepted && response.Code != http.StatusRequestEntityTooLarge {
			t.Errorf("gzip body that expands to %d bytes: status %d, want 413", size, response.Code)
		}
	}
}
