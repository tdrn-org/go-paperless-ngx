//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package mock_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tdrn-org/go-paperless-ngx/mock"
)

func TestStartStop(t *testing.T) {
	serverMock := mock.StartMockServer(nil)
	defer serverMock.Stop(t.Context())

	apiURL := serverMock.APIURL()
	require.NotNil(t, apiURL)
}
