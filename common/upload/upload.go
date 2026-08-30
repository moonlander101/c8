package upload

import (
	"errors"
	"io"
	"net/http"
)

const MaxImageUploadBytes = 25 << 20

type File struct {
	Name string
	Data []byte
}

func ReadFile(r *http.Request, field string) (*File, error) {
	file, header, err := r.FormFile(field)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	return &File{Name: header.Filename, Data: data}, nil
}

func ReadOptionalFile(r *http.Request, field string) (*File, error) {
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

	return &File{Name: header.Filename, Data: data}, nil
}

func DetectImageType(data []byte) (string, bool) {
	head := data
	if len(head) > 512 {
		head = head[:512]
	}

	switch http.DetectContentType(head) {
	case "image/png":
		return ".png", true
	case "image/jpeg":
		return ".jpg", true
	case "image/gif":
		return ".gif", true
	case "image/webp":
		return ".webp", true
	default:
		return "", false
	}
}
