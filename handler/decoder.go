package handler

import (
	"MLEncodeDecodeURL/helper"
	"MLEncodeDecodeURL/model"
	"net/http"
	"strings"
)

const ShortLen = 6

func Decode(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimPrefix(r.URL.Path, "/me.li/")

	if len(code) != ShortLen {
		helper.RenderJSON(w, http.StatusBadRequest, model.Response{Error: "Invalid code length"})
		return
	}

	if longURL, ok := helper.DB.Get(code); ok {
		http.Redirect(w, r, longURL, http.StatusFound)
	} else {
		helper.RenderJSON(w, http.StatusNotFound, model.Response{Error: "URL not found"})
	}
}
