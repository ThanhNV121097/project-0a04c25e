package collections

import (
	"errors"
	"net/http"

	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/apikit"
	"github.com/ThanhNV121097/project-0a04c25e/backend/internal/upload"
)

// upload keeps a picture for the Admin and answers the address an image field stores.
// The session is checked before the body is read.
func (h *Handler) upload(w http.ResponseWriter, r *http.Request) {
	caller, err := h.Sessions.Caller(r)
	if err != nil {
		failed(w, r, err)
		return
	}
	if e := requireAdmin(caller); e != nil {
		apikit.Write(w, r, e)
		return
	}
	saved, err := h.Store.FromRequest(w, r, "file")
	switch {
	case err == nil:
		apikit.JSON(w, http.StatusCreated, map[string]string{"url": saved.URL})
	case errors.Is(err, upload.ErrTooLarge):
		apikit.Write(w, r, refused("file", "TOO_LONG", "The picture is over 5 MB."))
	case errors.Is(err, upload.ErrType):
		apikit.Write(w, r, refused("file", "INVALID_FORMAT", "Only JPEG, PNG and WebP pictures are accepted."))
	case errors.Is(err, http.ErrMissingFile), errors.Is(err, http.ErrNotMultipart), errors.Is(err, http.ErrMissingBoundary):
		apikit.Write(w, r, refused("file", "REQUIRED", "Send the picture as multipart form field file."))
	default:
		failed(w, r, err)
	}
}
