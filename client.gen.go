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
	apiURL         *url.URL
	apiClient      api.ClientWithResponsesInterface
	httpClient     *http.Client
	logger         *slog.Logger
	requestEditors []api.RequestEditorFn
	retryHandler   func(*http.Response, any) bool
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
func WithHttpClient(httpClient *http.Client) ClientOptionFunc {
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

// WithRetryHandler sets the retry handler to invoke in case of an API error
// (e.g. to refresh login).
func WithRetryHandler(retryHandler func(*http.Response, any) bool) ClientOptionFunc {
	return func(client *Client) {
		client.retryHandler = retryHandler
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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
		retry, err = client.checkAPIResponse(response.HTTPResponse, response, retry)
		if retry {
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

func (client *Client) checkAPIResponse(httpResponse *http.Response, apiResponse any, retry bool) (bool, error) {
	if 200 <= httpResponse.StatusCode && httpResponse.StatusCode < 300 {
		return false, nil
	}
	if !retry || client.retryHandler == nil || !client.retryHandler(httpResponse, apiResponse) {
		return false, fmt.Errorf("%w %s (status: %s)", ErrAPIFailure, client.operationID(), httpResponse.Status)
	}
	return true, nil
}
