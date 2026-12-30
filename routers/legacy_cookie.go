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

import "net/http"

// legacyCookies are the names of before Casdoor was renamed to Door, the browsers of an existing install still send them
var legacyCookies = map[string]string{
	"casdoor_session_id":   "door_session_id",
	"casdoor_mfa_remember": "door_mfa_remember",
}

func useLegacyCookies(r *http.Request) {
	for legacyName, name := range legacyCookies {
		if _, err := r.Cookie(name); err == nil {
			continue
		}
		if cookie, err := r.Cookie(legacyName); err == nil {
			r.AddCookie(&http.Cookie{Name: name, Value: cookie.Value})
		}
	}
}
