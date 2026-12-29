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
	"fmt"
	"net"
	"strconv"
	"strings"
)

const dataSourceFieldChars = "?#/()'\"\\=;& \t\r\n"

func checkDataSourceFields(fields map[string]string) error {
	for name, value := range fields {
		if strings.ContainsAny(value, dataSourceFieldChars) {
			return fmt.Errorf("the %s: %s of the database connection contains characters that are not allowed", name, value)
		}
	}
	return nil
}

// isTrustedDbHost reports whether the host is listed in the trusted database hosts of the
// organization, as "host" (any port) or "host:port". Only a global admin can change the list.
func isTrustedDbHost(organizationName string, host string, port int) bool {
	host = strings.Trim(host, "[]")
	if host == "" || organizationName == "" {
		return false
	}

	organization, err := getOrganization("admin", organizationName)
	if err != nil || organization == nil {
		return false
	}

	for _, entry := range strings.Split(organization.TrustedDbHosts, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}

		entryHost, entryPort := entry, port
		if h, p, err := net.SplitHostPort(entry); err == nil {
			entryPort, err = strconv.Atoi(p)
			if err != nil {
				continue
			}
			entryHost = h
		}

		if entryPort == port && strings.EqualFold(strings.Trim(entryHost, "[]"), host) {
			return true
		}
	}
	return false
}

func quotePostgresDataSourceValue(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `'`, `\'`)
	return fmt.Sprintf("'%s'", value)
}
