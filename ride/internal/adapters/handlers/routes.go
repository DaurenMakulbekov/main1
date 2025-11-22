package handlers

import (
	"net/http"
)

func (hd *handler) Routes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /rides", func(http.ResponseWriter, *http.Request) {
	})
	mux.HandleFunc("POST /rides/{ride_id}/cancel", func(http.ResponseWriter, *http.Request) {
	})

	return mux
}
