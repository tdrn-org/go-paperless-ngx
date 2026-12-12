// Generated from api.StrictServerInterface
package mock

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"reflect"
	"sync"

	"github.com/tdrn-org/go-paperless-ngx/api"
)

// ErrNoMock indicates a called handler is not mocked and simply fails with this error.
var ErrNoMock = errors.New("no mock")

// Server represents a mock instance.
type Server struct {
	httpListener net.Listener
	apiURL       *url.URL
	mockHandler  any
	logger       *slog.Logger
	stoppedWG    sync.WaitGroup
	httpServer   *http.Server
}

func startMockServer(mockHandler any, baseURL string, baseRouter api.ServeMux, middlewares ...api.MiddlewareFunc) *Server {
	httpListener, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		panic(err)
	}
	apiURLString := fmt.Sprintf("http://%s", httpListener.Addr().String())
	apiURL, err := url.Parse(apiURLString)
	logger := slog.Default().With(slog.String("server", apiURLString))
	if err != nil {
		panic(err)
	}
	server := &Server{
		httpListener: httpListener,
		apiURL:       apiURL,
		mockHandler:  mockHandler,
		logger:       logger,
	}
	server.setupHttpServer(baseURL, baseRouter, middlewares...)
	server.stoppedWG.Go(server.listenAndServe)
	return server
}

// APIURL gets the API URL for this mock instance.
func (s *Server) APIURL() *url.URL {
	return s.apiURL
}

// Stop stops this mock instance.
func (s *Server) Stop(ctx context.Context) {
	s.httpServer.Shutdown(ctx)
	s.stoppedWG.Wait()
}

