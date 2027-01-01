//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package paperlessngx

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// NewClient creates a new Client instance using the given
// endpoint URL as well as Client options.
func NewClient(apiURL *url.URL, apiKey string, options ...ClientOption) (*Client, error) {
	prepareReq := func(ctx context.Context, req *http.Request) error {
		req.Header.Set("Authorization", fmt.Sprintf("Token %s", apiKey))
		req.Header.Set("Accept", "application/json")
		return nil
	}
	return newClient(apiURL, append(options, WithRequestEditors(prepareReq))...)
}
