package web

import (
	"errors"
	"io"
	"net/http"
)

func readUploadedFile(r *http.Request, field string) ([]byte, string, error) {
	file, header, err := r.FormFile(field)
	if err != nil {
		return nil, "", err
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return nil, "", err
	}

	return data, header.Filename, nil
}

func optionalUploadedFile(r *http.Request, field string) (*struct {
	Name string
	Data []byte
}, error) {
	file, header, err := r.FormFile(field)
	if err != nil {
		if errors.Is(err, http.ErrMissingFile) {
			return nil, nil
		}
		return nil, err
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	return &struct {
		Name string
		Data []byte
	}{Name: header.Filename, Data: data}, nil
}