// See [api.AcknowledgeTasks]
func (s *Server) AcknowledgeTasks(ctx context.Context, request api.AcknowledgeTasksRequestObject) (api.AcknowledgeTasksResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("AcknowledgeTasks")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.AcknowledgeTasksResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.BulkDownload]
func (s *Server) BulkDownload(ctx context.Context, request api.BulkDownloadRequestObject) (api.BulkDownloadResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("BulkDownload")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.BulkDownloadResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.BulkEdit]
func (s *Server) BulkEdit(ctx context.Context, request api.BulkEditRequestObject) (api.BulkEditResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("BulkEdit")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.BulkEditResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.BulkEditObjects]
func (s *Server) BulkEditObjects(ctx context.Context, request api.BulkEditObjectsRequestObject) (api.BulkEditObjectsResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("BulkEditObjects")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.BulkEditObjectsResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.ConfigDestroy]
func (s *Server) ConfigDestroy(ctx context.Context, request api.ConfigDestroyRequestObject) (api.ConfigDestroyResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("ConfigDestroy")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.ConfigDestroyResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.ConfigList]
func (s *Server) ConfigList(ctx context.Context, request api.ConfigListRequestObject) (api.ConfigListResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("ConfigList")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.ConfigListResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.ConfigPartialUpdate]
func (s *Server) ConfigPartialUpdate(ctx context.Context, request api.ConfigPartialUpdateRequestObject) (api.ConfigPartialUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("ConfigPartialUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.ConfigPartialUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.ConfigRetrieve]
func (s *Server) ConfigRetrieve(ctx context.Context, request api.ConfigRetrieveRequestObject) (api.ConfigRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("ConfigRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.ConfigRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.ConfigUpdate]
func (s *Server) ConfigUpdate(ctx context.Context, request api.ConfigUpdateRequestObject) (api.ConfigUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("ConfigUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.ConfigUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.CorrespondentsCreate]
func (s *Server) CorrespondentsCreate(ctx context.Context, request api.CorrespondentsCreateRequestObject) (api.CorrespondentsCreateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("CorrespondentsCreate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.CorrespondentsCreateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.CorrespondentsDestroy]
func (s *Server) CorrespondentsDestroy(ctx context.Context, request api.CorrespondentsDestroyRequestObject) (api.CorrespondentsDestroyResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("CorrespondentsDestroy")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.CorrespondentsDestroyResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.CorrespondentsList]
func (s *Server) CorrespondentsList(ctx context.Context, request api.CorrespondentsListRequestObject) (api.CorrespondentsListResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("CorrespondentsList")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.CorrespondentsListResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.CorrespondentsPartialUpdate]
func (s *Server) CorrespondentsPartialUpdate(ctx context.Context, request api.CorrespondentsPartialUpdateRequestObject) (api.CorrespondentsPartialUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("CorrespondentsPartialUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.CorrespondentsPartialUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.CorrespondentsRetrieve]
func (s *Server) CorrespondentsRetrieve(ctx context.Context, request api.CorrespondentsRetrieveRequestObject) (api.CorrespondentsRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("CorrespondentsRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.CorrespondentsRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.CorrespondentsUpdate]
func (s *Server) CorrespondentsUpdate(ctx context.Context, request api.CorrespondentsUpdateRequestObject) (api.CorrespondentsUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("CorrespondentsUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.CorrespondentsUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.CustomFieldsCreate]
func (s *Server) CustomFieldsCreate(ctx context.Context, request api.CustomFieldsCreateRequestObject) (api.CustomFieldsCreateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("CustomFieldsCreate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.CustomFieldsCreateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.CustomFieldsDestroy]
func (s *Server) CustomFieldsDestroy(ctx context.Context, request api.CustomFieldsDestroyRequestObject) (api.CustomFieldsDestroyResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("CustomFieldsDestroy")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.CustomFieldsDestroyResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.CustomFieldsList]
func (s *Server) CustomFieldsList(ctx context.Context, request api.CustomFieldsListRequestObject) (api.CustomFieldsListResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("CustomFieldsList")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.CustomFieldsListResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.CustomFieldsPartialUpdate]
func (s *Server) CustomFieldsPartialUpdate(ctx context.Context, request api.CustomFieldsPartialUpdateRequestObject) (api.CustomFieldsPartialUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("CustomFieldsPartialUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.CustomFieldsPartialUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.CustomFieldsRetrieve]
func (s *Server) CustomFieldsRetrieve(ctx context.Context, request api.CustomFieldsRetrieveRequestObject) (api.CustomFieldsRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("CustomFieldsRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.CustomFieldsRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.CustomFieldsUpdate]
func (s *Server) CustomFieldsUpdate(ctx context.Context, request api.CustomFieldsUpdateRequestObject) (api.CustomFieldsUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("CustomFieldsUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.CustomFieldsUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentShareLinks]
func (s *Server) DocumentShareLinks(ctx context.Context, request api.DocumentShareLinksRequestObject) (api.DocumentShareLinksResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentShareLinks")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentShareLinksResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentTypesCreate]
func (s *Server) DocumentTypesCreate(ctx context.Context, request api.DocumentTypesCreateRequestObject) (api.DocumentTypesCreateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentTypesCreate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentTypesCreateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentTypesDestroy]
func (s *Server) DocumentTypesDestroy(ctx context.Context, request api.DocumentTypesDestroyRequestObject) (api.DocumentTypesDestroyResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentTypesDestroy")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentTypesDestroyResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentTypesList]
func (s *Server) DocumentTypesList(ctx context.Context, request api.DocumentTypesListRequestObject) (api.DocumentTypesListResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentTypesList")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentTypesListResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentTypesPartialUpdate]
func (s *Server) DocumentTypesPartialUpdate(ctx context.Context, request api.DocumentTypesPartialUpdateRequestObject) (api.DocumentTypesPartialUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentTypesPartialUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentTypesPartialUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentTypesRetrieve]
func (s *Server) DocumentTypesRetrieve(ctx context.Context, request api.DocumentTypesRetrieveRequestObject) (api.DocumentTypesRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentTypesRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentTypesRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentTypesUpdate]
func (s *Server) DocumentTypesUpdate(ctx context.Context, request api.DocumentTypesUpdateRequestObject) (api.DocumentTypesUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentTypesUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentTypesUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsAiSuggestionsRetrieve]
func (s *Server) DocumentsAiSuggestionsRetrieve(ctx context.Context, request api.DocumentsAiSuggestionsRetrieveRequestObject) (api.DocumentsAiSuggestionsRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsAiSuggestionsRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsAiSuggestionsRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsChatCreate]
func (s *Server) DocumentsChatCreate(ctx context.Context, request api.DocumentsChatCreateRequestObject) (api.DocumentsChatCreateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsChatCreate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsChatCreateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsDelete]
func (s *Server) DocumentsDelete(ctx context.Context, request api.DocumentsDeleteRequestObject) (api.DocumentsDeleteResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsDelete")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsDeleteResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsDeleteVersion]
func (s *Server) DocumentsDeleteVersion(ctx context.Context, request api.DocumentsDeleteVersionRequestObject) (api.DocumentsDeleteVersionResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsDeleteVersion")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsDeleteVersionResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsDestroy]
func (s *Server) DocumentsDestroy(ctx context.Context, request api.DocumentsDestroyRequestObject) (api.DocumentsDestroyResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsDestroy")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsDestroyResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsDownloadRetrieve]
func (s *Server) DocumentsDownloadRetrieve(ctx context.Context, request api.DocumentsDownloadRetrieveRequestObject) (api.DocumentsDownloadRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsDownloadRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsDownloadRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsEditPdf]
func (s *Server) DocumentsEditPdf(ctx context.Context, request api.DocumentsEditPdfRequestObject) (api.DocumentsEditPdfResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsEditPdf")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsEditPdfResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsEmailDocument]
func (s *Server) DocumentsEmailDocument(ctx context.Context, request api.DocumentsEmailDocumentRequestObject) (api.DocumentsEmailDocumentResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsEmailDocument")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsEmailDocumentResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsHistoryList]
func (s *Server) DocumentsHistoryList(ctx context.Context, request api.DocumentsHistoryListRequestObject) (api.DocumentsHistoryListResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsHistoryList")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsHistoryListResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsList]
func (s *Server) DocumentsList(ctx context.Context, request api.DocumentsListRequestObject) (api.DocumentsListResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsList")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsListResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsMerge]
func (s *Server) DocumentsMerge(ctx context.Context, request api.DocumentsMergeRequestObject) (api.DocumentsMergeResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsMerge")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsMergeResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsMergeAsVersions]
func (s *Server) DocumentsMergeAsVersions(ctx context.Context, request api.DocumentsMergeAsVersionsRequestObject) (api.DocumentsMergeAsVersionsResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsMergeAsVersions")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsMergeAsVersionsResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsMetadataRetrieve]
func (s *Server) DocumentsMetadataRetrieve(ctx context.Context, request api.DocumentsMetadataRetrieveRequestObject) (api.DocumentsMetadataRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsMetadataRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsMetadataRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsNextAsnRetrieve]
func (s *Server) DocumentsNextAsnRetrieve(ctx context.Context, request api.DocumentsNextAsnRetrieveRequestObject) (api.DocumentsNextAsnRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsNextAsnRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsNextAsnRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsNotesCreate]
func (s *Server) DocumentsNotesCreate(ctx context.Context, request api.DocumentsNotesCreateRequestObject) (api.DocumentsNotesCreateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsNotesCreate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsNotesCreateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsNotesDestroy]
func (s *Server) DocumentsNotesDestroy(ctx context.Context, request api.DocumentsNotesDestroyRequestObject) (api.DocumentsNotesDestroyResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsNotesDestroy")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsNotesDestroyResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsNotesList]
func (s *Server) DocumentsNotesList(ctx context.Context, request api.DocumentsNotesListRequestObject) (api.DocumentsNotesListResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsNotesList")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsNotesListResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsPartialUpdate]
func (s *Server) DocumentsPartialUpdate(ctx context.Context, request api.DocumentsPartialUpdateRequestObject) (api.DocumentsPartialUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsPartialUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsPartialUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsPostDocumentCreate]
func (s *Server) DocumentsPostDocumentCreate(ctx context.Context, request api.DocumentsPostDocumentCreateRequestObject) (api.DocumentsPostDocumentCreateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsPostDocumentCreate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsPostDocumentCreateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsPreviewRetrieve]
func (s *Server) DocumentsPreviewRetrieve(ctx context.Context, request api.DocumentsPreviewRetrieveRequestObject) (api.DocumentsPreviewRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsPreviewRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsPreviewRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsRemovePassword]
func (s *Server) DocumentsRemovePassword(ctx context.Context, request api.DocumentsRemovePasswordRequestObject) (api.DocumentsRemovePasswordResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsRemovePassword")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsRemovePasswordResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsReprocess]
func (s *Server) DocumentsReprocess(ctx context.Context, request api.DocumentsReprocessRequestObject) (api.DocumentsReprocessResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsReprocess")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsReprocessResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsRetrieve]
func (s *Server) DocumentsRetrieve(ctx context.Context, request api.DocumentsRetrieveRequestObject) (api.DocumentsRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsRoot]
func (s *Server) DocumentsRoot(ctx context.Context, request api.DocumentsRootRequestObject) (api.DocumentsRootResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsRoot")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsRootResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsRotate]
func (s *Server) DocumentsRotate(ctx context.Context, request api.DocumentsRotateRequestObject) (api.DocumentsRotateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsRotate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsRotateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsRunZoneOcr]
func (s *Server) DocumentsRunZoneOcr(ctx context.Context, request api.DocumentsRunZoneOcrRequestObject) (api.DocumentsRunZoneOcrResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsRunZoneOcr")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsRunZoneOcrResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsRunZoneOcrBulk]
func (s *Server) DocumentsRunZoneOcrBulk(ctx context.Context, request api.DocumentsRunZoneOcrBulkRequestObject) (api.DocumentsRunZoneOcrBulkResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsRunZoneOcrBulk")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsRunZoneOcrBulkResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsSelectionDataCreate]
func (s *Server) DocumentsSelectionDataCreate(ctx context.Context, request api.DocumentsSelectionDataCreateRequestObject) (api.DocumentsSelectionDataCreateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsSelectionDataCreate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsSelectionDataCreateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsSuggestionsRetrieve]
func (s *Server) DocumentsSuggestionsRetrieve(ctx context.Context, request api.DocumentsSuggestionsRetrieveRequestObject) (api.DocumentsSuggestionsRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsSuggestionsRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsSuggestionsRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsThumbRetrieve]
func (s *Server) DocumentsThumbRetrieve(ctx context.Context, request api.DocumentsThumbRetrieveRequestObject) (api.DocumentsThumbRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsThumbRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsThumbRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsUpdate]
func (s *Server) DocumentsUpdate(ctx context.Context, request api.DocumentsUpdateRequestObject) (api.DocumentsUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsUpdateVersion]
func (s *Server) DocumentsUpdateVersion(ctx context.Context, request api.DocumentsUpdateVersionRequestObject) (api.DocumentsUpdateVersionResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsUpdateVersion")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsUpdateVersionResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.DocumentsUpdateVersionLabel]
func (s *Server) DocumentsUpdateVersionLabel(ctx context.Context, request api.DocumentsUpdateVersionLabelRequestObject) (api.DocumentsUpdateVersionLabelResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("DocumentsUpdateVersionLabel")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.DocumentsUpdateVersionLabelResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.EmailDocuments]
func (s *Server) EmailDocuments(ctx context.Context, request api.EmailDocumentsRequestObject) (api.EmailDocumentsResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("EmailDocuments")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.EmailDocumentsResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.GroupsCreate]
func (s *Server) GroupsCreate(ctx context.Context, request api.GroupsCreateRequestObject) (api.GroupsCreateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("GroupsCreate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.GroupsCreateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.GroupsDestroy]
func (s *Server) GroupsDestroy(ctx context.Context, request api.GroupsDestroyRequestObject) (api.GroupsDestroyResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("GroupsDestroy")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.GroupsDestroyResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.GroupsList]
func (s *Server) GroupsList(ctx context.Context, request api.GroupsListRequestObject) (api.GroupsListResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("GroupsList")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.GroupsListResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.GroupsPartialUpdate]
func (s *Server) GroupsPartialUpdate(ctx context.Context, request api.GroupsPartialUpdateRequestObject) (api.GroupsPartialUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("GroupsPartialUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.GroupsPartialUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.GroupsRetrieve]
func (s *Server) GroupsRetrieve(ctx context.Context, request api.GroupsRetrieveRequestObject) (api.GroupsRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("GroupsRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.GroupsRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.GroupsUpdate]
func (s *Server) GroupsUpdate(ctx context.Context, request api.GroupsUpdateRequestObject) (api.GroupsUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("GroupsUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.GroupsUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.LogsList]
func (s *Server) LogsList(ctx context.Context, request api.LogsListRequestObject) (api.LogsListResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("LogsList")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.LogsListResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.MailAccountProcess]
func (s *Server) MailAccountProcess(ctx context.Context, request api.MailAccountProcessRequestObject) (api.MailAccountProcessResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("MailAccountProcess")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.MailAccountProcessResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.MailAccountTest]
func (s *Server) MailAccountTest(ctx context.Context, request api.MailAccountTestRequestObject) (api.MailAccountTestResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("MailAccountTest")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.MailAccountTestResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.MailAccountsCreate]
func (s *Server) MailAccountsCreate(ctx context.Context, request api.MailAccountsCreateRequestObject) (api.MailAccountsCreateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("MailAccountsCreate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.MailAccountsCreateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.MailAccountsDestroy]
func (s *Server) MailAccountsDestroy(ctx context.Context, request api.MailAccountsDestroyRequestObject) (api.MailAccountsDestroyResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("MailAccountsDestroy")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.MailAccountsDestroyResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.MailAccountsList]
func (s *Server) MailAccountsList(ctx context.Context, request api.MailAccountsListRequestObject) (api.MailAccountsListResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("MailAccountsList")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.MailAccountsListResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.MailAccountsPartialUpdate]
func (s *Server) MailAccountsPartialUpdate(ctx context.Context, request api.MailAccountsPartialUpdateRequestObject) (api.MailAccountsPartialUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("MailAccountsPartialUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.MailAccountsPartialUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.MailAccountsRetrieve]
func (s *Server) MailAccountsRetrieve(ctx context.Context, request api.MailAccountsRetrieveRequestObject) (api.MailAccountsRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("MailAccountsRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.MailAccountsRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.MailAccountsUpdate]
func (s *Server) MailAccountsUpdate(ctx context.Context, request api.MailAccountsUpdateRequestObject) (api.MailAccountsUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("MailAccountsUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.MailAccountsUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.MailRulesCreate]
func (s *Server) MailRulesCreate(ctx context.Context, request api.MailRulesCreateRequestObject) (api.MailRulesCreateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("MailRulesCreate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.MailRulesCreateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.MailRulesDestroy]
func (s *Server) MailRulesDestroy(ctx context.Context, request api.MailRulesDestroyRequestObject) (api.MailRulesDestroyResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("MailRulesDestroy")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.MailRulesDestroyResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.MailRulesList]
func (s *Server) MailRulesList(ctx context.Context, request api.MailRulesListRequestObject) (api.MailRulesListResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("MailRulesList")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.MailRulesListResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.MailRulesPartialUpdate]
func (s *Server) MailRulesPartialUpdate(ctx context.Context, request api.MailRulesPartialUpdateRequestObject) (api.MailRulesPartialUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("MailRulesPartialUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.MailRulesPartialUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.MailRulesRetrieve]
func (s *Server) MailRulesRetrieve(ctx context.Context, request api.MailRulesRetrieveRequestObject) (api.MailRulesRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("MailRulesRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.MailRulesRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.MailRulesUpdate]
func (s *Server) MailRulesUpdate(ctx context.Context, request api.MailRulesUpdateRequestObject) (api.MailRulesUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("MailRulesUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.MailRulesUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.OauthCallbackRetrieve]
func (s *Server) OauthCallbackRetrieve(ctx context.Context, request api.OauthCallbackRetrieveRequestObject) (api.OauthCallbackRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("OauthCallbackRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.OauthCallbackRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.OcrTemplatesCreate]
func (s *Server) OcrTemplatesCreate(ctx context.Context, request api.OcrTemplatesCreateRequestObject) (api.OcrTemplatesCreateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("OcrTemplatesCreate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.OcrTemplatesCreateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.OcrTemplatesDestroy]
func (s *Server) OcrTemplatesDestroy(ctx context.Context, request api.OcrTemplatesDestroyRequestObject) (api.OcrTemplatesDestroyResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("OcrTemplatesDestroy")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.OcrTemplatesDestroyResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.OcrTemplatesDocumentPageImageRetrieve]
func (s *Server) OcrTemplatesDocumentPageImageRetrieve(ctx context.Context, request api.OcrTemplatesDocumentPageImageRetrieveRequestObject) (api.OcrTemplatesDocumentPageImageRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("OcrTemplatesDocumentPageImageRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.OcrTemplatesDocumentPageImageRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.OcrTemplatesList]
func (s *Server) OcrTemplatesList(ctx context.Context, request api.OcrTemplatesListRequestObject) (api.OcrTemplatesListResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("OcrTemplatesList")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.OcrTemplatesListResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.OcrTemplatesPartialUpdate]
func (s *Server) OcrTemplatesPartialUpdate(ctx context.Context, request api.OcrTemplatesPartialUpdateRequestObject) (api.OcrTemplatesPartialUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("OcrTemplatesPartialUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.OcrTemplatesPartialUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.OcrTemplatesRetrieve]
func (s *Server) OcrTemplatesRetrieve(ctx context.Context, request api.OcrTemplatesRetrieveRequestObject) (api.OcrTemplatesRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("OcrTemplatesRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.OcrTemplatesRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.OcrTemplatesTestZoneCreate]
func (s *Server) OcrTemplatesTestZoneCreate(ctx context.Context, request api.OcrTemplatesTestZoneCreateRequestObject) (api.OcrTemplatesTestZoneCreateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("OcrTemplatesTestZoneCreate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.OcrTemplatesTestZoneCreateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.OcrTemplatesUpdate]
func (s *Server) OcrTemplatesUpdate(ctx context.Context, request api.OcrTemplatesUpdateRequestObject) (api.OcrTemplatesUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("OcrTemplatesUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.OcrTemplatesUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.ProcessedMailBulkDelete]
func (s *Server) ProcessedMailBulkDelete(ctx context.Context, request api.ProcessedMailBulkDeleteRequestObject) (api.ProcessedMailBulkDeleteResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("ProcessedMailBulkDelete")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.ProcessedMailBulkDeleteResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.ProcessedMailList]
func (s *Server) ProcessedMailList(ctx context.Context, request api.ProcessedMailListRequestObject) (api.ProcessedMailListResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("ProcessedMailList")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.ProcessedMailListResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.ProcessedMailRetrieve]
func (s *Server) ProcessedMailRetrieve(ctx context.Context, request api.ProcessedMailRetrieveRequestObject) (api.ProcessedMailRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("ProcessedMailRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.ProcessedMailRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.ProfileDisconnectSocialAccountCreate]
func (s *Server) ProfileDisconnectSocialAccountCreate(ctx context.Context, request api.ProfileDisconnectSocialAccountCreateRequestObject) (api.ProfileDisconnectSocialAccountCreateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("ProfileDisconnectSocialAccountCreate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.ProfileDisconnectSocialAccountCreateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.ProfileGenerateAuthTokenCreate]
func (s *Server) ProfileGenerateAuthTokenCreate(ctx context.Context, request api.ProfileGenerateAuthTokenCreateRequestObject) (api.ProfileGenerateAuthTokenCreateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("ProfileGenerateAuthTokenCreate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.ProfileGenerateAuthTokenCreateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.ProfilePartialUpdate]
func (s *Server) ProfilePartialUpdate(ctx context.Context, request api.ProfilePartialUpdateRequestObject) (api.ProfilePartialUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("ProfilePartialUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.ProfilePartialUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.ProfileRetrieve]
func (s *Server) ProfileRetrieve(ctx context.Context, request api.ProfileRetrieveRequestObject) (api.ProfileRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("ProfileRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.ProfileRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.ProfileSocialAccountProvidersList]
func (s *Server) ProfileSocialAccountProvidersList(ctx context.Context, request api.ProfileSocialAccountProvidersListRequestObject) (api.ProfileSocialAccountProvidersListResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("ProfileSocialAccountProvidersList")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.ProfileSocialAccountProvidersListResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.ProfileTotpCreate]
func (s *Server) ProfileTotpCreate(ctx context.Context, request api.ProfileTotpCreateRequestObject) (api.ProfileTotpCreateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("ProfileTotpCreate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.ProfileTotpCreateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.ProfileTotpDestroy]
func (s *Server) ProfileTotpDestroy(ctx context.Context, request api.ProfileTotpDestroyRequestObject) (api.ProfileTotpDestroyResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("ProfileTotpDestroy")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.ProfileTotpDestroyResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.ProfileTotpRetrieve]
func (s *Server) ProfileTotpRetrieve(ctx context.Context, request api.ProfileTotpRetrieveRequestObject) (api.ProfileTotpRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("ProfileTotpRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.ProfileTotpRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.ReleaseNotesRetrieve]
func (s *Server) ReleaseNotesRetrieve(ctx context.Context, request api.ReleaseNotesRetrieveRequestObject) (api.ReleaseNotesRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("ReleaseNotesRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.ReleaseNotesRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.RemoteVersionRetrieve]
func (s *Server) RemoteVersionRetrieve(ctx context.Context, request api.RemoteVersionRetrieveRequestObject) (api.RemoteVersionRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("RemoteVersionRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.RemoteVersionRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.RetrieveLog]
func (s *Server) RetrieveLog(ctx context.Context, request api.RetrieveLogRequestObject) (api.RetrieveLogResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("RetrieveLog")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.RetrieveLogResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.RunTask]
func (s *Server) RunTask(ctx context.Context, request api.RunTaskRequestObject) (api.RunTaskResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("RunTask")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.RunTaskResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.SavedViewsCreate]
func (s *Server) SavedViewsCreate(ctx context.Context, request api.SavedViewsCreateRequestObject) (api.SavedViewsCreateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("SavedViewsCreate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.SavedViewsCreateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.SavedViewsDestroy]
func (s *Server) SavedViewsDestroy(ctx context.Context, request api.SavedViewsDestroyRequestObject) (api.SavedViewsDestroyResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("SavedViewsDestroy")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.SavedViewsDestroyResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.SavedViewsList]
func (s *Server) SavedViewsList(ctx context.Context, request api.SavedViewsListRequestObject) (api.SavedViewsListResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("SavedViewsList")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.SavedViewsListResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.SavedViewsPartialUpdate]
func (s *Server) SavedViewsPartialUpdate(ctx context.Context, request api.SavedViewsPartialUpdateRequestObject) (api.SavedViewsPartialUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("SavedViewsPartialUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.SavedViewsPartialUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.SavedViewsRetrieve]
func (s *Server) SavedViewsRetrieve(ctx context.Context, request api.SavedViewsRetrieveRequestObject) (api.SavedViewsRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("SavedViewsRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.SavedViewsRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.SavedViewsUpdate]
func (s *Server) SavedViewsUpdate(ctx context.Context, request api.SavedViewsUpdateRequestObject) (api.SavedViewsUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("SavedViewsUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.SavedViewsUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.SearchAutocompleteList]
func (s *Server) SearchAutocompleteList(ctx context.Context, request api.SearchAutocompleteListRequestObject) (api.SearchAutocompleteListResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("SearchAutocompleteList")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.SearchAutocompleteListResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.SearchRetrieve]
func (s *Server) SearchRetrieve(ctx context.Context, request api.SearchRetrieveRequestObject) (api.SearchRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("SearchRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.SearchRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.ShareLinkBundlesCreate]
func (s *Server) ShareLinkBundlesCreate(ctx context.Context, request api.ShareLinkBundlesCreateRequestObject) (api.ShareLinkBundlesCreateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("ShareLinkBundlesCreate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.ShareLinkBundlesCreateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.ShareLinkBundlesDestroy]
func (s *Server) ShareLinkBundlesDestroy(ctx context.Context, request api.ShareLinkBundlesDestroyRequestObject) (api.ShareLinkBundlesDestroyResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("ShareLinkBundlesDestroy")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.ShareLinkBundlesDestroyResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.ShareLinkBundlesList]
func (s *Server) ShareLinkBundlesList(ctx context.Context, request api.ShareLinkBundlesListRequestObject) (api.ShareLinkBundlesListResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("ShareLinkBundlesList")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.ShareLinkBundlesListResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.ShareLinkBundlesRebuild]
func (s *Server) ShareLinkBundlesRebuild(ctx context.Context, request api.ShareLinkBundlesRebuildRequestObject) (api.ShareLinkBundlesRebuildResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("ShareLinkBundlesRebuild")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.ShareLinkBundlesRebuildResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.ShareLinkBundlesRetrieve]
func (s *Server) ShareLinkBundlesRetrieve(ctx context.Context, request api.ShareLinkBundlesRetrieveRequestObject) (api.ShareLinkBundlesRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("ShareLinkBundlesRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.ShareLinkBundlesRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.ShareLinksCreate]
func (s *Server) ShareLinksCreate(ctx context.Context, request api.ShareLinksCreateRequestObject) (api.ShareLinksCreateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("ShareLinksCreate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.ShareLinksCreateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.ShareLinksDestroy]
func (s *Server) ShareLinksDestroy(ctx context.Context, request api.ShareLinksDestroyRequestObject) (api.ShareLinksDestroyResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("ShareLinksDestroy")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.ShareLinksDestroyResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.ShareLinksList]
func (s *Server) ShareLinksList(ctx context.Context, request api.ShareLinksListRequestObject) (api.ShareLinksListResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("ShareLinksList")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.ShareLinksListResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.ShareLinksRetrieve]
func (s *Server) ShareLinksRetrieve(ctx context.Context, request api.ShareLinksRetrieveRequestObject) (api.ShareLinksRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("ShareLinksRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.ShareLinksRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.StatisticsRetrieve]
func (s *Server) StatisticsRetrieve(ctx context.Context, request api.StatisticsRetrieveRequestObject) (api.StatisticsRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("StatisticsRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.StatisticsRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.StatusRetrieve]
func (s *Server) StatusRetrieve(ctx context.Context, request api.StatusRetrieveRequestObject) (api.StatusRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("StatusRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.StatusRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.StoragePathsCreate]
func (s *Server) StoragePathsCreate(ctx context.Context, request api.StoragePathsCreateRequestObject) (api.StoragePathsCreateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("StoragePathsCreate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.StoragePathsCreateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.StoragePathsDestroy]
func (s *Server) StoragePathsDestroy(ctx context.Context, request api.StoragePathsDestroyRequestObject) (api.StoragePathsDestroyResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("StoragePathsDestroy")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.StoragePathsDestroyResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.StoragePathsList]
func (s *Server) StoragePathsList(ctx context.Context, request api.StoragePathsListRequestObject) (api.StoragePathsListResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("StoragePathsList")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.StoragePathsListResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.StoragePathsPartialUpdate]
func (s *Server) StoragePathsPartialUpdate(ctx context.Context, request api.StoragePathsPartialUpdateRequestObject) (api.StoragePathsPartialUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("StoragePathsPartialUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.StoragePathsPartialUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.StoragePathsRetrieve]
func (s *Server) StoragePathsRetrieve(ctx context.Context, request api.StoragePathsRetrieveRequestObject) (api.StoragePathsRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("StoragePathsRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.StoragePathsRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.StoragePathsTest]
func (s *Server) StoragePathsTest(ctx context.Context, request api.StoragePathsTestRequestObject) (api.StoragePathsTestResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("StoragePathsTest")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.StoragePathsTestResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.StoragePathsUpdate]
func (s *Server) StoragePathsUpdate(ctx context.Context, request api.StoragePathsUpdateRequestObject) (api.StoragePathsUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("StoragePathsUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.StoragePathsUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.TagsCreate]
func (s *Server) TagsCreate(ctx context.Context, request api.TagsCreateRequestObject) (api.TagsCreateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("TagsCreate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.TagsCreateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.TagsDestroy]
func (s *Server) TagsDestroy(ctx context.Context, request api.TagsDestroyRequestObject) (api.TagsDestroyResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("TagsDestroy")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.TagsDestroyResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.TagsList]
func (s *Server) TagsList(ctx context.Context, request api.TagsListRequestObject) (api.TagsListResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("TagsList")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.TagsListResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.TagsPartialUpdate]
func (s *Server) TagsPartialUpdate(ctx context.Context, request api.TagsPartialUpdateRequestObject) (api.TagsPartialUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("TagsPartialUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.TagsPartialUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.TagsRetrieve]
func (s *Server) TagsRetrieve(ctx context.Context, request api.TagsRetrieveRequestObject) (api.TagsRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("TagsRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.TagsRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.TagsUpdate]
func (s *Server) TagsUpdate(ctx context.Context, request api.TagsUpdateRequestObject) (api.TagsUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("TagsUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.TagsUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.TasksActiveList]
func (s *Server) TasksActiveList(ctx context.Context, request api.TasksActiveListRequestObject) (api.TasksActiveListResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("TasksActiveList")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.TasksActiveListResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.TasksList]
func (s *Server) TasksList(ctx context.Context, request api.TasksListRequestObject) (api.TasksListResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("TasksList")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.TasksListResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.TasksRetrieve]
func (s *Server) TasksRetrieve(ctx context.Context, request api.TasksRetrieveRequestObject) (api.TasksRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("TasksRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.TasksRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.TasksStatusCountsRetrieve]
func (s *Server) TasksStatusCountsRetrieve(ctx context.Context, request api.TasksStatusCountsRetrieveRequestObject) (api.TasksStatusCountsRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("TasksStatusCountsRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.TasksStatusCountsRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.TasksSummaryList]
func (s *Server) TasksSummaryList(ctx context.Context, request api.TasksSummaryListRequestObject) (api.TasksSummaryListResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("TasksSummaryList")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.TasksSummaryListResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.TokenCreate]
func (s *Server) TokenCreate(ctx context.Context, request api.TokenCreateRequestObject) (api.TokenCreateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("TokenCreate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.TokenCreateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.TrashCreate]
func (s *Server) TrashCreate(ctx context.Context, request api.TrashCreateRequestObject) (api.TrashCreateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("TrashCreate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.TrashCreateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.TrashList]
func (s *Server) TrashList(ctx context.Context, request api.TrashListRequestObject) (api.TrashListResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("TrashList")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.TrashListResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.UiSettingsCreate]
func (s *Server) UiSettingsCreate(ctx context.Context, request api.UiSettingsCreateRequestObject) (api.UiSettingsCreateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("UiSettingsCreate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.UiSettingsCreateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.UiSettingsRetrieve]
func (s *Server) UiSettingsRetrieve(ctx context.Context, request api.UiSettingsRetrieveRequestObject) (api.UiSettingsRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("UiSettingsRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.UiSettingsRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.UsersCreate]
func (s *Server) UsersCreate(ctx context.Context, request api.UsersCreateRequestObject) (api.UsersCreateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("UsersCreate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.UsersCreateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.UsersDeactivateTotpCreate]
func (s *Server) UsersDeactivateTotpCreate(ctx context.Context, request api.UsersDeactivateTotpCreateRequestObject) (api.UsersDeactivateTotpCreateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("UsersDeactivateTotpCreate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.UsersDeactivateTotpCreateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.UsersDestroy]
func (s *Server) UsersDestroy(ctx context.Context, request api.UsersDestroyRequestObject) (api.UsersDestroyResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("UsersDestroy")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.UsersDestroyResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.UsersList]
func (s *Server) UsersList(ctx context.Context, request api.UsersListRequestObject) (api.UsersListResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("UsersList")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.UsersListResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.UsersPartialUpdate]
func (s *Server) UsersPartialUpdate(ctx context.Context, request api.UsersPartialUpdateRequestObject) (api.UsersPartialUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("UsersPartialUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.UsersPartialUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.UsersRetrieve]
func (s *Server) UsersRetrieve(ctx context.Context, request api.UsersRetrieveRequestObject) (api.UsersRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("UsersRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.UsersRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.UsersUpdate]
func (s *Server) UsersUpdate(ctx context.Context, request api.UsersUpdateRequestObject) (api.UsersUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("UsersUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.UsersUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.WorkflowActionsCreate]
func (s *Server) WorkflowActionsCreate(ctx context.Context, request api.WorkflowActionsCreateRequestObject) (api.WorkflowActionsCreateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("WorkflowActionsCreate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.WorkflowActionsCreateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.WorkflowActionsDestroy]
func (s *Server) WorkflowActionsDestroy(ctx context.Context, request api.WorkflowActionsDestroyRequestObject) (api.WorkflowActionsDestroyResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("WorkflowActionsDestroy")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.WorkflowActionsDestroyResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.WorkflowActionsList]
func (s *Server) WorkflowActionsList(ctx context.Context, request api.WorkflowActionsListRequestObject) (api.WorkflowActionsListResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("WorkflowActionsList")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.WorkflowActionsListResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.WorkflowActionsPartialUpdate]
func (s *Server) WorkflowActionsPartialUpdate(ctx context.Context, request api.WorkflowActionsPartialUpdateRequestObject) (api.WorkflowActionsPartialUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("WorkflowActionsPartialUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.WorkflowActionsPartialUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.WorkflowActionsRetrieve]
func (s *Server) WorkflowActionsRetrieve(ctx context.Context, request api.WorkflowActionsRetrieveRequestObject) (api.WorkflowActionsRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("WorkflowActionsRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.WorkflowActionsRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.WorkflowActionsUpdate]
func (s *Server) WorkflowActionsUpdate(ctx context.Context, request api.WorkflowActionsUpdateRequestObject) (api.WorkflowActionsUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("WorkflowActionsUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.WorkflowActionsUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.WorkflowTriggersCreate]
func (s *Server) WorkflowTriggersCreate(ctx context.Context, request api.WorkflowTriggersCreateRequestObject) (api.WorkflowTriggersCreateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("WorkflowTriggersCreate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.WorkflowTriggersCreateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.WorkflowTriggersDestroy]
func (s *Server) WorkflowTriggersDestroy(ctx context.Context, request api.WorkflowTriggersDestroyRequestObject) (api.WorkflowTriggersDestroyResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("WorkflowTriggersDestroy")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.WorkflowTriggersDestroyResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.WorkflowTriggersList]
func (s *Server) WorkflowTriggersList(ctx context.Context, request api.WorkflowTriggersListRequestObject) (api.WorkflowTriggersListResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("WorkflowTriggersList")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.WorkflowTriggersListResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.WorkflowTriggersPartialUpdate]
func (s *Server) WorkflowTriggersPartialUpdate(ctx context.Context, request api.WorkflowTriggersPartialUpdateRequestObject) (api.WorkflowTriggersPartialUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("WorkflowTriggersPartialUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.WorkflowTriggersPartialUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.WorkflowTriggersRetrieve]
func (s *Server) WorkflowTriggersRetrieve(ctx context.Context, request api.WorkflowTriggersRetrieveRequestObject) (api.WorkflowTriggersRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("WorkflowTriggersRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.WorkflowTriggersRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.WorkflowTriggersUpdate]
func (s *Server) WorkflowTriggersUpdate(ctx context.Context, request api.WorkflowTriggersUpdateRequestObject) (api.WorkflowTriggersUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("WorkflowTriggersUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.WorkflowTriggersUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.WorkflowsCreate]
func (s *Server) WorkflowsCreate(ctx context.Context, request api.WorkflowsCreateRequestObject) (api.WorkflowsCreateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("WorkflowsCreate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.WorkflowsCreateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.WorkflowsDestroy]
func (s *Server) WorkflowsDestroy(ctx context.Context, request api.WorkflowsDestroyRequestObject) (api.WorkflowsDestroyResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("WorkflowsDestroy")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.WorkflowsDestroyResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.WorkflowsList]
func (s *Server) WorkflowsList(ctx context.Context, request api.WorkflowsListRequestObject) (api.WorkflowsListResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("WorkflowsList")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.WorkflowsListResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.WorkflowsPartialUpdate]
func (s *Server) WorkflowsPartialUpdate(ctx context.Context, request api.WorkflowsPartialUpdateRequestObject) (api.WorkflowsPartialUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("WorkflowsPartialUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.WorkflowsPartialUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.WorkflowsRetrieve]
func (s *Server) WorkflowsRetrieve(ctx context.Context, request api.WorkflowsRetrieveRequestObject) (api.WorkflowsRetrieveResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("WorkflowsRetrieve")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.WorkflowsRetrieveResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.WorkflowsUpdate]
func (s *Server) WorkflowsUpdate(ctx context.Context, request api.WorkflowsUpdateRequestObject) (api.WorkflowsUpdateResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("WorkflowsUpdate")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.WorkflowsUpdateResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

func safeCast[T any](v reflect.Value, vNil T) T {
	vInterface := v.Interface()
	if vInterface == nil {
		return vNil
	}
	return vInterface.(T)
}

func (s *Server) setupHttpServer(baseURL string, baseRouter api.ServeMux, middlewares ...api.MiddlewareFunc) {
	strictHandlerMiddlewares := []api.StrictMiddlewareFunc{
		s.logOperationMiddleware,
	}
	strictHandlerOptions := api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  s.errorHandler,
		ResponseErrorHandlerFunc: s.errorHandler,
	}
	strictHandler := api.NewStrictHandlerWithOptions(s, strictHandlerMiddlewares, strictHandlerOptions)
	handlerOptions := api.StdHTTPServerOptions{
		BaseURL:          baseURL,
		BaseRouter:       baseRouter,
		Middlewares:      middlewares,
		ErrorHandlerFunc: s.errorHandler,
	}
	handler := api.HandlerWithOptions(strictHandler, handlerOptions)
	s.httpServer = &http.Server{
		Handler: handler,
	}
}

func (s *Server) logOperationMiddleware(f api.StrictHandlerFunc, operationID string) api.StrictHandlerFunc {
	s.logger.Info("mock call", slog.String("operation", operationID))
	return f
}

func (s *Server) errorHandler(w http.ResponseWriter, r *http.Request, err error) {
	s.logger.Error("mock handler failure", slog.String("url", r.URL.String()), slog.Any("err", err))
	w.WriteHeader(http.StatusInternalServerError)
}

func (s *Server) listenAndServe() {
	s.logger.Info("http server starting...")
	err := s.httpServer.Serve(s.httpListener)
	if !errors.Is(err, http.ErrServerClosed) {
		s.logger.Error("http server failure", slog.Any("err", err))
		return
	}
	s.logger.Info("http server stopped")
}
