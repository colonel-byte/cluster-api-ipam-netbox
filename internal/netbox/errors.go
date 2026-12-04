// Copyright 2026 colonel-byte
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package netbox

import (
	"errors"
	"fmt"
	"time"
)

// ErrNotFound is returned when a lookup matches nothing.
var ErrNotFound = errors.New("not found in NetBox")

// ErrAmbiguous is returned when a selector matches more than one object.
var ErrAmbiguous = errors.New("selector matches more than one NetBox object")

// APIError is a non-2xx NetBox response.
type APIError struct {
	StatusCode int
	Body       string
	// RetryAfter is non-zero when the server sent a Retry-After header.
	RetryAfter time.Duration
}

func (e *APIError) Error() string {
	return fmt.Sprintf("netbox: HTTP %d: %s", e.StatusCode, e.Body)
}

// IsAuth reports whether err is a 401/403 from NetBox.
func IsAuth(err error) bool {
	var a *APIError
	return errors.As(err, &a) && (a.StatusCode == 401 || a.StatusCode == 403)
}

// IsConflict reports whether err is a 400/409/422 from NetBox - a terminal
// request error such as "no available IPs" or a duplicate address.
func IsConflict(err error) bool {
	var a *APIError
	return errors.As(err, &a) && (a.StatusCode == 400 || a.StatusCode == 409 || a.StatusCode == 422)
}

// IsRetryable reports whether err is transient (429 or 5xx).
func IsRetryable(err error) bool {
	var a *APIError
	return errors.As(err, &a) && (a.StatusCode == 429 || a.StatusCode >= 500)
}
