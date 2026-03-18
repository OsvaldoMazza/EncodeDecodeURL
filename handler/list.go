package handler

import (
	"MLEncodeDecodeURL/helper"
	"MLEncodeDecodeURL/model"
	"net/http"
)

func List(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		helper.RenderJSON(w, http.StatusMethodNotAllowed, model.Response{Error: "Method not allowed"})
		return
	}
	urls := helper.DB.List()
	helper.RenderJSON(w, http.StatusOK, map[string]interface{}{"urls": urls})
}
