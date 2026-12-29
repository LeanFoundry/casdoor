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
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDownloadImageLimitsSize(t *testing.T) {
	size := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(make([]byte, size))
	}))
	defer server.Close()

	for _, size = range []int{1 << 20, 20 << 20} {
		buffer, _, err := downloadImage(server.Client(), server.URL)
		if err != nil {
			t.Fatal(err)
		}
		if size == 1<<20 && (buffer == nil || buffer.Len() != size) {
			t.Errorf("a small image was not downloaded")
		}
		if size > 1<<20 && buffer != nil {
			t.Errorf("downloaded %d bytes", buffer.Len())
		}
	}
}
