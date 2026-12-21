// Generated from api.ClientWithResponsesInterface
package paperlessngx

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"runtime"
	"strings"

	"github.com/tdrn-org/go-paperless-ngx/api"
)

// ErrClientFailure indicates a system error while invoking the REST API.
var ErrClientFailure = errors.New("client call failure")

// ErrAPIFailure indicates an API error while invoking the REST API.
var ErrAPIFailure = errors.New("API failure")

// Client instances are used to access the REST API.
type Client struct {
	apiURL                  *url.URL
	apiClient               api.ClientWithResponsesInterface
	httpClient              api.HttpRequestDoer
	logger                  *slog.Logger
	requestEditors          []api.RequestEditorFn
	checkAPIResponseHandler func(*http.Response, any) (bool, error)
}

// ClientOption interface is used to set Client options during Client creation.
type ClientOption interface {
	// Apply sets one or more options in the given Client instance.
	Apply(client *Client)
}

// ClientOptionFunc type is used to wrap functions into a ClientOption instance.
type ClientOptionFunc func(client *Client)

// Apply sets one or more options in the given Client instance.
func (f ClientOptionFunc) Apply(client *Client) {
	f(client)
}

// WithHttpClient sets a Client instance's [http.Client] which is used
// to access the REST API.
func WithHttpClient(httpClient api.HttpRequestDoer) ClientOptionFunc {
	return func(client *Client) {
		client.httpClient = httpClient
	}
}

// WithLogger sets a Client instance's [slog.Logger] which is used
// for logging.
func WithLogger(logger *slog.Logger) ClientOptionFunc {
	return func(client *Client) {
		client.logger = logger
	}
}

// WithCheckAPIResponseHandler sets the check API response handler to invoke for extended
// API result checks.
//
// This handler is invoked everytime an API call returns without a system error. The returned
// bool value indicates whether the API call should be retried right away (e.g. after re-authentication).
// A returned nil error indicates success and the API response is forwarded to the caller. Otherwise
// the returned error is forwarded to the call.
func WithCheckAPIResponseHandler(checkAPIResponseHandler func(*http.Response, any) (bool, error)) ClientOptionFunc {
	return func(client *Client) {
		client.checkAPIResponseHandler = checkAPIResponseHandler
	}
}

// WithRequestEditors sets the [api.RequestEditorFn]s to applied to to each
// request issued via this Client instance.
func WithRequestEditors(requestEditors ...api.RequestEditorFn) ClientOptionFunc {
	return func(client *Client) {
		client.requestEditors = append(client.requestEditors, requestEditors...)
	}
}

func newClient(apiURL *url.URL, options ...ClientOption) (*Client, error) {
	client := &Client{
		apiURL: apiURL,
	}
	for _, option := range options {
		option.Apply(client)
	}
	if client.httpClient == nil {
		client.httpClient = &http.Client{}
	}
	if client.logger == nil {
		client.logger = slog.With(slog.String("client", apiURL.String()))
	}
	apiClient, err := api.NewClientWithResponses(apiURL.String(), api.WithHTTPClient(client.httpClient), api.WithRequestEditorFn(client.prepareRequest()))
	if err != nil {
		return nil, fmt.Errorf("failed to create client (cause: %w)", err)
	}
	client.apiClient = apiClient
	return client, nil
}

