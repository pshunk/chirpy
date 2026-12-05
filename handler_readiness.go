package main

import "net/http"

func handlerReadiness(w http.ResponseWriter, r *http.Request) {
	r.Header.Add("Content-type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(http.StatusText(http.StatusOK)))
}
