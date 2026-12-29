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

package object

import (
	"strings"
	"testing"
)

func TestMaskSecretsOfTokenRequests(t *testing.T) {
	for _, key := range []string{"id_token_hint", "subject_token", "actor_token", "client_assertion", "assertion", "code", "emailCode"} {
		for _, body := range []string{"grant_type=x&" + key + "=leaked", `{"` + key + `": "leaked"}`, "--b\r\nContent-Disposition: form-data; name=\"" + key + "\"\r\n\r\nleaked\r\n--b--\r\n"} {
			if masked := maskSecrets(body); strings.Contains(masked, "leaked") {
				t.Errorf("%s is stored in clear text: %q", key, masked)
			}
		}
	}
}
