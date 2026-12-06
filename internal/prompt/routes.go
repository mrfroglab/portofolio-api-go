// Package prompt serves the portfolio's public prompt library and admin CRUD.
package prompt

import (
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/mrfroglab/portofolio-api-go/internal/app"
	"github.com/mrfroglab/portofolio-api-go/internal/db"
	"github.com/mrfroglab/portofolio-api-go/internal/httpx"
)

func Register(mux *http.ServeMux, d app.Deps) {
	h := handler{repo: repository{db: d.Pool}}
	mux.HandleFunc("GET /api/prompts", h.list(true))
	mux.Handle("GET /api/prompts/admin-list", d.Guards.AdminOrRead(h.list(false)))
	mux.Handle("POST /api/prompts", d.Guards.AdminOrWrite(h.save(false)))
	mux.Handle("PUT /api/prompts/{id}", d.Guards.AdminOrWrite(h.save(true)))
	mux.Handle("DELETE /api/prompts/{id}", d.Guards.AdminOrWrite(http.HandlerFunc(h.delete)))
}

type handler struct{ repo repository }

func (h handler) list(public bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		items, err := h.repo.list(r.Context(), public)
		if err != nil {
			httpx.ServerError(w, r, "listing prompts", err)
			return
		}
		httpx.JSON(w, http.StatusOK, items)
	}
}

var uploadPath = regexp.MustCompile(`^/assets/uploads/img-[0-9]+-[0-9]+\.(jpg|jpeg|png|gif|webp)$`)

func readFields(w http.ResponseWriter, r *http.Request) (fields, bool) {
	raw, ok := httpx.DecodeObject(w, r)
	if !ok {
		return fields{}, false
	}
	var p fields
	for _, field := range []struct {
		key      string
		dest     *string
		limit    int
		required bool
	}{
		{"title", &p.Title, 120, true},
		{"description", &p.Description, 500, false},
		{"content", &p.Content, 20000, true},
		{"imageUrl", &p.ImageURL, 255, false},
	} {
		if !field.required && !raw.Has(field.key) {
			continue
		}
		value, valid := raw.String(field.key)
		if !valid || strings.ContainsRune(value, 0) || utf8.RuneCountInString(value) > field.limit ||
			(field.required && strings.TrimSpace(value) == "") {
			httpx.Error(w, http.StatusBadRequest, "Kolom "+field.key+" tidak valid.")
			return fields{}, false
		}
		if field.key != "content" {
			value = strings.TrimSpace(value)
		}
		*field.dest = value
	}
	if p.ImageURL != "" && !uploadPath.MatchString(p.ImageURL) {
		httpx.Error(w, http.StatusBadRequest, "Gunakan gambar yang diunggah melalui dashboard.")
		return fields{}, false
	}
	p.Visible = true
	if raw.Has("visible") {
		p.Visible, ok = raw.Bool("visible")
		if !ok {
			httpx.Error(w, http.StatusBadRequest, "Status publikasi tidak valid.")
			return fields{}, false
		}
	}
	return p, true
}

func promptID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil || id <= 0 {
		httpx.Error(w, http.StatusBadRequest, "ID prompt tidak valid.")
		return 0, false
	}
	return int(id), true
}

func (h handler) save(update bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ok := readFields(w, r)
		if !ok {
			return
		}

		var item entry
		var err error
		status := http.StatusCreated
		if update {
			id, ok := promptID(w, r)
			if !ok {
				return
			}
			item, err = h.repo.update(r.Context(), id, p)
			status = http.StatusOK
		} else {
			item, err = h.repo.create(r.Context(), p)
		}
		if writeError(w, r, "saving prompt", err) {
			return
		}
		httpx.JSON(w, status, item)
	}
}

func (h handler) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := promptID(w, r)
	if !ok {
		return
	}
	if writeError(w, r, "deleting prompt", h.repo.delete(r.Context(), id)) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeError(w http.ResponseWriter, r *http.Request, action string, err error) bool {
	if errors.Is(err, db.ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, "Prompt tidak ditemukan.")
	} else if err != nil {
		httpx.ServerError(w, r, action, err)
	}
	return err != nil
}
