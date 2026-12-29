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

import (
	"net/http"
	"testing"
)

func TestForwardedValueMustBeIp(t *testing.T) {
	for header, want := range map[string]string{
		"not-an-ip, 192.168.1.5": "192.168.1.5",
		"not-an-ip":              "10.0.0.1",
		"203.0.113.7, unknown":   "203.0.113.7",
		"[2001:db8::1]:443":      "2001:db8::1",
	} {
		request := &http.Request{RemoteAddr: "10.0.0.1:1234", Header: http.Header{"X-Forwarded-For": {header}}}
		if got := GetClientIpFromRequest(request); got != want {
			t.Errorf("X-Forwarded-For %q: got %q, want %q", header, got, want)
		}
	}
}

func TestGetClientNetwork(t *testing.T) {
	for remoteAddr, want := range map[string]string{
		"203.0.113.9:1234":           "203.0.113.9",
		"[2001:db8:1:2:3:4:5:6]:123": "2001:db8:1:2::",
	} {
		if got := GetClientNetwork(&http.Request{RemoteAddr: remoteAddr}); got != want {
			t.Errorf("%s: got %s, want %s", remoteAddr, got, want)
		}
	}
}
