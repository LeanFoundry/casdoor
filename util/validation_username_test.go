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

package util

import "testing"

func TestUsernameWithEmailPattern(t *testing.T) {
	for name, want := range map[string]bool{"alice": true, "a.b-c_d": true, "a+b@example.com": true, "o'brien@example.com": true, "a/b@example.com": false, "a/b": false, "alice/": false} {
		if got := ReUserNameWithEmail.MatchString(name); got != want {
			t.Errorf("%s: %v", name, got)
		}
	}
}
