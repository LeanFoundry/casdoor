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
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/LeanFoundry/door/object"
	"github.com/LeanFoundry/door/util"
	"github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/context"
)

// the body is held in memory before the request is authorized, and the pod has little of it
const (
	maxBodySize        = 2 << 20
	maxLargeUploadSize = 32 << 20
)

// SetRequestBodyLimits replaces Beego's limits of 64 MB and 1 GB. MaxUploadSize is the largest one, because Beego
// applies it to every upload after RequestBodyFilter has checked the limit of the request
func SetRequestBodyLimits() {
	web.BConfig.MaxMemory = maxBodySize
	web.BConfig.MaxUploadSize = maxLargeUploadSize
}

// RequestBodyFilter reads the raw request body early (before Beego's CopyBody
// and ParseForm) and caches it in Input.RequestBody. This prevents silent data
// corruption when clients send requests without a Content-Type: application/json
// header: without this filter, Beego's ParseForm may consume the body before
// controllers can read it, causing json.Unmarshal to receive empty bytes and
// produce zero-value structs that overwrite real data on AllCols().Update().
func RequestBodyFilter(ctx *context.Context) {
	if ctx.Request.Method == http.MethodGet || ctx.Request.Method == http.MethodHead {
		return
	}
	if ctx.Request.Body == nil || ctx.Request.Body == http.NoBody {
		return
	}

	limit := getRequestBodyLimit(ctx)
	if ctx.Request.ContentLength > limit {
		responseRequestBodyTooLarge(ctx, limit)
		return
	}

	body, err := io.ReadAll(http.MaxBytesReader(ctx.ResponseWriter, ctx.Request.Body, limit))
	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) {
		responseRequestBodyTooLarge(ctx, limit)
		return
	}
	if err != nil || len(body) == 0 {
		return
	}

	// Beego would decompress the body later without a limit
	if !ctx.Input.IsUpload() && ctx.Request.Header.Get("Content-Encoding") == "gzip" {
		body, err = decompressBody(body, limit)
		if err != nil {
			responseError(ctx, err.Error())
			return
		}
		if int64(len(body)) > limit {
			responseRequestBodyTooLarge(ctx, limit)
			return
		}
		ctx.Request.Header.Del("Content-Encoding")
		ctx.Request.ContentLength = int64(len(body))
	}

	// Restore Request.Body so Beego's subsequent CopyBody and ParseForm can read it.
	ctx.Request.Body = io.NopCloser(bytes.NewBuffer(body))
	// Cache the raw bytes directly so controllers always have access to them.
	ctx.Input.RequestBody = body
}

// decompressBody returns at most limit+1 bytes, enough to tell that the body is over the limit
func decompressBody(body []byte, limit int64) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	return io.ReadAll(io.LimitReader(reader, limit+1))
}

func getRequestBodyLimit(ctx *context.Context) int64 {
	// only a signed-in request may send a large file
	length := ctx.Request.ContentLength
	if ctx.Input.IsUpload() && getRequestPath(ctx) == "/api/upload-resource" && (length < 0 || length > web.BConfig.MaxMemory) && isSignedInRequest(ctx) {
		return web.BConfig.MaxUploadSize
	}
	return web.BConfig.MaxMemory
}

// isSignedInRequest reports whether the request carries a session or a credential of someone. It runs before Beego
// starts the session, and it only chooses the size limit: the request is still authenticated and authorized later
func isSignedInRequest(ctx *context.Context) bool {
	cookie, err := ctx.Request.Cookie(web.BConfig.WebConfig.Session.SessionName)
	if err == nil && web.GlobalSessions != nil {
		sessionId, err := url.QueryUnescape(cookie.Value)
		if err == nil && object.IsSessionId(sessionId) {
			provider := web.GlobalSessions.GetProvider()
			if exists, err := provider.SessionExist(stdcontext.Background(), sessionId); err == nil && exists {
				store, err := provider.SessionRead(stdcontext.Background(), sessionId)
				if err == nil {
					if username, ok := store.Get(stdcontext.Background(), "username").(string); ok && username != "" {
						return true
					}
				}
			}
		}
	}

	if userId, err := getUsernameByClientIdSecret(ctx); err == nil && userId != "" {
		return true
	}
	if userId, err := getUsernameByAccessKey(ctx); err == nil && userId != "" {
		return true
	}

	accessToken := parseBearerToken(ctx)
	if accessToken == "" {
		accessToken = ctx.Input.Query("access_token")
	}
	if accessToken == "" {
		return false
	}
	token, err := object.GetTokenByAccessToken(accessToken)
	if err != nil || token == nil {
		return false
	}
	isExpired, _ := util.IsTokenExpired(token.CreatedTime, token.ExpiresIn)
	return !isExpired
}

func responseRequestBodyTooLarge(ctx *context.Context, limit int64) {
	ctx.Output.SetStatus(http.StatusRequestEntityTooLarge)
	responseError(ctx, fmt.Sprintf("the request body is larger than the limit: %d bytes", limit))
}
