//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package paperlessngx_test

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	paperlessngx "github.com/tdrn-org/go-paperless-ngx"
	"gopkg.in/dnaeon/go-vcr.v4/pkg/cassette"
	"gopkg.in/dnaeon/go-vcr.v4/pkg/recorder"
)

func TestLogsList(t *testing.T) {
	client := newClient(t)
	response, err := client.LogsList(t.Context())
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode())
}

func newClient(t *testing.T) *paperlessngx.Client {
	// Enable HTTP recording
	maskAuthorizationHeaderAndURL := func(i *cassette.Interaction) error {
		i.Request.Headers["Authorization"] = []string{"Token <masked token>"}
		url, err := url.Parse(i.Request.URL)
		if err != nil {
			return err
		}
		url.Scheme = "http"
		url.Host = "localhost:8000"
		i.Request.URL = url.String()
		i.Request.Host = url.Host
		return nil
	}
	vcr, err := recorder.New(filepath.Join("testdata", strings.ReplaceAll(t.Name(), "/", "_")), recorder.WithHook(maskAuthorizationHeaderAndURL, recorder.AfterCaptureHook))
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, vcr.Stop())
	})
	apiURLRaw := "http://localhost:8000/"
	apiKey := "<masked token>"
	if vcr.IsRecording() {
		apiURLRaw = os.Getenv("API_URL")
		apiKey = os.Getenv("API_KEY")
	}
	apiURL, err := url.Parse(apiURLRaw)
	require.NoError(t, err)
	client, err := paperlessngx.NewClient(apiURL, apiKey, paperlessngx.WithHttpClient(vcr.GetDefaultClient()))
	require.NoError(t, err)
	return client
}