// See [api.ClientWithResponsesInterface.AcknowledgeTasksWithBodyWithResponse]
func (client *Client) AcknowledgeTasksWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.AcknowledgeTasksResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.AcknowledgeTasksWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.AcknowledgeTasksWithFormdataBodyWithResponse]
func (client *Client) AcknowledgeTasksWithFormdataBody(ctx context.Context, body api.AcknowledgeTasksFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.AcknowledgeTasksResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.AcknowledgeTasksWithFormdataBodyWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.AcknowledgeTasksWithResponse]
func (client *Client) AcknowledgeTasks(ctx context.Context, body api.AcknowledgeTasksJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.AcknowledgeTasksResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.AcknowledgeTasksWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.BulkDownloadWithBodyWithResponse]
func (client *Client) BulkDownloadWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.BulkDownloadResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.BulkDownloadWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.BulkDownloadWithResponse]
func (client *Client) BulkDownload(ctx context.Context, body api.BulkDownloadJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.BulkDownloadResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.BulkDownloadWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.BulkEditObjectsWithBodyWithResponse]
func (client *Client) BulkEditObjectsWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.BulkEditObjectsResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.BulkEditObjectsWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.BulkEditObjectsWithResponse]
func (client *Client) BulkEditObjects(ctx context.Context, body api.BulkEditObjectsJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.BulkEditObjectsResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.BulkEditObjectsWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.BulkEditWithBodyWithResponse]
func (client *Client) BulkEditWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.BulkEditResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.BulkEditWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.BulkEditWithResponse]
func (client *Client) BulkEdit(ctx context.Context, body api.BulkEditJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.BulkEditResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.BulkEditWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ConfigDestroyWithResponse]
func (client *Client) ConfigDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.ConfigDestroyResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ConfigDestroyWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ConfigListWithResponse]
func (client *Client) ConfigList(ctx context.Context, reqEditors ...api.RequestEditorFn) (*api.ConfigListResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ConfigListWithResponse(ctx, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ConfigPartialUpdateWithBodyWithResponse]
func (client *Client) ConfigPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.ConfigPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ConfigPartialUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ConfigPartialUpdateWithFormdataBodyWithResponse]
func (client *Client) ConfigPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.ConfigPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.ConfigPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ConfigPartialUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ConfigPartialUpdateWithResponse]
func (client *Client) ConfigPartialUpdate(ctx context.Context, id int, body api.ConfigPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.ConfigPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ConfigPartialUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ConfigRetrieveWithResponse]
func (client *Client) ConfigRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.ConfigRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ConfigRetrieveWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ConfigUpdateWithBodyWithResponse]
func (client *Client) ConfigUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.ConfigUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ConfigUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ConfigUpdateWithFormdataBodyWithResponse]
func (client *Client) ConfigUpdateWithFormdataBody(ctx context.Context, id int, body api.ConfigUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.ConfigUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ConfigUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ConfigUpdateWithResponse]
func (client *Client) ConfigUpdate(ctx context.Context, id int, body api.ConfigUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.ConfigUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ConfigUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.CorrespondentsCreateWithBodyWithResponse]
func (client *Client) CorrespondentsCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.CorrespondentsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.CorrespondentsCreateWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.CorrespondentsCreateWithFormdataBodyWithResponse]
func (client *Client) CorrespondentsCreateWithFormdataBody(ctx context.Context, body api.CorrespondentsCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.CorrespondentsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.CorrespondentsCreateWithFormdataBodyWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.CorrespondentsCreateWithResponse]
func (client *Client) CorrespondentsCreate(ctx context.Context, body api.CorrespondentsCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.CorrespondentsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.CorrespondentsCreateWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.CorrespondentsDestroyWithResponse]
func (client *Client) CorrespondentsDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.CorrespondentsDestroyResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.CorrespondentsDestroyWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.CorrespondentsListWithResponse]
func (client *Client) CorrespondentsList(ctx context.Context, params *api.CorrespondentsListParams, reqEditors ...api.RequestEditorFn) (*api.CorrespondentsListResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.CorrespondentsListWithResponse(ctx, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.CorrespondentsPartialUpdateWithBodyWithResponse]
func (client *Client) CorrespondentsPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.CorrespondentsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.CorrespondentsPartialUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.CorrespondentsPartialUpdateWithFormdataBodyWithResponse]
func (client *Client) CorrespondentsPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.CorrespondentsPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.CorrespondentsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.CorrespondentsPartialUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.CorrespondentsPartialUpdateWithResponse]
func (client *Client) CorrespondentsPartialUpdate(ctx context.Context, id int, body api.CorrespondentsPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.CorrespondentsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.CorrespondentsPartialUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.CorrespondentsRetrieveWithResponse]
func (client *Client) CorrespondentsRetrieve(ctx context.Context, id int, params *api.CorrespondentsRetrieveParams, reqEditors ...api.RequestEditorFn) (*api.CorrespondentsRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.CorrespondentsRetrieveWithResponse(ctx, id, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.CorrespondentsUpdateWithBodyWithResponse]
func (client *Client) CorrespondentsUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.CorrespondentsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.CorrespondentsUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.CorrespondentsUpdateWithFormdataBodyWithResponse]
func (client *Client) CorrespondentsUpdateWithFormdataBody(ctx context.Context, id int, body api.CorrespondentsUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.CorrespondentsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.CorrespondentsUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.CorrespondentsUpdateWithResponse]
func (client *Client) CorrespondentsUpdate(ctx context.Context, id int, body api.CorrespondentsUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.CorrespondentsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.CorrespondentsUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.CustomFieldsCreateWithBodyWithResponse]
func (client *Client) CustomFieldsCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.CustomFieldsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.CustomFieldsCreateWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.CustomFieldsCreateWithFormdataBodyWithResponse]
func (client *Client) CustomFieldsCreateWithFormdataBody(ctx context.Context, body api.CustomFieldsCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.CustomFieldsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.CustomFieldsCreateWithFormdataBodyWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.CustomFieldsCreateWithResponse]
func (client *Client) CustomFieldsCreate(ctx context.Context, body api.CustomFieldsCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.CustomFieldsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.CustomFieldsCreateWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.CustomFieldsDestroyWithResponse]
func (client *Client) CustomFieldsDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.CustomFieldsDestroyResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.CustomFieldsDestroyWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.CustomFieldsListWithResponse]
func (client *Client) CustomFieldsList(ctx context.Context, params *api.CustomFieldsListParams, reqEditors ...api.RequestEditorFn) (*api.CustomFieldsListResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.CustomFieldsListWithResponse(ctx, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.CustomFieldsPartialUpdateWithBodyWithResponse]
func (client *Client) CustomFieldsPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.CustomFieldsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.CustomFieldsPartialUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.CustomFieldsPartialUpdateWithFormdataBodyWithResponse]
func (client *Client) CustomFieldsPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.CustomFieldsPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.CustomFieldsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.CustomFieldsPartialUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.CustomFieldsPartialUpdateWithResponse]
func (client *Client) CustomFieldsPartialUpdate(ctx context.Context, id int, body api.CustomFieldsPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.CustomFieldsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.CustomFieldsPartialUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.CustomFieldsRetrieveWithResponse]
func (client *Client) CustomFieldsRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.CustomFieldsRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.CustomFieldsRetrieveWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.CustomFieldsUpdateWithBodyWithResponse]
func (client *Client) CustomFieldsUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.CustomFieldsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.CustomFieldsUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.CustomFieldsUpdateWithFormdataBodyWithResponse]
func (client *Client) CustomFieldsUpdateWithFormdataBody(ctx context.Context, id int, body api.CustomFieldsUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.CustomFieldsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.CustomFieldsUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.CustomFieldsUpdateWithResponse]
func (client *Client) CustomFieldsUpdate(ctx context.Context, id int, body api.CustomFieldsUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.CustomFieldsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.CustomFieldsUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentShareLinksWithResponse]
func (client *Client) DocumentShareLinks(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.DocumentShareLinksResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentShareLinksWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentTypesCreateWithBodyWithResponse]
func (client *Client) DocumentTypesCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentTypesCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentTypesCreateWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentTypesCreateWithFormdataBodyWithResponse]
func (client *Client) DocumentTypesCreateWithFormdataBody(ctx context.Context, body api.DocumentTypesCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentTypesCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentTypesCreateWithFormdataBodyWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentTypesCreateWithResponse]
func (client *Client) DocumentTypesCreate(ctx context.Context, body api.DocumentTypesCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentTypesCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentTypesCreateWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentTypesDestroyWithResponse]
func (client *Client) DocumentTypesDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.DocumentTypesDestroyResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentTypesDestroyWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentTypesListWithResponse]
func (client *Client) DocumentTypesList(ctx context.Context, params *api.DocumentTypesListParams, reqEditors ...api.RequestEditorFn) (*api.DocumentTypesListResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentTypesListWithResponse(ctx, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentTypesPartialUpdateWithBodyWithResponse]
func (client *Client) DocumentTypesPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentTypesPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentTypesPartialUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentTypesPartialUpdateWithFormdataBodyWithResponse]
func (client *Client) DocumentTypesPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.DocumentTypesPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentTypesPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentTypesPartialUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentTypesPartialUpdateWithResponse]
func (client *Client) DocumentTypesPartialUpdate(ctx context.Context, id int, body api.DocumentTypesPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentTypesPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentTypesPartialUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentTypesRetrieveWithResponse]
func (client *Client) DocumentTypesRetrieve(ctx context.Context, id int, params *api.DocumentTypesRetrieveParams, reqEditors ...api.RequestEditorFn) (*api.DocumentTypesRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentTypesRetrieveWithResponse(ctx, id, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentTypesUpdateWithBodyWithResponse]
func (client *Client) DocumentTypesUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentTypesUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentTypesUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentTypesUpdateWithFormdataBodyWithResponse]
func (client *Client) DocumentTypesUpdateWithFormdataBody(ctx context.Context, id int, body api.DocumentTypesUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentTypesUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentTypesUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentTypesUpdateWithResponse]
func (client *Client) DocumentTypesUpdate(ctx context.Context, id int, body api.DocumentTypesUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentTypesUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentTypesUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsAiSuggestionsRetrieveWithResponse]
func (client *Client) DocumentsAiSuggestionsRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.DocumentsAiSuggestionsRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsAiSuggestionsRetrieveWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsChatCreateWithBodyWithResponse]
func (client *Client) DocumentsChatCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsChatCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsChatCreateWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsChatCreateWithFormdataBodyWithResponse]
func (client *Client) DocumentsChatCreateWithFormdataBody(ctx context.Context, body api.DocumentsChatCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsChatCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsChatCreateWithFormdataBodyWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsChatCreateWithResponse]
func (client *Client) DocumentsChatCreate(ctx context.Context, body api.DocumentsChatCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsChatCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsChatCreateWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsDeleteVersionWithResponse]
func (client *Client) DocumentsDeleteVersion(ctx context.Context, id int, versionId int, reqEditors ...api.RequestEditorFn) (*api.DocumentsDeleteVersionResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsDeleteVersionWithResponse(ctx, id, versionId, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsDeleteWithBodyWithResponse]
func (client *Client) DocumentsDeleteWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsDeleteResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsDeleteWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsDeleteWithResponse]
func (client *Client) DocumentsDelete(ctx context.Context, body api.DocumentsDeleteJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsDeleteResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsDeleteWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsDestroyWithResponse]
func (client *Client) DocumentsDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.DocumentsDestroyResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsDestroyWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsDownloadRetrieveWithResponse]
func (client *Client) DocumentsDownloadRetrieve(ctx context.Context, id int, params *api.DocumentsDownloadRetrieveParams, reqEditors ...api.RequestEditorFn) (*api.DocumentsDownloadRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsDownloadRetrieveWithResponse(ctx, id, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsEditPdfWithBodyWithResponse]
func (client *Client) DocumentsEditPdfWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsEditPdfResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsEditPdfWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsEditPdfWithResponse]
func (client *Client) DocumentsEditPdf(ctx context.Context, body api.DocumentsEditPdfJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsEditPdfResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsEditPdfWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsEmailDocumentWithBodyWithResponse]
func (client *Client) DocumentsEmailDocumentWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsEmailDocumentResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsEmailDocumentWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsEmailDocumentWithFormdataBodyWithResponse]
func (client *Client) DocumentsEmailDocumentWithFormdataBody(ctx context.Context, id int, body api.DocumentsEmailDocumentFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsEmailDocumentResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsEmailDocumentWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsEmailDocumentWithResponse]
func (client *Client) DocumentsEmailDocument(ctx context.Context, id int, body api.DocumentsEmailDocumentJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsEmailDocumentResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsEmailDocumentWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsHistoryListWithResponse]
func (client *Client) DocumentsHistoryList(ctx context.Context, id int, params *api.DocumentsHistoryListParams, reqEditors ...api.RequestEditorFn) (*api.DocumentsHistoryListResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsHistoryListWithResponse(ctx, id, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsListWithResponse]
func (client *Client) DocumentsList(ctx context.Context, params *api.DocumentsListParams, reqEditors ...api.RequestEditorFn) (*api.DocumentsListResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsListWithResponse(ctx, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsMergeAsVersionsWithBodyWithResponse]
func (client *Client) DocumentsMergeAsVersionsWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsMergeAsVersionsResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsMergeAsVersionsWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsMergeAsVersionsWithResponse]
func (client *Client) DocumentsMergeAsVersions(ctx context.Context, body api.DocumentsMergeAsVersionsJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsMergeAsVersionsResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsMergeAsVersionsWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsMergeWithBodyWithResponse]
func (client *Client) DocumentsMergeWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsMergeResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsMergeWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsMergeWithResponse]
func (client *Client) DocumentsMerge(ctx context.Context, body api.DocumentsMergeJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsMergeResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsMergeWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsMetadataRetrieveWithResponse]
func (client *Client) DocumentsMetadataRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.DocumentsMetadataRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsMetadataRetrieveWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsNextAsnRetrieveWithResponse]
func (client *Client) DocumentsNextAsnRetrieve(ctx context.Context, reqEditors ...api.RequestEditorFn) (*api.DocumentsNextAsnRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsNextAsnRetrieveWithResponse(ctx, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsNotesCreateWithBodyWithResponse]
func (client *Client) DocumentsNotesCreateWithBody(ctx context.Context, id int, params *api.DocumentsNotesCreateParams, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsNotesCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsNotesCreateWithBodyWithResponse(ctx, id, params, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsNotesCreateWithFormdataBodyWithResponse]
func (client *Client) DocumentsNotesCreateWithFormdataBody(ctx context.Context, id int, params *api.DocumentsNotesCreateParams, body api.DocumentsNotesCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsNotesCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsNotesCreateWithFormdataBodyWithResponse(ctx, id, params, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsNotesCreateWithResponse]
func (client *Client) DocumentsNotesCreate(ctx context.Context, id int, params *api.DocumentsNotesCreateParams, body api.DocumentsNotesCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsNotesCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsNotesCreateWithResponse(ctx, id, params, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsNotesDestroyWithResponse]
func (client *Client) DocumentsNotesDestroy(ctx context.Context, id int, params *api.DocumentsNotesDestroyParams, reqEditors ...api.RequestEditorFn) (*api.DocumentsNotesDestroyResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsNotesDestroyWithResponse(ctx, id, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsNotesListWithResponse]
func (client *Client) DocumentsNotesList(ctx context.Context, id int, params *api.DocumentsNotesListParams, reqEditors ...api.RequestEditorFn) (*api.DocumentsNotesListResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsNotesListWithResponse(ctx, id, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsPartialUpdateWithBodyWithResponse]
func (client *Client) DocumentsPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsPartialUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsPartialUpdateWithFormdataBodyWithResponse]
func (client *Client) DocumentsPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.DocumentsPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsPartialUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsPartialUpdateWithResponse]
func (client *Client) DocumentsPartialUpdate(ctx context.Context, id int, body api.DocumentsPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsPartialUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsPostDocumentCreateWithBodyWithResponse]
func (client *Client) DocumentsPostDocumentCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsPostDocumentCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsPostDocumentCreateWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsPreviewRetrieveWithResponse]
func (client *Client) DocumentsPreviewRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.DocumentsPreviewRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsPreviewRetrieveWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsRemovePasswordWithBodyWithResponse]
func (client *Client) DocumentsRemovePasswordWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsRemovePasswordResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsRemovePasswordWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsRemovePasswordWithResponse]
func (client *Client) DocumentsRemovePassword(ctx context.Context, body api.DocumentsRemovePasswordJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsRemovePasswordResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsRemovePasswordWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsReprocessWithBodyWithResponse]
func (client *Client) DocumentsReprocessWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsReprocessResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsReprocessWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsReprocessWithResponse]
func (client *Client) DocumentsReprocess(ctx context.Context, body api.DocumentsReprocessJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsReprocessResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsReprocessWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsRetrieveWithResponse]
func (client *Client) DocumentsRetrieve(ctx context.Context, id int, params *api.DocumentsRetrieveParams, reqEditors ...api.RequestEditorFn) (*api.DocumentsRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsRetrieveWithResponse(ctx, id, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsRootWithResponse]
func (client *Client) DocumentsRoot(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.DocumentsRootResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsRootWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsRotateWithBodyWithResponse]
func (client *Client) DocumentsRotateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsRotateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsRotateWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsRotateWithResponse]
func (client *Client) DocumentsRotate(ctx context.Context, body api.DocumentsRotateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsRotateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsRotateWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsRunZoneOcrBulkWithBodyWithResponse]
func (client *Client) DocumentsRunZoneOcrBulkWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsRunZoneOcrBulkResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsRunZoneOcrBulkWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsRunZoneOcrBulkWithResponse]
func (client *Client) DocumentsRunZoneOcrBulk(ctx context.Context, body api.DocumentsRunZoneOcrBulkJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsRunZoneOcrBulkResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsRunZoneOcrBulkWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsRunZoneOcrWithBodyWithResponse]
func (client *Client) DocumentsRunZoneOcrWithBody(ctx context.Context, id int, params *api.DocumentsRunZoneOcrParams, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsRunZoneOcrResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsRunZoneOcrWithBodyWithResponse(ctx, id, params, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsRunZoneOcrWithFormdataBodyWithResponse]
func (client *Client) DocumentsRunZoneOcrWithFormdataBody(ctx context.Context, id int, params *api.DocumentsRunZoneOcrParams, body api.DocumentsRunZoneOcrFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsRunZoneOcrResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsRunZoneOcrWithFormdataBodyWithResponse(ctx, id, params, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsRunZoneOcrWithResponse]
func (client *Client) DocumentsRunZoneOcr(ctx context.Context, id int, params *api.DocumentsRunZoneOcrParams, body api.DocumentsRunZoneOcrJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsRunZoneOcrResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsRunZoneOcrWithResponse(ctx, id, params, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsSelectionDataCreateWithBodyWithResponse]
func (client *Client) DocumentsSelectionDataCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsSelectionDataCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsSelectionDataCreateWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsSelectionDataCreateWithResponse]
func (client *Client) DocumentsSelectionDataCreate(ctx context.Context, body api.DocumentsSelectionDataCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsSelectionDataCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsSelectionDataCreateWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsSuggestionsRetrieveWithResponse]
func (client *Client) DocumentsSuggestionsRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.DocumentsSuggestionsRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsSuggestionsRetrieveWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsThumbRetrieveWithResponse]
func (client *Client) DocumentsThumbRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.DocumentsThumbRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsThumbRetrieveWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsUpdateVersionLabelWithBodyWithResponse]
func (client *Client) DocumentsUpdateVersionLabelWithBody(ctx context.Context, id int, versionId int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsUpdateVersionLabelResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsUpdateVersionLabelWithBodyWithResponse(ctx, id, versionId, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsUpdateVersionLabelWithFormdataBodyWithResponse]
func (client *Client) DocumentsUpdateVersionLabelWithFormdataBody(ctx context.Context, id int, versionId int, body api.DocumentsUpdateVersionLabelFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsUpdateVersionLabelResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsUpdateVersionLabelWithFormdataBodyWithResponse(ctx, id, versionId, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsUpdateVersionLabelWithResponse]
func (client *Client) DocumentsUpdateVersionLabel(ctx context.Context, id int, versionId int, body api.DocumentsUpdateVersionLabelJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsUpdateVersionLabelResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsUpdateVersionLabelWithResponse(ctx, id, versionId, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsUpdateVersionWithBodyWithResponse]
func (client *Client) DocumentsUpdateVersionWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsUpdateVersionResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsUpdateVersionWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsUpdateWithBodyWithResponse]
func (client *Client) DocumentsUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsUpdateWithFormdataBodyWithResponse]
func (client *Client) DocumentsUpdateWithFormdataBody(ctx context.Context, id int, body api.DocumentsUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.DocumentsUpdateWithResponse]
func (client *Client) DocumentsUpdate(ctx context.Context, id int, body api.DocumentsUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.DocumentsUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.EmailDocumentsWithBodyWithResponse]
func (client *Client) EmailDocumentsWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.EmailDocumentsResponse2, error) {
	retry := true
	for {
		response, err := client.apiClient.EmailDocumentsWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.EmailDocumentsWithFormdataBodyWithResponse]
func (client *Client) EmailDocumentsWithFormdataBody(ctx context.Context, body api.EmailDocumentsFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.EmailDocumentsResponse2, error) {
	retry := true
	for {
		response, err := client.apiClient.EmailDocumentsWithFormdataBodyWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.EmailDocumentsWithResponse]
func (client *Client) EmailDocuments(ctx context.Context, body api.EmailDocumentsJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.EmailDocumentsResponse2, error) {
	retry := true
	for {
		response, err := client.apiClient.EmailDocumentsWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.GroupsCreateWithBodyWithResponse]
func (client *Client) GroupsCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.GroupsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.GroupsCreateWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.GroupsCreateWithFormdataBodyWithResponse]
func (client *Client) GroupsCreateWithFormdataBody(ctx context.Context, body api.GroupsCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.GroupsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.GroupsCreateWithFormdataBodyWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.GroupsCreateWithResponse]
func (client *Client) GroupsCreate(ctx context.Context, body api.GroupsCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.GroupsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.GroupsCreateWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.GroupsDestroyWithResponse]
func (client *Client) GroupsDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.GroupsDestroyResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.GroupsDestroyWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.GroupsListWithResponse]
func (client *Client) GroupsList(ctx context.Context, params *api.GroupsListParams, reqEditors ...api.RequestEditorFn) (*api.GroupsListResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.GroupsListWithResponse(ctx, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.GroupsPartialUpdateWithBodyWithResponse]
func (client *Client) GroupsPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.GroupsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.GroupsPartialUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.GroupsPartialUpdateWithFormdataBodyWithResponse]
func (client *Client) GroupsPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.GroupsPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.GroupsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.GroupsPartialUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.GroupsPartialUpdateWithResponse]
func (client *Client) GroupsPartialUpdate(ctx context.Context, id int, body api.GroupsPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.GroupsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.GroupsPartialUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.GroupsRetrieveWithResponse]
func (client *Client) GroupsRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.GroupsRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.GroupsRetrieveWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.GroupsUpdateWithBodyWithResponse]
func (client *Client) GroupsUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.GroupsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.GroupsUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.GroupsUpdateWithFormdataBodyWithResponse]
func (client *Client) GroupsUpdateWithFormdataBody(ctx context.Context, id int, body api.GroupsUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.GroupsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.GroupsUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.GroupsUpdateWithResponse]
func (client *Client) GroupsUpdate(ctx context.Context, id int, body api.GroupsUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.GroupsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.GroupsUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.LogsListWithResponse]
func (client *Client) LogsList(ctx context.Context, reqEditors ...api.RequestEditorFn) (*api.LogsListResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.LogsListWithResponse(ctx, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailAccountProcessWithBodyWithResponse]
func (client *Client) MailAccountProcessWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.MailAccountProcessResponse2, error) {
	retry := true
	for {
		response, err := client.apiClient.MailAccountProcessWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailAccountProcessWithFormdataBodyWithResponse]
func (client *Client) MailAccountProcessWithFormdataBody(ctx context.Context, id int, body api.MailAccountProcessFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailAccountProcessResponse2, error) {
	retry := true
	for {
		response, err := client.apiClient.MailAccountProcessWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailAccountProcessWithResponse]
func (client *Client) MailAccountProcess(ctx context.Context, id int, body api.MailAccountProcessJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailAccountProcessResponse2, error) {
	retry := true
	for {
		response, err := client.apiClient.MailAccountProcessWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailAccountTestWithBodyWithResponse]
func (client *Client) MailAccountTestWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.MailAccountTestResponse2, error) {
	retry := true
	for {
		response, err := client.apiClient.MailAccountTestWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailAccountTestWithFormdataBodyWithResponse]
func (client *Client) MailAccountTestWithFormdataBody(ctx context.Context, body api.MailAccountTestFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailAccountTestResponse2, error) {
	retry := true
	for {
		response, err := client.apiClient.MailAccountTestWithFormdataBodyWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailAccountTestWithResponse]
func (client *Client) MailAccountTest(ctx context.Context, body api.MailAccountTestJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailAccountTestResponse2, error) {
	retry := true
	for {
		response, err := client.apiClient.MailAccountTestWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailAccountsCreateWithBodyWithResponse]
func (client *Client) MailAccountsCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.MailAccountsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.MailAccountsCreateWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailAccountsCreateWithFormdataBodyWithResponse]
func (client *Client) MailAccountsCreateWithFormdataBody(ctx context.Context, body api.MailAccountsCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailAccountsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.MailAccountsCreateWithFormdataBodyWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailAccountsCreateWithResponse]
func (client *Client) MailAccountsCreate(ctx context.Context, body api.MailAccountsCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailAccountsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.MailAccountsCreateWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailAccountsDestroyWithResponse]
func (client *Client) MailAccountsDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.MailAccountsDestroyResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.MailAccountsDestroyWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailAccountsListWithResponse]
func (client *Client) MailAccountsList(ctx context.Context, params *api.MailAccountsListParams, reqEditors ...api.RequestEditorFn) (*api.MailAccountsListResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.MailAccountsListWithResponse(ctx, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailAccountsPartialUpdateWithBodyWithResponse]
func (client *Client) MailAccountsPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.MailAccountsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.MailAccountsPartialUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailAccountsPartialUpdateWithFormdataBodyWithResponse]
func (client *Client) MailAccountsPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.MailAccountsPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailAccountsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.MailAccountsPartialUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailAccountsPartialUpdateWithResponse]
func (client *Client) MailAccountsPartialUpdate(ctx context.Context, id int, body api.MailAccountsPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailAccountsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.MailAccountsPartialUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailAccountsRetrieveWithResponse]
func (client *Client) MailAccountsRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.MailAccountsRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.MailAccountsRetrieveWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailAccountsUpdateWithBodyWithResponse]
func (client *Client) MailAccountsUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.MailAccountsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.MailAccountsUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailAccountsUpdateWithFormdataBodyWithResponse]
func (client *Client) MailAccountsUpdateWithFormdataBody(ctx context.Context, id int, body api.MailAccountsUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailAccountsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.MailAccountsUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailAccountsUpdateWithResponse]
func (client *Client) MailAccountsUpdate(ctx context.Context, id int, body api.MailAccountsUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailAccountsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.MailAccountsUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailRulesCreateWithBodyWithResponse]
func (client *Client) MailRulesCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.MailRulesCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.MailRulesCreateWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailRulesCreateWithFormdataBodyWithResponse]
func (client *Client) MailRulesCreateWithFormdataBody(ctx context.Context, body api.MailRulesCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailRulesCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.MailRulesCreateWithFormdataBodyWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailRulesCreateWithResponse]
func (client *Client) MailRulesCreate(ctx context.Context, body api.MailRulesCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailRulesCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.MailRulesCreateWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailRulesDestroyWithResponse]
func (client *Client) MailRulesDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.MailRulesDestroyResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.MailRulesDestroyWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailRulesListWithResponse]
func (client *Client) MailRulesList(ctx context.Context, params *api.MailRulesListParams, reqEditors ...api.RequestEditorFn) (*api.MailRulesListResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.MailRulesListWithResponse(ctx, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailRulesPartialUpdateWithBodyWithResponse]
func (client *Client) MailRulesPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.MailRulesPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.MailRulesPartialUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailRulesPartialUpdateWithFormdataBodyWithResponse]
func (client *Client) MailRulesPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.MailRulesPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailRulesPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.MailRulesPartialUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailRulesPartialUpdateWithResponse]
func (client *Client) MailRulesPartialUpdate(ctx context.Context, id int, body api.MailRulesPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailRulesPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.MailRulesPartialUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailRulesRetrieveWithResponse]
func (client *Client) MailRulesRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.MailRulesRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.MailRulesRetrieveWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailRulesUpdateWithBodyWithResponse]
func (client *Client) MailRulesUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.MailRulesUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.MailRulesUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailRulesUpdateWithFormdataBodyWithResponse]
func (client *Client) MailRulesUpdateWithFormdataBody(ctx context.Context, id int, body api.MailRulesUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailRulesUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.MailRulesUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.MailRulesUpdateWithResponse]
func (client *Client) MailRulesUpdate(ctx context.Context, id int, body api.MailRulesUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailRulesUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.MailRulesUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.OauthCallbackRetrieveWithResponse]
func (client *Client) OauthCallbackRetrieve(ctx context.Context, params *api.OauthCallbackRetrieveParams, reqEditors ...api.RequestEditorFn) (*api.OauthCallbackRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.OauthCallbackRetrieveWithResponse(ctx, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.OcrTemplatesCreateWithBodyWithResponse]
func (client *Client) OcrTemplatesCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.OcrTemplatesCreateWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.OcrTemplatesCreateWithFormdataBodyWithResponse]
func (client *Client) OcrTemplatesCreateWithFormdataBody(ctx context.Context, body api.OcrTemplatesCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.OcrTemplatesCreateWithFormdataBodyWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.OcrTemplatesCreateWithResponse]
func (client *Client) OcrTemplatesCreate(ctx context.Context, body api.OcrTemplatesCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.OcrTemplatesCreateWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.OcrTemplatesDestroyWithResponse]
func (client *Client) OcrTemplatesDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesDestroyResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.OcrTemplatesDestroyWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.OcrTemplatesDocumentPageImageRetrieveWithResponse]
func (client *Client) OcrTemplatesDocumentPageImageRetrieve(ctx context.Context, docId int, page int, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesDocumentPageImageRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.OcrTemplatesDocumentPageImageRetrieveWithResponse(ctx, docId, page, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.OcrTemplatesListWithResponse]
func (client *Client) OcrTemplatesList(ctx context.Context, params *api.OcrTemplatesListParams, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesListResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.OcrTemplatesListWithResponse(ctx, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.OcrTemplatesPartialUpdateWithBodyWithResponse]
func (client *Client) OcrTemplatesPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.OcrTemplatesPartialUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.OcrTemplatesPartialUpdateWithFormdataBodyWithResponse]
func (client *Client) OcrTemplatesPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.OcrTemplatesPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.OcrTemplatesPartialUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.OcrTemplatesPartialUpdateWithResponse]
func (client *Client) OcrTemplatesPartialUpdate(ctx context.Context, id int, body api.OcrTemplatesPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.OcrTemplatesPartialUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.OcrTemplatesRetrieveWithResponse]
func (client *Client) OcrTemplatesRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.OcrTemplatesRetrieveWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.OcrTemplatesTestZoneCreateWithBodyWithResponse]
func (client *Client) OcrTemplatesTestZoneCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesTestZoneCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.OcrTemplatesTestZoneCreateWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.OcrTemplatesTestZoneCreateWithFormdataBodyWithResponse]
func (client *Client) OcrTemplatesTestZoneCreateWithFormdataBody(ctx context.Context, body api.OcrTemplatesTestZoneCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesTestZoneCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.OcrTemplatesTestZoneCreateWithFormdataBodyWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.OcrTemplatesTestZoneCreateWithResponse]
func (client *Client) OcrTemplatesTestZoneCreate(ctx context.Context, body api.OcrTemplatesTestZoneCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesTestZoneCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.OcrTemplatesTestZoneCreateWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.OcrTemplatesUpdateWithBodyWithResponse]
func (client *Client) OcrTemplatesUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.OcrTemplatesUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.OcrTemplatesUpdateWithFormdataBodyWithResponse]
func (client *Client) OcrTemplatesUpdateWithFormdataBody(ctx context.Context, id int, body api.OcrTemplatesUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.OcrTemplatesUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.OcrTemplatesUpdateWithResponse]
func (client *Client) OcrTemplatesUpdate(ctx context.Context, id int, body api.OcrTemplatesUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.OcrTemplatesUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ProcessedMailBulkDeleteWithBodyWithResponse]
func (client *Client) ProcessedMailBulkDeleteWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.ProcessedMailBulkDeleteResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ProcessedMailBulkDeleteWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ProcessedMailBulkDeleteWithFormdataBodyWithResponse]
func (client *Client) ProcessedMailBulkDeleteWithFormdataBody(ctx context.Context, body api.ProcessedMailBulkDeleteFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.ProcessedMailBulkDeleteResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ProcessedMailBulkDeleteWithFormdataBodyWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ProcessedMailBulkDeleteWithResponse]
func (client *Client) ProcessedMailBulkDelete(ctx context.Context, body api.ProcessedMailBulkDeleteJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.ProcessedMailBulkDeleteResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ProcessedMailBulkDeleteWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ProcessedMailListWithResponse]
func (client *Client) ProcessedMailList(ctx context.Context, params *api.ProcessedMailListParams, reqEditors ...api.RequestEditorFn) (*api.ProcessedMailListResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ProcessedMailListWithResponse(ctx, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ProcessedMailRetrieveWithResponse]
func (client *Client) ProcessedMailRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.ProcessedMailRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ProcessedMailRetrieveWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ProfileDisconnectSocialAccountCreateWithBodyWithResponse]
func (client *Client) ProfileDisconnectSocialAccountCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.ProfileDisconnectSocialAccountCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ProfileDisconnectSocialAccountCreateWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ProfileDisconnectSocialAccountCreateWithResponse]
func (client *Client) ProfileDisconnectSocialAccountCreate(ctx context.Context, body api.ProfileDisconnectSocialAccountCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.ProfileDisconnectSocialAccountCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ProfileDisconnectSocialAccountCreateWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ProfileGenerateAuthTokenCreateWithResponse]
func (client *Client) ProfileGenerateAuthTokenCreate(ctx context.Context, reqEditors ...api.RequestEditorFn) (*api.ProfileGenerateAuthTokenCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ProfileGenerateAuthTokenCreateWithResponse(ctx, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ProfilePartialUpdateWithBodyWithResponse]
func (client *Client) ProfilePartialUpdateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.ProfilePartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ProfilePartialUpdateWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ProfilePartialUpdateWithFormdataBodyWithResponse]
func (client *Client) ProfilePartialUpdateWithFormdataBody(ctx context.Context, body api.ProfilePartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.ProfilePartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ProfilePartialUpdateWithFormdataBodyWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ProfilePartialUpdateWithResponse]
func (client *Client) ProfilePartialUpdate(ctx context.Context, body api.ProfilePartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.ProfilePartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ProfilePartialUpdateWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ProfileRetrieveWithResponse]
func (client *Client) ProfileRetrieve(ctx context.Context, reqEditors ...api.RequestEditorFn) (*api.ProfileRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ProfileRetrieveWithResponse(ctx, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ProfileSocialAccountProvidersListWithResponse]
func (client *Client) ProfileSocialAccountProvidersList(ctx context.Context, reqEditors ...api.RequestEditorFn) (*api.ProfileSocialAccountProvidersListResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ProfileSocialAccountProvidersListWithResponse(ctx, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ProfileTotpCreateWithBodyWithResponse]
func (client *Client) ProfileTotpCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.ProfileTotpCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ProfileTotpCreateWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ProfileTotpCreateWithResponse]
func (client *Client) ProfileTotpCreate(ctx context.Context, body api.ProfileTotpCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.ProfileTotpCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ProfileTotpCreateWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ProfileTotpDestroyWithResponse]
func (client *Client) ProfileTotpDestroy(ctx context.Context, reqEditors ...api.RequestEditorFn) (*api.ProfileTotpDestroyResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ProfileTotpDestroyWithResponse(ctx, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ProfileTotpRetrieveWithResponse]
func (client *Client) ProfileTotpRetrieve(ctx context.Context, reqEditors ...api.RequestEditorFn) (*api.ProfileTotpRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ProfileTotpRetrieveWithResponse(ctx, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ReleaseNotesRetrieveWithResponse]
func (client *Client) ReleaseNotesRetrieve(ctx context.Context, params *api.ReleaseNotesRetrieveParams, reqEditors ...api.RequestEditorFn) (*api.ReleaseNotesRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ReleaseNotesRetrieveWithResponse(ctx, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.RemoteVersionRetrieveWithResponse]
func (client *Client) RemoteVersionRetrieve(ctx context.Context, reqEditors ...api.RequestEditorFn) (*api.RemoteVersionRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.RemoteVersionRetrieveWithResponse(ctx, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.RetrieveLogWithResponse]
func (client *Client) RetrieveLog(ctx context.Context, id api.RetrieveLogParamsId, params *api.RetrieveLogParams, reqEditors ...api.RequestEditorFn) (*api.RetrieveLogResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.RetrieveLogWithResponse(ctx, id, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.RunTaskWithBodyWithResponse]
func (client *Client) RunTaskWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.RunTaskResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.RunTaskWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.RunTaskWithFormdataBodyWithResponse]
func (client *Client) RunTaskWithFormdataBody(ctx context.Context, body api.RunTaskFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.RunTaskResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.RunTaskWithFormdataBodyWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.RunTaskWithResponse]
func (client *Client) RunTask(ctx context.Context, body api.RunTaskJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.RunTaskResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.RunTaskWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.SavedViewsCreateWithBodyWithResponse]
func (client *Client) SavedViewsCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.SavedViewsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.SavedViewsCreateWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.SavedViewsCreateWithFormdataBodyWithResponse]
func (client *Client) SavedViewsCreateWithFormdataBody(ctx context.Context, body api.SavedViewsCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.SavedViewsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.SavedViewsCreateWithFormdataBodyWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.SavedViewsCreateWithResponse]
func (client *Client) SavedViewsCreate(ctx context.Context, body api.SavedViewsCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.SavedViewsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.SavedViewsCreateWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.SavedViewsDestroyWithResponse]
func (client *Client) SavedViewsDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.SavedViewsDestroyResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.SavedViewsDestroyWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.SavedViewsListWithResponse]
func (client *Client) SavedViewsList(ctx context.Context, params *api.SavedViewsListParams, reqEditors ...api.RequestEditorFn) (*api.SavedViewsListResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.SavedViewsListWithResponse(ctx, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.SavedViewsPartialUpdateWithBodyWithResponse]
func (client *Client) SavedViewsPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.SavedViewsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.SavedViewsPartialUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.SavedViewsPartialUpdateWithFormdataBodyWithResponse]
func (client *Client) SavedViewsPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.SavedViewsPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.SavedViewsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.SavedViewsPartialUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.SavedViewsPartialUpdateWithResponse]
func (client *Client) SavedViewsPartialUpdate(ctx context.Context, id int, body api.SavedViewsPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.SavedViewsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.SavedViewsPartialUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.SavedViewsRetrieveWithResponse]
func (client *Client) SavedViewsRetrieve(ctx context.Context, id int, params *api.SavedViewsRetrieveParams, reqEditors ...api.RequestEditorFn) (*api.SavedViewsRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.SavedViewsRetrieveWithResponse(ctx, id, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.SavedViewsUpdateWithBodyWithResponse]
func (client *Client) SavedViewsUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.SavedViewsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.SavedViewsUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.SavedViewsUpdateWithFormdataBodyWithResponse]
func (client *Client) SavedViewsUpdateWithFormdataBody(ctx context.Context, id int, body api.SavedViewsUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.SavedViewsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.SavedViewsUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.SavedViewsUpdateWithResponse]
func (client *Client) SavedViewsUpdate(ctx context.Context, id int, body api.SavedViewsUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.SavedViewsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.SavedViewsUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.SearchAutocompleteListWithResponse]
func (client *Client) SearchAutocompleteList(ctx context.Context, params *api.SearchAutocompleteListParams, reqEditors ...api.RequestEditorFn) (*api.SearchAutocompleteListResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.SearchAutocompleteListWithResponse(ctx, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.SearchRetrieveWithResponse]
func (client *Client) SearchRetrieve(ctx context.Context, params *api.SearchRetrieveParams, reqEditors ...api.RequestEditorFn) (*api.SearchRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.SearchRetrieveWithResponse(ctx, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ShareLinkBundlesCreateWithBodyWithResponse]
func (client *Client) ShareLinkBundlesCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.ShareLinkBundlesCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ShareLinkBundlesCreateWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ShareLinkBundlesCreateWithFormdataBodyWithResponse]
func (client *Client) ShareLinkBundlesCreateWithFormdataBody(ctx context.Context, body api.ShareLinkBundlesCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.ShareLinkBundlesCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ShareLinkBundlesCreateWithFormdataBodyWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ShareLinkBundlesCreateWithResponse]
func (client *Client) ShareLinkBundlesCreate(ctx context.Context, body api.ShareLinkBundlesCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.ShareLinkBundlesCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ShareLinkBundlesCreateWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ShareLinkBundlesDestroyWithResponse]
func (client *Client) ShareLinkBundlesDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.ShareLinkBundlesDestroyResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ShareLinkBundlesDestroyWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ShareLinkBundlesListWithResponse]
func (client *Client) ShareLinkBundlesList(ctx context.Context, params *api.ShareLinkBundlesListParams, reqEditors ...api.RequestEditorFn) (*api.ShareLinkBundlesListResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ShareLinkBundlesListWithResponse(ctx, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ShareLinkBundlesRebuildWithBodyWithResponse]
func (client *Client) ShareLinkBundlesRebuildWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.ShareLinkBundlesRebuildResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ShareLinkBundlesRebuildWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ShareLinkBundlesRebuildWithFormdataBodyWithResponse]
func (client *Client) ShareLinkBundlesRebuildWithFormdataBody(ctx context.Context, id int, body api.ShareLinkBundlesRebuildFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.ShareLinkBundlesRebuildResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ShareLinkBundlesRebuildWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ShareLinkBundlesRebuildWithResponse]
func (client *Client) ShareLinkBundlesRebuild(ctx context.Context, id int, body api.ShareLinkBundlesRebuildJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.ShareLinkBundlesRebuildResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ShareLinkBundlesRebuildWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ShareLinkBundlesRetrieveWithResponse]
func (client *Client) ShareLinkBundlesRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.ShareLinkBundlesRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ShareLinkBundlesRetrieveWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ShareLinksCreateWithBodyWithResponse]
func (client *Client) ShareLinksCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.ShareLinksCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ShareLinksCreateWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ShareLinksCreateWithFormdataBodyWithResponse]
func (client *Client) ShareLinksCreateWithFormdataBody(ctx context.Context, body api.ShareLinksCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.ShareLinksCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ShareLinksCreateWithFormdataBodyWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ShareLinksCreateWithResponse]
func (client *Client) ShareLinksCreate(ctx context.Context, body api.ShareLinksCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.ShareLinksCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ShareLinksCreateWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ShareLinksDestroyWithResponse]
func (client *Client) ShareLinksDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.ShareLinksDestroyResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ShareLinksDestroyWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ShareLinksListWithResponse]
func (client *Client) ShareLinksList(ctx context.Context, params *api.ShareLinksListParams, reqEditors ...api.RequestEditorFn) (*api.ShareLinksListResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ShareLinksListWithResponse(ctx, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.ShareLinksRetrieveWithResponse]
func (client *Client) ShareLinksRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.ShareLinksRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.ShareLinksRetrieveWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.StatisticsRetrieveWithResponse]
func (client *Client) StatisticsRetrieve(ctx context.Context, reqEditors ...api.RequestEditorFn) (*api.StatisticsRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.StatisticsRetrieveWithResponse(ctx, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.StatusRetrieveWithResponse]
func (client *Client) StatusRetrieve(ctx context.Context, reqEditors ...api.RequestEditorFn) (*api.StatusRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.StatusRetrieveWithResponse(ctx, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.StoragePathsCreateWithBodyWithResponse]
func (client *Client) StoragePathsCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.StoragePathsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.StoragePathsCreateWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.StoragePathsCreateWithFormdataBodyWithResponse]
func (client *Client) StoragePathsCreateWithFormdataBody(ctx context.Context, body api.StoragePathsCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.StoragePathsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.StoragePathsCreateWithFormdataBodyWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.StoragePathsCreateWithResponse]
func (client *Client) StoragePathsCreate(ctx context.Context, body api.StoragePathsCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.StoragePathsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.StoragePathsCreateWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.StoragePathsDestroyWithResponse]
func (client *Client) StoragePathsDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.StoragePathsDestroyResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.StoragePathsDestroyWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.StoragePathsListWithResponse]
func (client *Client) StoragePathsList(ctx context.Context, params *api.StoragePathsListParams, reqEditors ...api.RequestEditorFn) (*api.StoragePathsListResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.StoragePathsListWithResponse(ctx, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.StoragePathsPartialUpdateWithBodyWithResponse]
func (client *Client) StoragePathsPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.StoragePathsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.StoragePathsPartialUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.StoragePathsPartialUpdateWithFormdataBodyWithResponse]
func (client *Client) StoragePathsPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.StoragePathsPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.StoragePathsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.StoragePathsPartialUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.StoragePathsPartialUpdateWithResponse]
func (client *Client) StoragePathsPartialUpdate(ctx context.Context, id int, body api.StoragePathsPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.StoragePathsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.StoragePathsPartialUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.StoragePathsRetrieveWithResponse]
func (client *Client) StoragePathsRetrieve(ctx context.Context, id int, params *api.StoragePathsRetrieveParams, reqEditors ...api.RequestEditorFn) (*api.StoragePathsRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.StoragePathsRetrieveWithResponse(ctx, id, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.StoragePathsTestWithBodyWithResponse]
func (client *Client) StoragePathsTestWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.StoragePathsTestResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.StoragePathsTestWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.StoragePathsTestWithFormdataBodyWithResponse]
func (client *Client) StoragePathsTestWithFormdataBody(ctx context.Context, body api.StoragePathsTestFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.StoragePathsTestResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.StoragePathsTestWithFormdataBodyWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.StoragePathsTestWithResponse]
func (client *Client) StoragePathsTest(ctx context.Context, body api.StoragePathsTestJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.StoragePathsTestResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.StoragePathsTestWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.StoragePathsUpdateWithBodyWithResponse]
func (client *Client) StoragePathsUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.StoragePathsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.StoragePathsUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.StoragePathsUpdateWithFormdataBodyWithResponse]
func (client *Client) StoragePathsUpdateWithFormdataBody(ctx context.Context, id int, body api.StoragePathsUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.StoragePathsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.StoragePathsUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.StoragePathsUpdateWithResponse]
func (client *Client) StoragePathsUpdate(ctx context.Context, id int, body api.StoragePathsUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.StoragePathsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.StoragePathsUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.TagsCreateWithBodyWithResponse]
func (client *Client) TagsCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.TagsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.TagsCreateWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.TagsCreateWithFormdataBodyWithResponse]
func (client *Client) TagsCreateWithFormdataBody(ctx context.Context, body api.TagsCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.TagsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.TagsCreateWithFormdataBodyWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.TagsCreateWithResponse]
func (client *Client) TagsCreate(ctx context.Context, body api.TagsCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.TagsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.TagsCreateWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.TagsDestroyWithResponse]
func (client *Client) TagsDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.TagsDestroyResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.TagsDestroyWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.TagsListWithResponse]
func (client *Client) TagsList(ctx context.Context, params *api.TagsListParams, reqEditors ...api.RequestEditorFn) (*api.TagsListResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.TagsListWithResponse(ctx, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.TagsPartialUpdateWithBodyWithResponse]
func (client *Client) TagsPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.TagsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.TagsPartialUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.TagsPartialUpdateWithFormdataBodyWithResponse]
func (client *Client) TagsPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.TagsPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.TagsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.TagsPartialUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.TagsPartialUpdateWithResponse]
func (client *Client) TagsPartialUpdate(ctx context.Context, id int, body api.TagsPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.TagsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.TagsPartialUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.TagsRetrieveWithResponse]
func (client *Client) TagsRetrieve(ctx context.Context, id int, params *api.TagsRetrieveParams, reqEditors ...api.RequestEditorFn) (*api.TagsRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.TagsRetrieveWithResponse(ctx, id, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.TagsUpdateWithBodyWithResponse]
func (client *Client) TagsUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.TagsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.TagsUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.TagsUpdateWithFormdataBodyWithResponse]
func (client *Client) TagsUpdateWithFormdataBody(ctx context.Context, id int, body api.TagsUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.TagsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.TagsUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.TagsUpdateWithResponse]
func (client *Client) TagsUpdate(ctx context.Context, id int, body api.TagsUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.TagsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.TagsUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.TasksActiveListWithResponse]
func (client *Client) TasksActiveList(ctx context.Context, params *api.TasksActiveListParams, reqEditors ...api.RequestEditorFn) (*api.TasksActiveListResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.TasksActiveListWithResponse(ctx, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.TasksListWithResponse]
func (client *Client) TasksList(ctx context.Context, params *api.TasksListParams, reqEditors ...api.RequestEditorFn) (*api.TasksListResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.TasksListWithResponse(ctx, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.TasksRetrieveWithResponse]
func (client *Client) TasksRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.TasksRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.TasksRetrieveWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.TasksStatusCountsRetrieveWithResponse]
func (client *Client) TasksStatusCountsRetrieve(ctx context.Context, reqEditors ...api.RequestEditorFn) (*api.TasksStatusCountsRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.TasksStatusCountsRetrieveWithResponse(ctx, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.TasksSummaryListWithResponse]
func (client *Client) TasksSummaryList(ctx context.Context, params *api.TasksSummaryListParams, reqEditors ...api.RequestEditorFn) (*api.TasksSummaryListResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.TasksSummaryListWithResponse(ctx, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.TokenCreateWithBodyWithResponse]
func (client *Client) TokenCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.TokenCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.TokenCreateWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.TokenCreateWithFormdataBodyWithResponse]
func (client *Client) TokenCreateWithFormdataBody(ctx context.Context, body api.TokenCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.TokenCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.TokenCreateWithFormdataBodyWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.TokenCreateWithResponse]
func (client *Client) TokenCreate(ctx context.Context, body api.TokenCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.TokenCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.TokenCreateWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.TrashCreateWithBodyWithResponse]
func (client *Client) TrashCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.TrashCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.TrashCreateWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.TrashCreateWithFormdataBodyWithResponse]
func (client *Client) TrashCreateWithFormdataBody(ctx context.Context, body api.TrashCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.TrashCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.TrashCreateWithFormdataBodyWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.TrashCreateWithResponse]
func (client *Client) TrashCreate(ctx context.Context, body api.TrashCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.TrashCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.TrashCreateWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.TrashListWithResponse]
func (client *Client) TrashList(ctx context.Context, params *api.TrashListParams, reqEditors ...api.RequestEditorFn) (*api.TrashListResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.TrashListWithResponse(ctx, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.UiSettingsCreateWithBodyWithResponse]
func (client *Client) UiSettingsCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.UiSettingsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.UiSettingsCreateWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.UiSettingsCreateWithFormdataBodyWithResponse]
func (client *Client) UiSettingsCreateWithFormdataBody(ctx context.Context, body api.UiSettingsCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.UiSettingsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.UiSettingsCreateWithFormdataBodyWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.UiSettingsCreateWithResponse]
func (client *Client) UiSettingsCreate(ctx context.Context, body api.UiSettingsCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.UiSettingsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.UiSettingsCreateWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.UiSettingsRetrieveWithResponse]
func (client *Client) UiSettingsRetrieve(ctx context.Context, reqEditors ...api.RequestEditorFn) (*api.UiSettingsRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.UiSettingsRetrieveWithResponse(ctx, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.UsersCreateWithBodyWithResponse]
func (client *Client) UsersCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.UsersCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.UsersCreateWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.UsersCreateWithFormdataBodyWithResponse]
func (client *Client) UsersCreateWithFormdataBody(ctx context.Context, body api.UsersCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.UsersCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.UsersCreateWithFormdataBodyWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.UsersCreateWithResponse]
func (client *Client) UsersCreate(ctx context.Context, body api.UsersCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.UsersCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.UsersCreateWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.UsersDeactivateTotpCreateWithResponse]
func (client *Client) UsersDeactivateTotpCreate(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.UsersDeactivateTotpCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.UsersDeactivateTotpCreateWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.UsersDestroyWithResponse]
func (client *Client) UsersDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.UsersDestroyResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.UsersDestroyWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.UsersListWithResponse]
func (client *Client) UsersList(ctx context.Context, params *api.UsersListParams, reqEditors ...api.RequestEditorFn) (*api.UsersListResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.UsersListWithResponse(ctx, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.UsersPartialUpdateWithBodyWithResponse]
func (client *Client) UsersPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.UsersPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.UsersPartialUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.UsersPartialUpdateWithFormdataBodyWithResponse]
func (client *Client) UsersPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.UsersPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.UsersPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.UsersPartialUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.UsersPartialUpdateWithResponse]
func (client *Client) UsersPartialUpdate(ctx context.Context, id int, body api.UsersPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.UsersPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.UsersPartialUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.UsersRetrieveWithResponse]
func (client *Client) UsersRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.UsersRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.UsersRetrieveWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.UsersUpdateWithBodyWithResponse]
func (client *Client) UsersUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.UsersUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.UsersUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.UsersUpdateWithFormdataBodyWithResponse]
func (client *Client) UsersUpdateWithFormdataBody(ctx context.Context, id int, body api.UsersUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.UsersUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.UsersUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.UsersUpdateWithResponse]
func (client *Client) UsersUpdate(ctx context.Context, id int, body api.UsersUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.UsersUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.UsersUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowActionsCreateWithBodyWithResponse]
func (client *Client) WorkflowActionsCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.WorkflowActionsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowActionsCreateWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowActionsCreateWithFormdataBodyWithResponse]
func (client *Client) WorkflowActionsCreateWithFormdataBody(ctx context.Context, body api.WorkflowActionsCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowActionsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowActionsCreateWithFormdataBodyWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowActionsCreateWithResponse]
func (client *Client) WorkflowActionsCreate(ctx context.Context, body api.WorkflowActionsCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowActionsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowActionsCreateWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowActionsDestroyWithResponse]
func (client *Client) WorkflowActionsDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.WorkflowActionsDestroyResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowActionsDestroyWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowActionsListWithResponse]
func (client *Client) WorkflowActionsList(ctx context.Context, params *api.WorkflowActionsListParams, reqEditors ...api.RequestEditorFn) (*api.WorkflowActionsListResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowActionsListWithResponse(ctx, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowActionsPartialUpdateWithBodyWithResponse]
func (client *Client) WorkflowActionsPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.WorkflowActionsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowActionsPartialUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowActionsPartialUpdateWithFormdataBodyWithResponse]
func (client *Client) WorkflowActionsPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.WorkflowActionsPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowActionsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowActionsPartialUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowActionsPartialUpdateWithResponse]
func (client *Client) WorkflowActionsPartialUpdate(ctx context.Context, id int, body api.WorkflowActionsPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowActionsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowActionsPartialUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowActionsRetrieveWithResponse]
func (client *Client) WorkflowActionsRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.WorkflowActionsRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowActionsRetrieveWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowActionsUpdateWithBodyWithResponse]
func (client *Client) WorkflowActionsUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.WorkflowActionsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowActionsUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowActionsUpdateWithFormdataBodyWithResponse]
func (client *Client) WorkflowActionsUpdateWithFormdataBody(ctx context.Context, id int, body api.WorkflowActionsUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowActionsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowActionsUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowActionsUpdateWithResponse]
func (client *Client) WorkflowActionsUpdate(ctx context.Context, id int, body api.WorkflowActionsUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowActionsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowActionsUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowTriggersCreateWithBodyWithResponse]
func (client *Client) WorkflowTriggersCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.WorkflowTriggersCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowTriggersCreateWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowTriggersCreateWithFormdataBodyWithResponse]
func (client *Client) WorkflowTriggersCreateWithFormdataBody(ctx context.Context, body api.WorkflowTriggersCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowTriggersCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowTriggersCreateWithFormdataBodyWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowTriggersCreateWithResponse]
func (client *Client) WorkflowTriggersCreate(ctx context.Context, body api.WorkflowTriggersCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowTriggersCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowTriggersCreateWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowTriggersDestroyWithResponse]
func (client *Client) WorkflowTriggersDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.WorkflowTriggersDestroyResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowTriggersDestroyWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowTriggersListWithResponse]
func (client *Client) WorkflowTriggersList(ctx context.Context, params *api.WorkflowTriggersListParams, reqEditors ...api.RequestEditorFn) (*api.WorkflowTriggersListResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowTriggersListWithResponse(ctx, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowTriggersPartialUpdateWithBodyWithResponse]
func (client *Client) WorkflowTriggersPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.WorkflowTriggersPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowTriggersPartialUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowTriggersPartialUpdateWithFormdataBodyWithResponse]
func (client *Client) WorkflowTriggersPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.WorkflowTriggersPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowTriggersPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowTriggersPartialUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowTriggersPartialUpdateWithResponse]
func (client *Client) WorkflowTriggersPartialUpdate(ctx context.Context, id int, body api.WorkflowTriggersPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowTriggersPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowTriggersPartialUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowTriggersRetrieveWithResponse]
func (client *Client) WorkflowTriggersRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.WorkflowTriggersRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowTriggersRetrieveWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowTriggersUpdateWithBodyWithResponse]
func (client *Client) WorkflowTriggersUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.WorkflowTriggersUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowTriggersUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowTriggersUpdateWithFormdataBodyWithResponse]
func (client *Client) WorkflowTriggersUpdateWithFormdataBody(ctx context.Context, id int, body api.WorkflowTriggersUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowTriggersUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowTriggersUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowTriggersUpdateWithResponse]
func (client *Client) WorkflowTriggersUpdate(ctx context.Context, id int, body api.WorkflowTriggersUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowTriggersUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowTriggersUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowsCreateWithBodyWithResponse]
func (client *Client) WorkflowsCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.WorkflowsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowsCreateWithBodyWithResponse(ctx, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowsCreateWithFormdataBodyWithResponse]
func (client *Client) WorkflowsCreateWithFormdataBody(ctx context.Context, body api.WorkflowsCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowsCreateWithFormdataBodyWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowsCreateWithResponse]
func (client *Client) WorkflowsCreate(ctx context.Context, body api.WorkflowsCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowsCreateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowsCreateWithResponse(ctx, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowsDestroyWithResponse]
func (client *Client) WorkflowsDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.WorkflowsDestroyResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowsDestroyWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowsListWithResponse]
func (client *Client) WorkflowsList(ctx context.Context, params *api.WorkflowsListParams, reqEditors ...api.RequestEditorFn) (*api.WorkflowsListResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowsListWithResponse(ctx, params, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowsPartialUpdateWithBodyWithResponse]
func (client *Client) WorkflowsPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.WorkflowsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowsPartialUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowsPartialUpdateWithFormdataBodyWithResponse]
func (client *Client) WorkflowsPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.WorkflowsPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowsPartialUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowsPartialUpdateWithResponse]
func (client *Client) WorkflowsPartialUpdate(ctx context.Context, id int, body api.WorkflowsPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowsPartialUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowsPartialUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowsRetrieveWithResponse]
func (client *Client) WorkflowsRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.WorkflowsRetrieveResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowsRetrieveWithResponse(ctx, id, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowsUpdateWithBodyWithResponse]
func (client *Client) WorkflowsUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.WorkflowsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowsUpdateWithBodyWithResponse(ctx, id, contentType, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowsUpdateWithFormdataBodyWithResponse]
func (client *Client) WorkflowsUpdateWithFormdataBody(ctx context.Context, id int, body api.WorkflowsUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowsUpdateWithFormdataBodyWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

// See [api.ClientWithResponsesInterface.WorkflowsUpdateWithResponse]
func (client *Client) WorkflowsUpdate(ctx context.Context, id int, body api.WorkflowsUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowsUpdateResponse, error) {
	retry := true
	for {
		response, err := client.apiClient.WorkflowsUpdateWithResponse(ctx, id, body, reqEditors...)
		if err != nil {
			return nil, client.wrapSystemError(err)
		}
		retry, err = client.checkAPIResponse(response.HTTPResponse, response)
		if retry {
			retry = false
			continue
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
}

func (client *Client) prepareRequest() api.RequestEditorFn {
	return func(ctx context.Context, req *http.Request) error {
		for _, requestEditor := range client.requestEditors {
			err := requestEditor(ctx, req)
			if err != nil {
				return err
			}
		}
		return nil
	}
}

func (client *Client) operationID() string {
	pc, _, _, _ := runtime.Caller(3)
	caller := runtime.FuncForPC(pc)
	callerName := caller.Name()
	return callerName[strings.LastIndex(callerName, ".")+1:]
}

func (client *Client) wrapSystemError(err error) error {
	return fmt.Errorf("%w %s (cause: %w)", ErrClientFailure, client.operationID(), err)
}

func (client *Client) checkAPIResponse(httpResponse *http.Response, apiResponse any) (bool, error) {
	if client.checkAPIResponseHandler != nil {
		return client.checkAPIResponseHandler(httpResponse, apiResponse)
	}
	if 200 <= httpResponse.StatusCode && httpResponse.StatusCode < 300 {
		return false, nil
	}
	return false, fmt.Errorf("%w %s (status: %s)", ErrAPIFailure, client.operationID(), httpResponse.Status)
}

// ClientInterface defines the API interface implemented by Client.
type ClientInterface interface {
	// See [api.ClientWithResponsesInterface.AcknowledgeTasksWithBodyWithResponse]
	AcknowledgeTasksWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.AcknowledgeTasksResponse, error)
	// See [api.ClientWithResponsesInterface.AcknowledgeTasksWithFormdataBodyWithResponse]
	AcknowledgeTasksWithFormdataBody(ctx context.Context, body api.AcknowledgeTasksFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.AcknowledgeTasksResponse, error)
	// See [api.ClientWithResponsesInterface.AcknowledgeTasksWithResponse]
	AcknowledgeTasks(ctx context.Context, body api.AcknowledgeTasksJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.AcknowledgeTasksResponse, error)
	// See [api.ClientWithResponsesInterface.BulkDownloadWithBodyWithResponse]
	BulkDownloadWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.BulkDownloadResponse, error)
	// See [api.ClientWithResponsesInterface.BulkDownloadWithResponse]
	BulkDownload(ctx context.Context, body api.BulkDownloadJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.BulkDownloadResponse, error)
	// See [api.ClientWithResponsesInterface.BulkEditObjectsWithBodyWithResponse]
	BulkEditObjectsWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.BulkEditObjectsResponse, error)
	// See [api.ClientWithResponsesInterface.BulkEditObjectsWithResponse]
	BulkEditObjects(ctx context.Context, body api.BulkEditObjectsJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.BulkEditObjectsResponse, error)
	// See [api.ClientWithResponsesInterface.BulkEditWithBodyWithResponse]
	BulkEditWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.BulkEditResponse, error)
	// See [api.ClientWithResponsesInterface.BulkEditWithResponse]
	BulkEdit(ctx context.Context, body api.BulkEditJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.BulkEditResponse, error)
	// See [api.ClientWithResponsesInterface.ConfigDestroyWithResponse]
	ConfigDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.ConfigDestroyResponse, error)
	// See [api.ClientWithResponsesInterface.ConfigListWithResponse]
	ConfigList(ctx context.Context, reqEditors ...api.RequestEditorFn) (*api.ConfigListResponse, error)
	// See [api.ClientWithResponsesInterface.ConfigPartialUpdateWithBodyWithResponse]
	ConfigPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.ConfigPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.ConfigPartialUpdateWithFormdataBodyWithResponse]
	ConfigPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.ConfigPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.ConfigPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.ConfigPartialUpdateWithResponse]
	ConfigPartialUpdate(ctx context.Context, id int, body api.ConfigPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.ConfigPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.ConfigRetrieveWithResponse]
	ConfigRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.ConfigRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.ConfigUpdateWithBodyWithResponse]
	ConfigUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.ConfigUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.ConfigUpdateWithFormdataBodyWithResponse]
	ConfigUpdateWithFormdataBody(ctx context.Context, id int, body api.ConfigUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.ConfigUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.ConfigUpdateWithResponse]
	ConfigUpdate(ctx context.Context, id int, body api.ConfigUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.ConfigUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.CorrespondentsCreateWithBodyWithResponse]
	CorrespondentsCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.CorrespondentsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.CorrespondentsCreateWithFormdataBodyWithResponse]
	CorrespondentsCreateWithFormdataBody(ctx context.Context, body api.CorrespondentsCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.CorrespondentsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.CorrespondentsCreateWithResponse]
	CorrespondentsCreate(ctx context.Context, body api.CorrespondentsCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.CorrespondentsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.CorrespondentsDestroyWithResponse]
	CorrespondentsDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.CorrespondentsDestroyResponse, error)
	// See [api.ClientWithResponsesInterface.CorrespondentsListWithResponse]
	CorrespondentsList(ctx context.Context, params *api.CorrespondentsListParams, reqEditors ...api.RequestEditorFn) (*api.CorrespondentsListResponse, error)
	// See [api.ClientWithResponsesInterface.CorrespondentsPartialUpdateWithBodyWithResponse]
	CorrespondentsPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.CorrespondentsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.CorrespondentsPartialUpdateWithFormdataBodyWithResponse]
	CorrespondentsPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.CorrespondentsPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.CorrespondentsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.CorrespondentsPartialUpdateWithResponse]
	CorrespondentsPartialUpdate(ctx context.Context, id int, body api.CorrespondentsPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.CorrespondentsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.CorrespondentsRetrieveWithResponse]
	CorrespondentsRetrieve(ctx context.Context, id int, params *api.CorrespondentsRetrieveParams, reqEditors ...api.RequestEditorFn) (*api.CorrespondentsRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.CorrespondentsUpdateWithBodyWithResponse]
	CorrespondentsUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.CorrespondentsUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.CorrespondentsUpdateWithFormdataBodyWithResponse]
	CorrespondentsUpdateWithFormdataBody(ctx context.Context, id int, body api.CorrespondentsUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.CorrespondentsUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.CorrespondentsUpdateWithResponse]
	CorrespondentsUpdate(ctx context.Context, id int, body api.CorrespondentsUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.CorrespondentsUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.CustomFieldsCreateWithBodyWithResponse]
	CustomFieldsCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.CustomFieldsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.CustomFieldsCreateWithFormdataBodyWithResponse]
	CustomFieldsCreateWithFormdataBody(ctx context.Context, body api.CustomFieldsCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.CustomFieldsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.CustomFieldsCreateWithResponse]
	CustomFieldsCreate(ctx context.Context, body api.CustomFieldsCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.CustomFieldsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.CustomFieldsDestroyWithResponse]
	CustomFieldsDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.CustomFieldsDestroyResponse, error)
	// See [api.ClientWithResponsesInterface.CustomFieldsListWithResponse]
	CustomFieldsList(ctx context.Context, params *api.CustomFieldsListParams, reqEditors ...api.RequestEditorFn) (*api.CustomFieldsListResponse, error)
	// See [api.ClientWithResponsesInterface.CustomFieldsPartialUpdateWithBodyWithResponse]
	CustomFieldsPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.CustomFieldsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.CustomFieldsPartialUpdateWithFormdataBodyWithResponse]
	CustomFieldsPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.CustomFieldsPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.CustomFieldsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.CustomFieldsPartialUpdateWithResponse]
	CustomFieldsPartialUpdate(ctx context.Context, id int, body api.CustomFieldsPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.CustomFieldsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.CustomFieldsRetrieveWithResponse]
	CustomFieldsRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.CustomFieldsRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.CustomFieldsUpdateWithBodyWithResponse]
	CustomFieldsUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.CustomFieldsUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.CustomFieldsUpdateWithFormdataBodyWithResponse]
	CustomFieldsUpdateWithFormdataBody(ctx context.Context, id int, body api.CustomFieldsUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.CustomFieldsUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.CustomFieldsUpdateWithResponse]
	CustomFieldsUpdate(ctx context.Context, id int, body api.CustomFieldsUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.CustomFieldsUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentShareLinksWithResponse]
	DocumentShareLinks(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.DocumentShareLinksResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentTypesCreateWithBodyWithResponse]
	DocumentTypesCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentTypesCreateResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentTypesCreateWithFormdataBodyWithResponse]
	DocumentTypesCreateWithFormdataBody(ctx context.Context, body api.DocumentTypesCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentTypesCreateResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentTypesCreateWithResponse]
	DocumentTypesCreate(ctx context.Context, body api.DocumentTypesCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentTypesCreateResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentTypesDestroyWithResponse]
	DocumentTypesDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.DocumentTypesDestroyResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentTypesListWithResponse]
	DocumentTypesList(ctx context.Context, params *api.DocumentTypesListParams, reqEditors ...api.RequestEditorFn) (*api.DocumentTypesListResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentTypesPartialUpdateWithBodyWithResponse]
	DocumentTypesPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentTypesPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentTypesPartialUpdateWithFormdataBodyWithResponse]
	DocumentTypesPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.DocumentTypesPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentTypesPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentTypesPartialUpdateWithResponse]
	DocumentTypesPartialUpdate(ctx context.Context, id int, body api.DocumentTypesPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentTypesPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentTypesRetrieveWithResponse]
	DocumentTypesRetrieve(ctx context.Context, id int, params *api.DocumentTypesRetrieveParams, reqEditors ...api.RequestEditorFn) (*api.DocumentTypesRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentTypesUpdateWithBodyWithResponse]
	DocumentTypesUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentTypesUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentTypesUpdateWithFormdataBodyWithResponse]
	DocumentTypesUpdateWithFormdataBody(ctx context.Context, id int, body api.DocumentTypesUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentTypesUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentTypesUpdateWithResponse]
	DocumentTypesUpdate(ctx context.Context, id int, body api.DocumentTypesUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentTypesUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsAiSuggestionsRetrieveWithResponse]
	DocumentsAiSuggestionsRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.DocumentsAiSuggestionsRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsChatCreateWithBodyWithResponse]
	DocumentsChatCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsChatCreateResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsChatCreateWithFormdataBodyWithResponse]
	DocumentsChatCreateWithFormdataBody(ctx context.Context, body api.DocumentsChatCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsChatCreateResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsChatCreateWithResponse]
	DocumentsChatCreate(ctx context.Context, body api.DocumentsChatCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsChatCreateResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsDeleteVersionWithResponse]
	DocumentsDeleteVersion(ctx context.Context, id int, versionId int, reqEditors ...api.RequestEditorFn) (*api.DocumentsDeleteVersionResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsDeleteWithBodyWithResponse]
	DocumentsDeleteWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsDeleteResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsDeleteWithResponse]
	DocumentsDelete(ctx context.Context, body api.DocumentsDeleteJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsDeleteResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsDestroyWithResponse]
	DocumentsDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.DocumentsDestroyResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsDownloadRetrieveWithResponse]
	DocumentsDownloadRetrieve(ctx context.Context, id int, params *api.DocumentsDownloadRetrieveParams, reqEditors ...api.RequestEditorFn) (*api.DocumentsDownloadRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsEditPdfWithBodyWithResponse]
	DocumentsEditPdfWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsEditPdfResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsEditPdfWithResponse]
	DocumentsEditPdf(ctx context.Context, body api.DocumentsEditPdfJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsEditPdfResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsEmailDocumentWithBodyWithResponse]
	DocumentsEmailDocumentWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsEmailDocumentResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsEmailDocumentWithFormdataBodyWithResponse]
	DocumentsEmailDocumentWithFormdataBody(ctx context.Context, id int, body api.DocumentsEmailDocumentFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsEmailDocumentResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsEmailDocumentWithResponse]
	DocumentsEmailDocument(ctx context.Context, id int, body api.DocumentsEmailDocumentJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsEmailDocumentResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsHistoryListWithResponse]
	DocumentsHistoryList(ctx context.Context, id int, params *api.DocumentsHistoryListParams, reqEditors ...api.RequestEditorFn) (*api.DocumentsHistoryListResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsListWithResponse]
	DocumentsList(ctx context.Context, params *api.DocumentsListParams, reqEditors ...api.RequestEditorFn) (*api.DocumentsListResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsMergeAsVersionsWithBodyWithResponse]
	DocumentsMergeAsVersionsWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsMergeAsVersionsResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsMergeAsVersionsWithResponse]
	DocumentsMergeAsVersions(ctx context.Context, body api.DocumentsMergeAsVersionsJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsMergeAsVersionsResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsMergeWithBodyWithResponse]
	DocumentsMergeWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsMergeResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsMergeWithResponse]
	DocumentsMerge(ctx context.Context, body api.DocumentsMergeJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsMergeResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsMetadataRetrieveWithResponse]
	DocumentsMetadataRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.DocumentsMetadataRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsNextAsnRetrieveWithResponse]
	DocumentsNextAsnRetrieve(ctx context.Context, reqEditors ...api.RequestEditorFn) (*api.DocumentsNextAsnRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsNotesCreateWithBodyWithResponse]
	DocumentsNotesCreateWithBody(ctx context.Context, id int, params *api.DocumentsNotesCreateParams, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsNotesCreateResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsNotesCreateWithFormdataBodyWithResponse]
	DocumentsNotesCreateWithFormdataBody(ctx context.Context, id int, params *api.DocumentsNotesCreateParams, body api.DocumentsNotesCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsNotesCreateResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsNotesCreateWithResponse]
	DocumentsNotesCreate(ctx context.Context, id int, params *api.DocumentsNotesCreateParams, body api.DocumentsNotesCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsNotesCreateResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsNotesDestroyWithResponse]
	DocumentsNotesDestroy(ctx context.Context, id int, params *api.DocumentsNotesDestroyParams, reqEditors ...api.RequestEditorFn) (*api.DocumentsNotesDestroyResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsNotesListWithResponse]
	DocumentsNotesList(ctx context.Context, id int, params *api.DocumentsNotesListParams, reqEditors ...api.RequestEditorFn) (*api.DocumentsNotesListResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsPartialUpdateWithBodyWithResponse]
	DocumentsPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsPartialUpdateWithFormdataBodyWithResponse]
	DocumentsPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.DocumentsPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsPartialUpdateWithResponse]
	DocumentsPartialUpdate(ctx context.Context, id int, body api.DocumentsPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsPostDocumentCreateWithBodyWithResponse]
	DocumentsPostDocumentCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsPostDocumentCreateResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsPreviewRetrieveWithResponse]
	DocumentsPreviewRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.DocumentsPreviewRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsRemovePasswordWithBodyWithResponse]
	DocumentsRemovePasswordWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsRemovePasswordResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsRemovePasswordWithResponse]
	DocumentsRemovePassword(ctx context.Context, body api.DocumentsRemovePasswordJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsRemovePasswordResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsReprocessWithBodyWithResponse]
	DocumentsReprocessWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsReprocessResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsReprocessWithResponse]
	DocumentsReprocess(ctx context.Context, body api.DocumentsReprocessJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsReprocessResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsRetrieveWithResponse]
	DocumentsRetrieve(ctx context.Context, id int, params *api.DocumentsRetrieveParams, reqEditors ...api.RequestEditorFn) (*api.DocumentsRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsRootWithResponse]
	DocumentsRoot(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.DocumentsRootResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsRotateWithBodyWithResponse]
	DocumentsRotateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsRotateResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsRotateWithResponse]
	DocumentsRotate(ctx context.Context, body api.DocumentsRotateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsRotateResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsRunZoneOcrBulkWithBodyWithResponse]
	DocumentsRunZoneOcrBulkWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsRunZoneOcrBulkResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsRunZoneOcrBulkWithResponse]
	DocumentsRunZoneOcrBulk(ctx context.Context, body api.DocumentsRunZoneOcrBulkJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsRunZoneOcrBulkResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsRunZoneOcrWithBodyWithResponse]
	DocumentsRunZoneOcrWithBody(ctx context.Context, id int, params *api.DocumentsRunZoneOcrParams, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsRunZoneOcrResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsRunZoneOcrWithFormdataBodyWithResponse]
	DocumentsRunZoneOcrWithFormdataBody(ctx context.Context, id int, params *api.DocumentsRunZoneOcrParams, body api.DocumentsRunZoneOcrFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsRunZoneOcrResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsRunZoneOcrWithResponse]
	DocumentsRunZoneOcr(ctx context.Context, id int, params *api.DocumentsRunZoneOcrParams, body api.DocumentsRunZoneOcrJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsRunZoneOcrResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsSelectionDataCreateWithBodyWithResponse]
	DocumentsSelectionDataCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsSelectionDataCreateResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsSelectionDataCreateWithResponse]
	DocumentsSelectionDataCreate(ctx context.Context, body api.DocumentsSelectionDataCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsSelectionDataCreateResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsSuggestionsRetrieveWithResponse]
	DocumentsSuggestionsRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.DocumentsSuggestionsRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsThumbRetrieveWithResponse]
	DocumentsThumbRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.DocumentsThumbRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsUpdateVersionLabelWithBodyWithResponse]
	DocumentsUpdateVersionLabelWithBody(ctx context.Context, id int, versionId int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsUpdateVersionLabelResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsUpdateVersionLabelWithFormdataBodyWithResponse]
	DocumentsUpdateVersionLabelWithFormdataBody(ctx context.Context, id int, versionId int, body api.DocumentsUpdateVersionLabelFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsUpdateVersionLabelResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsUpdateVersionLabelWithResponse]
	DocumentsUpdateVersionLabel(ctx context.Context, id int, versionId int, body api.DocumentsUpdateVersionLabelJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsUpdateVersionLabelResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsUpdateVersionWithBodyWithResponse]
	DocumentsUpdateVersionWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsUpdateVersionResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsUpdateWithBodyWithResponse]
	DocumentsUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.DocumentsUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsUpdateWithFormdataBodyWithResponse]
	DocumentsUpdateWithFormdataBody(ctx context.Context, id int, body api.DocumentsUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.DocumentsUpdateWithResponse]
	DocumentsUpdate(ctx context.Context, id int, body api.DocumentsUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.DocumentsUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.EmailDocumentsWithBodyWithResponse]
	EmailDocumentsWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.EmailDocumentsResponse2, error)
	// See [api.ClientWithResponsesInterface.EmailDocumentsWithFormdataBodyWithResponse]
	EmailDocumentsWithFormdataBody(ctx context.Context, body api.EmailDocumentsFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.EmailDocumentsResponse2, error)
	// See [api.ClientWithResponsesInterface.EmailDocumentsWithResponse]
	EmailDocuments(ctx context.Context, body api.EmailDocumentsJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.EmailDocumentsResponse2, error)
	// See [api.ClientWithResponsesInterface.GroupsCreateWithBodyWithResponse]
	GroupsCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.GroupsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.GroupsCreateWithFormdataBodyWithResponse]
	GroupsCreateWithFormdataBody(ctx context.Context, body api.GroupsCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.GroupsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.GroupsCreateWithResponse]
	GroupsCreate(ctx context.Context, body api.GroupsCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.GroupsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.GroupsDestroyWithResponse]
	GroupsDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.GroupsDestroyResponse, error)
	// See [api.ClientWithResponsesInterface.GroupsListWithResponse]
	GroupsList(ctx context.Context, params *api.GroupsListParams, reqEditors ...api.RequestEditorFn) (*api.GroupsListResponse, error)
	// See [api.ClientWithResponsesInterface.GroupsPartialUpdateWithBodyWithResponse]
	GroupsPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.GroupsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.GroupsPartialUpdateWithFormdataBodyWithResponse]
	GroupsPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.GroupsPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.GroupsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.GroupsPartialUpdateWithResponse]
	GroupsPartialUpdate(ctx context.Context, id int, body api.GroupsPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.GroupsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.GroupsRetrieveWithResponse]
	GroupsRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.GroupsRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.GroupsUpdateWithBodyWithResponse]
	GroupsUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.GroupsUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.GroupsUpdateWithFormdataBodyWithResponse]
	GroupsUpdateWithFormdataBody(ctx context.Context, id int, body api.GroupsUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.GroupsUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.GroupsUpdateWithResponse]
	GroupsUpdate(ctx context.Context, id int, body api.GroupsUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.GroupsUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.LogsListWithResponse]
	LogsList(ctx context.Context, reqEditors ...api.RequestEditorFn) (*api.LogsListResponse, error)
	// See [api.ClientWithResponsesInterface.MailAccountProcessWithBodyWithResponse]
	MailAccountProcessWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.MailAccountProcessResponse2, error)
	// See [api.ClientWithResponsesInterface.MailAccountProcessWithFormdataBodyWithResponse]
	MailAccountProcessWithFormdataBody(ctx context.Context, id int, body api.MailAccountProcessFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailAccountProcessResponse2, error)
	// See [api.ClientWithResponsesInterface.MailAccountProcessWithResponse]
	MailAccountProcess(ctx context.Context, id int, body api.MailAccountProcessJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailAccountProcessResponse2, error)
	// See [api.ClientWithResponsesInterface.MailAccountTestWithBodyWithResponse]
	MailAccountTestWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.MailAccountTestResponse2, error)
	// See [api.ClientWithResponsesInterface.MailAccountTestWithFormdataBodyWithResponse]
	MailAccountTestWithFormdataBody(ctx context.Context, body api.MailAccountTestFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailAccountTestResponse2, error)
	// See [api.ClientWithResponsesInterface.MailAccountTestWithResponse]
	MailAccountTest(ctx context.Context, body api.MailAccountTestJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailAccountTestResponse2, error)
	// See [api.ClientWithResponsesInterface.MailAccountsCreateWithBodyWithResponse]
	MailAccountsCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.MailAccountsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.MailAccountsCreateWithFormdataBodyWithResponse]
	MailAccountsCreateWithFormdataBody(ctx context.Context, body api.MailAccountsCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailAccountsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.MailAccountsCreateWithResponse]
	MailAccountsCreate(ctx context.Context, body api.MailAccountsCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailAccountsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.MailAccountsDestroyWithResponse]
	MailAccountsDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.MailAccountsDestroyResponse, error)
	// See [api.ClientWithResponsesInterface.MailAccountsListWithResponse]
	MailAccountsList(ctx context.Context, params *api.MailAccountsListParams, reqEditors ...api.RequestEditorFn) (*api.MailAccountsListResponse, error)
	// See [api.ClientWithResponsesInterface.MailAccountsPartialUpdateWithBodyWithResponse]
	MailAccountsPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.MailAccountsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.MailAccountsPartialUpdateWithFormdataBodyWithResponse]
	MailAccountsPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.MailAccountsPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailAccountsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.MailAccountsPartialUpdateWithResponse]
	MailAccountsPartialUpdate(ctx context.Context, id int, body api.MailAccountsPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailAccountsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.MailAccountsRetrieveWithResponse]
	MailAccountsRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.MailAccountsRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.MailAccountsUpdateWithBodyWithResponse]
	MailAccountsUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.MailAccountsUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.MailAccountsUpdateWithFormdataBodyWithResponse]
	MailAccountsUpdateWithFormdataBody(ctx context.Context, id int, body api.MailAccountsUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailAccountsUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.MailAccountsUpdateWithResponse]
	MailAccountsUpdate(ctx context.Context, id int, body api.MailAccountsUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailAccountsUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.MailRulesCreateWithBodyWithResponse]
	MailRulesCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.MailRulesCreateResponse, error)
	// See [api.ClientWithResponsesInterface.MailRulesCreateWithFormdataBodyWithResponse]
	MailRulesCreateWithFormdataBody(ctx context.Context, body api.MailRulesCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailRulesCreateResponse, error)
	// See [api.ClientWithResponsesInterface.MailRulesCreateWithResponse]
	MailRulesCreate(ctx context.Context, body api.MailRulesCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailRulesCreateResponse, error)
	// See [api.ClientWithResponsesInterface.MailRulesDestroyWithResponse]
	MailRulesDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.MailRulesDestroyResponse, error)
	// See [api.ClientWithResponsesInterface.MailRulesListWithResponse]
	MailRulesList(ctx context.Context, params *api.MailRulesListParams, reqEditors ...api.RequestEditorFn) (*api.MailRulesListResponse, error)
	// See [api.ClientWithResponsesInterface.MailRulesPartialUpdateWithBodyWithResponse]
	MailRulesPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.MailRulesPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.MailRulesPartialUpdateWithFormdataBodyWithResponse]
	MailRulesPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.MailRulesPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailRulesPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.MailRulesPartialUpdateWithResponse]
	MailRulesPartialUpdate(ctx context.Context, id int, body api.MailRulesPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailRulesPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.MailRulesRetrieveWithResponse]
	MailRulesRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.MailRulesRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.MailRulesUpdateWithBodyWithResponse]
	MailRulesUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.MailRulesUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.MailRulesUpdateWithFormdataBodyWithResponse]
	MailRulesUpdateWithFormdataBody(ctx context.Context, id int, body api.MailRulesUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailRulesUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.MailRulesUpdateWithResponse]
	MailRulesUpdate(ctx context.Context, id int, body api.MailRulesUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.MailRulesUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.OauthCallbackRetrieveWithResponse]
	OauthCallbackRetrieve(ctx context.Context, params *api.OauthCallbackRetrieveParams, reqEditors ...api.RequestEditorFn) (*api.OauthCallbackRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.OcrTemplatesCreateWithBodyWithResponse]
	OcrTemplatesCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesCreateResponse, error)
	// See [api.ClientWithResponsesInterface.OcrTemplatesCreateWithFormdataBodyWithResponse]
	OcrTemplatesCreateWithFormdataBody(ctx context.Context, body api.OcrTemplatesCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesCreateResponse, error)
	// See [api.ClientWithResponsesInterface.OcrTemplatesCreateWithResponse]
	OcrTemplatesCreate(ctx context.Context, body api.OcrTemplatesCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesCreateResponse, error)
	// See [api.ClientWithResponsesInterface.OcrTemplatesDestroyWithResponse]
	OcrTemplatesDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesDestroyResponse, error)
	// See [api.ClientWithResponsesInterface.OcrTemplatesDocumentPageImageRetrieveWithResponse]
	OcrTemplatesDocumentPageImageRetrieve(ctx context.Context, docId int, page int, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesDocumentPageImageRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.OcrTemplatesListWithResponse]
	OcrTemplatesList(ctx context.Context, params *api.OcrTemplatesListParams, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesListResponse, error)
	// See [api.ClientWithResponsesInterface.OcrTemplatesPartialUpdateWithBodyWithResponse]
	OcrTemplatesPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.OcrTemplatesPartialUpdateWithFormdataBodyWithResponse]
	OcrTemplatesPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.OcrTemplatesPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.OcrTemplatesPartialUpdateWithResponse]
	OcrTemplatesPartialUpdate(ctx context.Context, id int, body api.OcrTemplatesPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.OcrTemplatesRetrieveWithResponse]
	OcrTemplatesRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.OcrTemplatesTestZoneCreateWithBodyWithResponse]
	OcrTemplatesTestZoneCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesTestZoneCreateResponse, error)
	// See [api.ClientWithResponsesInterface.OcrTemplatesTestZoneCreateWithFormdataBodyWithResponse]
	OcrTemplatesTestZoneCreateWithFormdataBody(ctx context.Context, body api.OcrTemplatesTestZoneCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesTestZoneCreateResponse, error)
	// See [api.ClientWithResponsesInterface.OcrTemplatesTestZoneCreateWithResponse]
	OcrTemplatesTestZoneCreate(ctx context.Context, body api.OcrTemplatesTestZoneCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesTestZoneCreateResponse, error)
	// See [api.ClientWithResponsesInterface.OcrTemplatesUpdateWithBodyWithResponse]
	OcrTemplatesUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.OcrTemplatesUpdateWithFormdataBodyWithResponse]
	OcrTemplatesUpdateWithFormdataBody(ctx context.Context, id int, body api.OcrTemplatesUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.OcrTemplatesUpdateWithResponse]
	OcrTemplatesUpdate(ctx context.Context, id int, body api.OcrTemplatesUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.OcrTemplatesUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.ProcessedMailBulkDeleteWithBodyWithResponse]
	ProcessedMailBulkDeleteWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.ProcessedMailBulkDeleteResponse, error)
	// See [api.ClientWithResponsesInterface.ProcessedMailBulkDeleteWithFormdataBodyWithResponse]
	ProcessedMailBulkDeleteWithFormdataBody(ctx context.Context, body api.ProcessedMailBulkDeleteFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.ProcessedMailBulkDeleteResponse, error)
	// See [api.ClientWithResponsesInterface.ProcessedMailBulkDeleteWithResponse]
	ProcessedMailBulkDelete(ctx context.Context, body api.ProcessedMailBulkDeleteJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.ProcessedMailBulkDeleteResponse, error)
	// See [api.ClientWithResponsesInterface.ProcessedMailListWithResponse]
	ProcessedMailList(ctx context.Context, params *api.ProcessedMailListParams, reqEditors ...api.RequestEditorFn) (*api.ProcessedMailListResponse, error)
	// See [api.ClientWithResponsesInterface.ProcessedMailRetrieveWithResponse]
	ProcessedMailRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.ProcessedMailRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.ProfileDisconnectSocialAccountCreateWithBodyWithResponse]
	ProfileDisconnectSocialAccountCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.ProfileDisconnectSocialAccountCreateResponse, error)
	// See [api.ClientWithResponsesInterface.ProfileDisconnectSocialAccountCreateWithResponse]
	ProfileDisconnectSocialAccountCreate(ctx context.Context, body api.ProfileDisconnectSocialAccountCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.ProfileDisconnectSocialAccountCreateResponse, error)
	// See [api.ClientWithResponsesInterface.ProfileGenerateAuthTokenCreateWithResponse]
	ProfileGenerateAuthTokenCreate(ctx context.Context, reqEditors ...api.RequestEditorFn) (*api.ProfileGenerateAuthTokenCreateResponse, error)
	// See [api.ClientWithResponsesInterface.ProfilePartialUpdateWithBodyWithResponse]
	ProfilePartialUpdateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.ProfilePartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.ProfilePartialUpdateWithFormdataBodyWithResponse]
	ProfilePartialUpdateWithFormdataBody(ctx context.Context, body api.ProfilePartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.ProfilePartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.ProfilePartialUpdateWithResponse]
	ProfilePartialUpdate(ctx context.Context, body api.ProfilePartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.ProfilePartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.ProfileRetrieveWithResponse]
	ProfileRetrieve(ctx context.Context, reqEditors ...api.RequestEditorFn) (*api.ProfileRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.ProfileSocialAccountProvidersListWithResponse]
	ProfileSocialAccountProvidersList(ctx context.Context, reqEditors ...api.RequestEditorFn) (*api.ProfileSocialAccountProvidersListResponse, error)
	// See [api.ClientWithResponsesInterface.ProfileTotpCreateWithBodyWithResponse]
	ProfileTotpCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.ProfileTotpCreateResponse, error)
	// See [api.ClientWithResponsesInterface.ProfileTotpCreateWithResponse]
	ProfileTotpCreate(ctx context.Context, body api.ProfileTotpCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.ProfileTotpCreateResponse, error)
	// See [api.ClientWithResponsesInterface.ProfileTotpDestroyWithResponse]
	ProfileTotpDestroy(ctx context.Context, reqEditors ...api.RequestEditorFn) (*api.ProfileTotpDestroyResponse, error)
	// See [api.ClientWithResponsesInterface.ProfileTotpRetrieveWithResponse]
	ProfileTotpRetrieve(ctx context.Context, reqEditors ...api.RequestEditorFn) (*api.ProfileTotpRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.ReleaseNotesRetrieveWithResponse]
	ReleaseNotesRetrieve(ctx context.Context, params *api.ReleaseNotesRetrieveParams, reqEditors ...api.RequestEditorFn) (*api.ReleaseNotesRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.RemoteVersionRetrieveWithResponse]
	RemoteVersionRetrieve(ctx context.Context, reqEditors ...api.RequestEditorFn) (*api.RemoteVersionRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.RetrieveLogWithResponse]
	RetrieveLog(ctx context.Context, id api.RetrieveLogParamsId, params *api.RetrieveLogParams, reqEditors ...api.RequestEditorFn) (*api.RetrieveLogResponse, error)
	// See [api.ClientWithResponsesInterface.RunTaskWithBodyWithResponse]
	RunTaskWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.RunTaskResponse, error)
	// See [api.ClientWithResponsesInterface.RunTaskWithFormdataBodyWithResponse]
	RunTaskWithFormdataBody(ctx context.Context, body api.RunTaskFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.RunTaskResponse, error)
	// See [api.ClientWithResponsesInterface.RunTaskWithResponse]
	RunTask(ctx context.Context, body api.RunTaskJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.RunTaskResponse, error)
	// See [api.ClientWithResponsesInterface.SavedViewsCreateWithBodyWithResponse]
	SavedViewsCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.SavedViewsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.SavedViewsCreateWithFormdataBodyWithResponse]
	SavedViewsCreateWithFormdataBody(ctx context.Context, body api.SavedViewsCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.SavedViewsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.SavedViewsCreateWithResponse]
	SavedViewsCreate(ctx context.Context, body api.SavedViewsCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.SavedViewsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.SavedViewsDestroyWithResponse]
	SavedViewsDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.SavedViewsDestroyResponse, error)
	// See [api.ClientWithResponsesInterface.SavedViewsListWithResponse]
	SavedViewsList(ctx context.Context, params *api.SavedViewsListParams, reqEditors ...api.RequestEditorFn) (*api.SavedViewsListResponse, error)
	// See [api.ClientWithResponsesInterface.SavedViewsPartialUpdateWithBodyWithResponse]
	SavedViewsPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.SavedViewsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.SavedViewsPartialUpdateWithFormdataBodyWithResponse]
	SavedViewsPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.SavedViewsPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.SavedViewsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.SavedViewsPartialUpdateWithResponse]
	SavedViewsPartialUpdate(ctx context.Context, id int, body api.SavedViewsPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.SavedViewsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.SavedViewsRetrieveWithResponse]
	SavedViewsRetrieve(ctx context.Context, id int, params *api.SavedViewsRetrieveParams, reqEditors ...api.RequestEditorFn) (*api.SavedViewsRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.SavedViewsUpdateWithBodyWithResponse]
	SavedViewsUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.SavedViewsUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.SavedViewsUpdateWithFormdataBodyWithResponse]
	SavedViewsUpdateWithFormdataBody(ctx context.Context, id int, body api.SavedViewsUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.SavedViewsUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.SavedViewsUpdateWithResponse]
	SavedViewsUpdate(ctx context.Context, id int, body api.SavedViewsUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.SavedViewsUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.SearchAutocompleteListWithResponse]
	SearchAutocompleteList(ctx context.Context, params *api.SearchAutocompleteListParams, reqEditors ...api.RequestEditorFn) (*api.SearchAutocompleteListResponse, error)
	// See [api.ClientWithResponsesInterface.SearchRetrieveWithResponse]
	SearchRetrieve(ctx context.Context, params *api.SearchRetrieveParams, reqEditors ...api.RequestEditorFn) (*api.SearchRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.ShareLinkBundlesCreateWithBodyWithResponse]
	ShareLinkBundlesCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.ShareLinkBundlesCreateResponse, error)
	// See [api.ClientWithResponsesInterface.ShareLinkBundlesCreateWithFormdataBodyWithResponse]
	ShareLinkBundlesCreateWithFormdataBody(ctx context.Context, body api.ShareLinkBundlesCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.ShareLinkBundlesCreateResponse, error)
	// See [api.ClientWithResponsesInterface.ShareLinkBundlesCreateWithResponse]
	ShareLinkBundlesCreate(ctx context.Context, body api.ShareLinkBundlesCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.ShareLinkBundlesCreateResponse, error)
	// See [api.ClientWithResponsesInterface.ShareLinkBundlesDestroyWithResponse]
	ShareLinkBundlesDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.ShareLinkBundlesDestroyResponse, error)
	// See [api.ClientWithResponsesInterface.ShareLinkBundlesListWithResponse]
	ShareLinkBundlesList(ctx context.Context, params *api.ShareLinkBundlesListParams, reqEditors ...api.RequestEditorFn) (*api.ShareLinkBundlesListResponse, error)
	// See [api.ClientWithResponsesInterface.ShareLinkBundlesRebuildWithBodyWithResponse]
	ShareLinkBundlesRebuildWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.ShareLinkBundlesRebuildResponse, error)
	// See [api.ClientWithResponsesInterface.ShareLinkBundlesRebuildWithFormdataBodyWithResponse]
	ShareLinkBundlesRebuildWithFormdataBody(ctx context.Context, id int, body api.ShareLinkBundlesRebuildFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.ShareLinkBundlesRebuildResponse, error)
	// See [api.ClientWithResponsesInterface.ShareLinkBundlesRebuildWithResponse]
	ShareLinkBundlesRebuild(ctx context.Context, id int, body api.ShareLinkBundlesRebuildJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.ShareLinkBundlesRebuildResponse, error)
	// See [api.ClientWithResponsesInterface.ShareLinkBundlesRetrieveWithResponse]
	ShareLinkBundlesRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.ShareLinkBundlesRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.ShareLinksCreateWithBodyWithResponse]
	ShareLinksCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.ShareLinksCreateResponse, error)
	// See [api.ClientWithResponsesInterface.ShareLinksCreateWithFormdataBodyWithResponse]
	ShareLinksCreateWithFormdataBody(ctx context.Context, body api.ShareLinksCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.ShareLinksCreateResponse, error)
	// See [api.ClientWithResponsesInterface.ShareLinksCreateWithResponse]
	ShareLinksCreate(ctx context.Context, body api.ShareLinksCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.ShareLinksCreateResponse, error)
	// See [api.ClientWithResponsesInterface.ShareLinksDestroyWithResponse]
	ShareLinksDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.ShareLinksDestroyResponse, error)
	// See [api.ClientWithResponsesInterface.ShareLinksListWithResponse]
	ShareLinksList(ctx context.Context, params *api.ShareLinksListParams, reqEditors ...api.RequestEditorFn) (*api.ShareLinksListResponse, error)
	// See [api.ClientWithResponsesInterface.ShareLinksRetrieveWithResponse]
	ShareLinksRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.ShareLinksRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.StatisticsRetrieveWithResponse]
	StatisticsRetrieve(ctx context.Context, reqEditors ...api.RequestEditorFn) (*api.StatisticsRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.StatusRetrieveWithResponse]
	StatusRetrieve(ctx context.Context, reqEditors ...api.RequestEditorFn) (*api.StatusRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.StoragePathsCreateWithBodyWithResponse]
	StoragePathsCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.StoragePathsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.StoragePathsCreateWithFormdataBodyWithResponse]
	StoragePathsCreateWithFormdataBody(ctx context.Context, body api.StoragePathsCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.StoragePathsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.StoragePathsCreateWithResponse]
	StoragePathsCreate(ctx context.Context, body api.StoragePathsCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.StoragePathsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.StoragePathsDestroyWithResponse]
	StoragePathsDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.StoragePathsDestroyResponse, error)
	// See [api.ClientWithResponsesInterface.StoragePathsListWithResponse]
	StoragePathsList(ctx context.Context, params *api.StoragePathsListParams, reqEditors ...api.RequestEditorFn) (*api.StoragePathsListResponse, error)
	// See [api.ClientWithResponsesInterface.StoragePathsPartialUpdateWithBodyWithResponse]
	StoragePathsPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.StoragePathsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.StoragePathsPartialUpdateWithFormdataBodyWithResponse]
	StoragePathsPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.StoragePathsPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.StoragePathsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.StoragePathsPartialUpdateWithResponse]
	StoragePathsPartialUpdate(ctx context.Context, id int, body api.StoragePathsPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.StoragePathsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.StoragePathsRetrieveWithResponse]
	StoragePathsRetrieve(ctx context.Context, id int, params *api.StoragePathsRetrieveParams, reqEditors ...api.RequestEditorFn) (*api.StoragePathsRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.StoragePathsTestWithBodyWithResponse]
	StoragePathsTestWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.StoragePathsTestResponse, error)
	// See [api.ClientWithResponsesInterface.StoragePathsTestWithFormdataBodyWithResponse]
	StoragePathsTestWithFormdataBody(ctx context.Context, body api.StoragePathsTestFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.StoragePathsTestResponse, error)
	// See [api.ClientWithResponsesInterface.StoragePathsTestWithResponse]
	StoragePathsTest(ctx context.Context, body api.StoragePathsTestJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.StoragePathsTestResponse, error)
	// See [api.ClientWithResponsesInterface.StoragePathsUpdateWithBodyWithResponse]
	StoragePathsUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.StoragePathsUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.StoragePathsUpdateWithFormdataBodyWithResponse]
	StoragePathsUpdateWithFormdataBody(ctx context.Context, id int, body api.StoragePathsUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.StoragePathsUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.StoragePathsUpdateWithResponse]
	StoragePathsUpdate(ctx context.Context, id int, body api.StoragePathsUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.StoragePathsUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.TagsCreateWithBodyWithResponse]
	TagsCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.TagsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.TagsCreateWithFormdataBodyWithResponse]
	TagsCreateWithFormdataBody(ctx context.Context, body api.TagsCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.TagsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.TagsCreateWithResponse]
	TagsCreate(ctx context.Context, body api.TagsCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.TagsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.TagsDestroyWithResponse]
	TagsDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.TagsDestroyResponse, error)
	// See [api.ClientWithResponsesInterface.TagsListWithResponse]
	TagsList(ctx context.Context, params *api.TagsListParams, reqEditors ...api.RequestEditorFn) (*api.TagsListResponse, error)
	// See [api.ClientWithResponsesInterface.TagsPartialUpdateWithBodyWithResponse]
	TagsPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.TagsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.TagsPartialUpdateWithFormdataBodyWithResponse]
	TagsPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.TagsPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.TagsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.TagsPartialUpdateWithResponse]
	TagsPartialUpdate(ctx context.Context, id int, body api.TagsPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.TagsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.TagsRetrieveWithResponse]
	TagsRetrieve(ctx context.Context, id int, params *api.TagsRetrieveParams, reqEditors ...api.RequestEditorFn) (*api.TagsRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.TagsUpdateWithBodyWithResponse]
	TagsUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.TagsUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.TagsUpdateWithFormdataBodyWithResponse]
	TagsUpdateWithFormdataBody(ctx context.Context, id int, body api.TagsUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.TagsUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.TagsUpdateWithResponse]
	TagsUpdate(ctx context.Context, id int, body api.TagsUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.TagsUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.TasksActiveListWithResponse]
	TasksActiveList(ctx context.Context, params *api.TasksActiveListParams, reqEditors ...api.RequestEditorFn) (*api.TasksActiveListResponse, error)
	// See [api.ClientWithResponsesInterface.TasksListWithResponse]
	TasksList(ctx context.Context, params *api.TasksListParams, reqEditors ...api.RequestEditorFn) (*api.TasksListResponse, error)
	// See [api.ClientWithResponsesInterface.TasksRetrieveWithResponse]
	TasksRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.TasksRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.TasksStatusCountsRetrieveWithResponse]
	TasksStatusCountsRetrieve(ctx context.Context, reqEditors ...api.RequestEditorFn) (*api.TasksStatusCountsRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.TasksSummaryListWithResponse]
	TasksSummaryList(ctx context.Context, params *api.TasksSummaryListParams, reqEditors ...api.RequestEditorFn) (*api.TasksSummaryListResponse, error)
	// See [api.ClientWithResponsesInterface.TokenCreateWithBodyWithResponse]
	TokenCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.TokenCreateResponse, error)
	// See [api.ClientWithResponsesInterface.TokenCreateWithFormdataBodyWithResponse]
	TokenCreateWithFormdataBody(ctx context.Context, body api.TokenCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.TokenCreateResponse, error)
	// See [api.ClientWithResponsesInterface.TokenCreateWithResponse]
	TokenCreate(ctx context.Context, body api.TokenCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.TokenCreateResponse, error)
	// See [api.ClientWithResponsesInterface.TrashCreateWithBodyWithResponse]
	TrashCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.TrashCreateResponse, error)
	// See [api.ClientWithResponsesInterface.TrashCreateWithFormdataBodyWithResponse]
	TrashCreateWithFormdataBody(ctx context.Context, body api.TrashCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.TrashCreateResponse, error)
	// See [api.ClientWithResponsesInterface.TrashCreateWithResponse]
	TrashCreate(ctx context.Context, body api.TrashCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.TrashCreateResponse, error)
	// See [api.ClientWithResponsesInterface.TrashListWithResponse]
	TrashList(ctx context.Context, params *api.TrashListParams, reqEditors ...api.RequestEditorFn) (*api.TrashListResponse, error)
	// See [api.ClientWithResponsesInterface.UiSettingsCreateWithBodyWithResponse]
	UiSettingsCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.UiSettingsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.UiSettingsCreateWithFormdataBodyWithResponse]
	UiSettingsCreateWithFormdataBody(ctx context.Context, body api.UiSettingsCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.UiSettingsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.UiSettingsCreateWithResponse]
	UiSettingsCreate(ctx context.Context, body api.UiSettingsCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.UiSettingsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.UiSettingsRetrieveWithResponse]
	UiSettingsRetrieve(ctx context.Context, reqEditors ...api.RequestEditorFn) (*api.UiSettingsRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.UsersCreateWithBodyWithResponse]
	UsersCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.UsersCreateResponse, error)
	// See [api.ClientWithResponsesInterface.UsersCreateWithFormdataBodyWithResponse]
	UsersCreateWithFormdataBody(ctx context.Context, body api.UsersCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.UsersCreateResponse, error)
	// See [api.ClientWithResponsesInterface.UsersCreateWithResponse]
	UsersCreate(ctx context.Context, body api.UsersCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.UsersCreateResponse, error)
	// See [api.ClientWithResponsesInterface.UsersDeactivateTotpCreateWithResponse]
	UsersDeactivateTotpCreate(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.UsersDeactivateTotpCreateResponse, error)
	// See [api.ClientWithResponsesInterface.UsersDestroyWithResponse]
	UsersDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.UsersDestroyResponse, error)
	// See [api.ClientWithResponsesInterface.UsersListWithResponse]
	UsersList(ctx context.Context, params *api.UsersListParams, reqEditors ...api.RequestEditorFn) (*api.UsersListResponse, error)
	// See [api.ClientWithResponsesInterface.UsersPartialUpdateWithBodyWithResponse]
	UsersPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.UsersPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.UsersPartialUpdateWithFormdataBodyWithResponse]
	UsersPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.UsersPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.UsersPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.UsersPartialUpdateWithResponse]
	UsersPartialUpdate(ctx context.Context, id int, body api.UsersPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.UsersPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.UsersRetrieveWithResponse]
	UsersRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.UsersRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.UsersUpdateWithBodyWithResponse]
	UsersUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.UsersUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.UsersUpdateWithFormdataBodyWithResponse]
	UsersUpdateWithFormdataBody(ctx context.Context, id int, body api.UsersUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.UsersUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.UsersUpdateWithResponse]
	UsersUpdate(ctx context.Context, id int, body api.UsersUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.UsersUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowActionsCreateWithBodyWithResponse]
	WorkflowActionsCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.WorkflowActionsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowActionsCreateWithFormdataBodyWithResponse]
	WorkflowActionsCreateWithFormdataBody(ctx context.Context, body api.WorkflowActionsCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowActionsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowActionsCreateWithResponse]
	WorkflowActionsCreate(ctx context.Context, body api.WorkflowActionsCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowActionsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowActionsDestroyWithResponse]
	WorkflowActionsDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.WorkflowActionsDestroyResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowActionsListWithResponse]
	WorkflowActionsList(ctx context.Context, params *api.WorkflowActionsListParams, reqEditors ...api.RequestEditorFn) (*api.WorkflowActionsListResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowActionsPartialUpdateWithBodyWithResponse]
	WorkflowActionsPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.WorkflowActionsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowActionsPartialUpdateWithFormdataBodyWithResponse]
	WorkflowActionsPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.WorkflowActionsPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowActionsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowActionsPartialUpdateWithResponse]
	WorkflowActionsPartialUpdate(ctx context.Context, id int, body api.WorkflowActionsPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowActionsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowActionsRetrieveWithResponse]
	WorkflowActionsRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.WorkflowActionsRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowActionsUpdateWithBodyWithResponse]
	WorkflowActionsUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.WorkflowActionsUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowActionsUpdateWithFormdataBodyWithResponse]
	WorkflowActionsUpdateWithFormdataBody(ctx context.Context, id int, body api.WorkflowActionsUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowActionsUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowActionsUpdateWithResponse]
	WorkflowActionsUpdate(ctx context.Context, id int, body api.WorkflowActionsUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowActionsUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowTriggersCreateWithBodyWithResponse]
	WorkflowTriggersCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.WorkflowTriggersCreateResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowTriggersCreateWithFormdataBodyWithResponse]
	WorkflowTriggersCreateWithFormdataBody(ctx context.Context, body api.WorkflowTriggersCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowTriggersCreateResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowTriggersCreateWithResponse]
	WorkflowTriggersCreate(ctx context.Context, body api.WorkflowTriggersCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowTriggersCreateResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowTriggersDestroyWithResponse]
	WorkflowTriggersDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.WorkflowTriggersDestroyResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowTriggersListWithResponse]
	WorkflowTriggersList(ctx context.Context, params *api.WorkflowTriggersListParams, reqEditors ...api.RequestEditorFn) (*api.WorkflowTriggersListResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowTriggersPartialUpdateWithBodyWithResponse]
	WorkflowTriggersPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.WorkflowTriggersPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowTriggersPartialUpdateWithFormdataBodyWithResponse]
	WorkflowTriggersPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.WorkflowTriggersPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowTriggersPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowTriggersPartialUpdateWithResponse]
	WorkflowTriggersPartialUpdate(ctx context.Context, id int, body api.WorkflowTriggersPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowTriggersPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowTriggersRetrieveWithResponse]
	WorkflowTriggersRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.WorkflowTriggersRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowTriggersUpdateWithBodyWithResponse]
	WorkflowTriggersUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.WorkflowTriggersUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowTriggersUpdateWithFormdataBodyWithResponse]
	WorkflowTriggersUpdateWithFormdataBody(ctx context.Context, id int, body api.WorkflowTriggersUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowTriggersUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowTriggersUpdateWithResponse]
	WorkflowTriggersUpdate(ctx context.Context, id int, body api.WorkflowTriggersUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowTriggersUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowsCreateWithBodyWithResponse]
	WorkflowsCreateWithBody(ctx context.Context, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.WorkflowsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowsCreateWithFormdataBodyWithResponse]
	WorkflowsCreateWithFormdataBody(ctx context.Context, body api.WorkflowsCreateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowsCreateWithResponse]
	WorkflowsCreate(ctx context.Context, body api.WorkflowsCreateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowsCreateResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowsDestroyWithResponse]
	WorkflowsDestroy(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.WorkflowsDestroyResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowsListWithResponse]
	WorkflowsList(ctx context.Context, params *api.WorkflowsListParams, reqEditors ...api.RequestEditorFn) (*api.WorkflowsListResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowsPartialUpdateWithBodyWithResponse]
	WorkflowsPartialUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.WorkflowsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowsPartialUpdateWithFormdataBodyWithResponse]
	WorkflowsPartialUpdateWithFormdataBody(ctx context.Context, id int, body api.WorkflowsPartialUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowsPartialUpdateWithResponse]
	WorkflowsPartialUpdate(ctx context.Context, id int, body api.WorkflowsPartialUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowsPartialUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowsRetrieveWithResponse]
	WorkflowsRetrieve(ctx context.Context, id int, reqEditors ...api.RequestEditorFn) (*api.WorkflowsRetrieveResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowsUpdateWithBodyWithResponse]
	WorkflowsUpdateWithBody(ctx context.Context, id int, contentType string, body io.Reader, reqEditors ...api.RequestEditorFn) (*api.WorkflowsUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowsUpdateWithFormdataBodyWithResponse]
	WorkflowsUpdateWithFormdataBody(ctx context.Context, id int, body api.WorkflowsUpdateFormdataRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowsUpdateResponse, error)
	// See [api.ClientWithResponsesInterface.WorkflowsUpdateWithResponse]
	WorkflowsUpdate(ctx context.Context, id int, body api.WorkflowsUpdateJSONRequestBody, reqEditors ...api.RequestEditorFn) (*api.WorkflowsUpdateResponse, error)
}
