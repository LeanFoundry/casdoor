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
	"net/url"
	"strconv"
	"strings"

	"github.com/pquerna/otp"
)

func parseTotpSecret(value string) (string, uint, otp.Digits) {
	secret, query, found := strings.Cut(value, "?")
	period, digits := uint(MfaTotpPeriodInSeconds), otp.DigitsSix
	if !found {
		return secret, period, digits
	}
	values, err := url.ParseQuery(query)
	if err != nil {
		return secret, period, digits
	}
	if p, err := strconv.Atoi(values.Get("period")); err == nil && p > 0 {
		period = uint(p)
	}
	if values.Get("digits") == "8" {
		digits = otp.DigitsEight
	}
	return secret, period, digits
}
