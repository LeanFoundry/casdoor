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
	"bytes"
	"testing"
)

// every retry needs the whole content, so an upload must not consume the caller's buffer
func TestUploadFileSafeDoesNotDrainBuffer(t *testing.T) {
	t.Chdir(t.TempDir())

	provider := &Provider{Owner: "admin", Name: "local", Type: ProviderTypeLocalFileSystem, Domain: "http://localhost:8000"}
	buffer := bytes.NewBufferString("content")
	if _, _, err := UploadFileSafe(provider, "/a.txt", buffer, "en"); err != nil {
		t.Fatal(err)
	}
	if buffer.String() != "content" {
		t.Errorf("the buffer holds %q after the upload, a retry would write only that", buffer.String())
	}
}
