package handler

import (
	"MLEncodeDecodeURL/helper"
	"MLEncodeDecodeURL/model"
	"encoding/json"
	"net/http"
)

func Encode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req model.Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.URLs) == 0 {
		helper.RenderJSON(w, http.StatusBadRequest, model.Response{Error: "Invalid request: urls array is required"})
		return
	}

	results := make([]model.URLResponse, 0, len(req.URLs))

	for _, urlItem := range req.URLs {
		if urlItem == "" {
			results = append(results, model.URLResponse{
				Error: "Invalid URL: URL cannot be empty",
			})
			continue
		}

		id := helper.DB.Counter.Add(1)
		code := helper.Base62Encode(id)

		helper.DB.Set(code, urlItem)

		results = append(results, model.URLResponse{
			ShortURL: "http://localhost:8080/me.li/" + code,
		})
	}

	helper.RenderJSON(w, http.StatusCreated, model.Response{Results: results})
}
