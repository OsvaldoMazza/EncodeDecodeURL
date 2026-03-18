package handler

import (
	"MLEncodeDecodeURL/helper"
	"MLEncodeDecodeURL/model"
	"net/http"
	"strings"
)

func Delete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		helper.RenderJSON(w, http.StatusMethodNotAllowed, model.Response{Error: "Method not allowed"})
		return
	}

	code := strings.TrimPrefix(r.URL.Path, "/delete/")
	if code == "" {
		helper.RenderJSON(w, http.StatusBadRequest, model.Response{Error: "Invalid code"})
		return
	}

	if ok := helper.DB.Delete(code); ok {
		w.WriteHeader(http.StatusNoContent)
	} else {
		helper.RenderJSON(w, http.StatusNotFound, model.Response{Error: "URL not found"})
	}
}
