package http

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
)

const maxJSONRequestBytes = 1 << 20

var errUnsupportedJSONMediaType = errors.New("content type must be application/json")

func decodeJSONRequest(response http.ResponseWriter, request *http.Request, target any) error {
	mediaType, _, err := mime.ParseMediaType(request.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		return errUnsupportedJSONMediaType
	}

	decoder := json.NewDecoder(http.MaxBytesReader(response, request.Body, maxJSONRequestBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("request body must contain a single JSON object")
		}
		return err
	}
	return nil
}

func writeJSONRequestError(response http.ResponseWriter, err error) {
	var maxBytesError *http.MaxBytesError
	switch {
	case errors.Is(err, errUnsupportedJSONMediaType):
		writeProblem(response, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "Tipo de mídia não suportado", "")
	case errors.As(err, &maxBytesError):
		writeProblem(response, http.StatusRequestEntityTooLarge, "REQUEST_TOO_LARGE", "Requisição muito grande", "")
	default:
		writeProblem(response, http.StatusBadRequest, "INVALID_REQUEST", "Requisição inválida", err.Error())
	}
}
