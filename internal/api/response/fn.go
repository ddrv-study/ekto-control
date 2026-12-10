package response

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"net/http"
)

func Write(responce http.ResponseWriter, statusCode int, body any, location string) error {
	responce.Header().Set("Content-Type", "application/json")
	if location != "" {
		responce.Header().Set("Location", location)
	}
	responce.WriteHeader(statusCode)

	return json.MarshalWrite(responce, body, jsontext.WithIndent("  "))
}
