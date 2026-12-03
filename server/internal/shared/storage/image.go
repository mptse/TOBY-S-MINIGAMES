package storage

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
)

const MaxImageDimension = 4096

var allowedImageMIMEs = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/webp": ".webp",
}

// ValidatedImage contiene los bytes, el MIME detectado por magic bytes y la extension segura.
type ValidatedImage struct {
	Data        []byte
	ContentType string
	Extension   string
}

// ErrImageValidation distingue errores de validacion del archivo de imagen de fallos internos de lectura.
type ErrImageValidation struct {
	Message string
	Detail  string
}

func (e *ErrImageValidation) Error() string {
	return e.Message + ": " + e.Detail
}

// ReadAndValidateImage lee de forma acotada una imagen, valida su MIME real y verifica su cabecera/dimensiones.
func ReadAndValidateImage(r io.Reader, reportedSize, maxBytes int64) (*ValidatedImage, error) {
	if r == nil || reportedSize <= 0 {
		return nil, &ErrImageValidation{Message: "invalid image file", Detail: "file must not be empty"}
	}
	if reportedSize > maxBytes {
		return nil, &ErrImageValidation{
			Message: "image exceeds maximum size",
			Detail:  fmt.Sprintf("maximum allowed size is %dMB", maxBytes/(1024*1024)),
		}
	}

	data, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("failed to read image stream: %w", err)
	}
	if len(data) == 0 {
		return nil, &ErrImageValidation{Message: "invalid image file", Detail: "file must not be empty"}
	}
	if int64(len(data)) > maxBytes {
		return nil, &ErrImageValidation{
			Message: "image exceeds maximum size",
			Detail:  fmt.Sprintf("maximum allowed size is %dMB", maxBytes/(1024*1024)),
		}
	}

	sniffLen := min(len(data), 512)
	mimeType := http.DetectContentType(data[:sniffLen])
	ext, ok := allowedImageMIMEs[mimeType]
	if !ok {
		return nil, &ErrImageValidation{Message: "unsupported image format", Detail: "allowed formats: png, jpeg, webp"}
	}

	if err := validateImageStructure(mimeType, data); err != nil {
		return nil, &ErrImageValidation{Message: "corrupted or invalid image file", Detail: err.Error()}
	}

	return &ValidatedImage{
		Data:        data,
		ContentType: mimeType,
		Extension:   ext,
	}, nil
}

func validateImageStructure(mimeType string, data []byte) error {
	switch mimeType {
	case "image/png", "image/jpeg":
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return err
		}
		if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > MaxImageDimension || cfg.Height > MaxImageDimension {
			return fmt.Errorf("image dimensions %dx%d out of allowed bounds (1..%d)", cfg.Width, cfg.Height, MaxImageDimension)
		}
		return nil
	case "image/webp":
		if len(data) < 16 || string(data[:4]) != "RIFF" || string(data[8:12]) != "WEBP" {
			return errors.New("invalid webp container header")
		}
		declaredSize := binary.LittleEndian.Uint32(data[4:8])
		if declaredSize < 4 {
			return errors.New("invalid webp riff payload size")
		}
		return nil
	default:
		return errors.New("unsupported image mime type")
	}
}
