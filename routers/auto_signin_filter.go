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

package routers

import (
	"fmt"
	"strings"

	"github.com/LeanFoundry/door/object"
	"github.com/LeanFoundry/door/util"
	"github.com/beego/beego/v2/server/web/context"
)

func AutoSigninFilter(ctx *context.Context) {
	urlPath := ctx.Request.URL.Path
	if strings.HasPrefix(urlPath, "/api/login/oauth/access_token") {
		return
	}
	//if getSessionUser(ctx) != "" {
	//	return
	//}

	// GET parameter like "/api/userinfo?access_token=123" or HTTP Bearer token like "Authorization: Bearer 123".
	// Both count for this request only: a link with a token must not sign the browser in
	accessToken := ctx.Input.Query("accessToken")
	if accessToken == "" {
		accessToken = ctx.Input.Query("access_token")
	}
	if accessToken == "" {
		accessToken = parseBearerToken(ctx)
	}

	if accessToken != "" {
		skipSessionPersistence(ctx)
		token, err := object.GetTokenByAccessToken(accessToken)
		if err != nil {
			responseError(ctx, err.Error())
			return
		}

		if token == nil {
			responseInvalidToken(ctx, nil, "invalid_token", "Access token doesn't exist in database")
			return
		}

		isExpired, expireTime := util.IsTokenExpired(token.CreatedTime, token.ExpiresIn)
		if isExpired {
			responseInvalidToken(ctx, token, "invalid_token", fmt.Sprintf("Access token has expired, expireTime = %s", expireTime))
			return
		}

		// The token's user may have been forbidden or deleted after the token was issued
		isUserActive, err := token.IsUserActive()
		if err != nil {
			responseError(ctx, err.Error())
			return
		}
		if !isUserActive {
			responseInvalidToken(ctx, token, "invalid_token", "The user is forbidden to sign in, please contact the administrator")
			return
		}

		// a token bound to a DPoP key before DPoP was removed can't prove possession any more
		if token.TokenType == "DPoP" {
			responseInvalidToken(ctx, token, "invalid_token", "DPoP-bound access tokens are not supported")
			return
		}

		application, err := object.GetApplicationByUserId(fmt.Sprintf("app/%s", token.Application))
		if err != nil {
			responseError(ctx, err.Error())
			return
		}
		if application == nil {
			responseError(ctx, fmt.Sprintf("No application is found for userId: app/%s", token.Application))
			return
		}

		var userId string
		if token.GrantType == "client_credentials" {
			userId = object.GetAppUserId(application)
		} else {
			userId = util.GetId(token.Organization, token.User)
		}
		setSessionSigninToken(ctx, userId, token)
		setSessionUser(ctx, userId)
		setSessionOidc(ctx, token.Scope, application.ClientId)
		return
	}

	err := clearSessionOfRevokedToken(ctx)
	if err != nil {
		responseError(ctx, err.Error())
		return
	}

	// "/page?clientId=123&clientSecret=456"
	userId, err := getUsernameByClientIdSecret(ctx)
	if err != nil {
		responseError(ctx, err.Error())
		return
	}
	if userId != "" {
		skipSessionPersistence(ctx)
		setSessionUser(ctx, userId)
		return
	}

	// "/page?accessKey=123&accessSecret=456"
	userId, err = getUsernameByAccessKey(ctx)
	if err != nil {
		responseError(ctx, err.Error())
		return
	}
	if userId != "" {
		skipSessionPersistence(ctx)
		setSessionUser(ctx, userId)
		return
	}
}
