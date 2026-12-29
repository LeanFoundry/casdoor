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
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/beego/beego/v2/server/web/context"
)

func TestFieldValidationReadsFormBody(t *testing.T) {
	ctx := context.NewContext()
	request := httptest.NewRequest(http.MethodPost, "/api/add-role", strings.NewReader(""))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	ctx.Reset(httptest.NewRecorder(), request)
	// the authorization filter has read the stream already, the body is the saved copy
	ctx.Input.RequestBody = []byte(`{"owner":"org","name":"a/b"}`)

	FieldValidationFilter(ctx)
	if !ctx.ResponseWriter.Started {
		t.Error("a name with a forbidden character was accepted")
	}
}
