package main

import (
	"errors"
	"io/fs"
	"net/http"

	"github.com/saharasurfer/dats-escape-gamethon/model/dense"
)

// serveDense computes a round's dense numbers from its recordings and
// team log in dir, on each request, so a live round's numbers are as
// fresh as its recording. The key is "<server>-<round>", as the team log
// is named.
func serveDense(dir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		round, err := dense.ReadRound(dir, r.PathValue("key"))
		switch {
		case errors.Is(err, fs.ErrNotExist):
			http.Error(w, err.Error(), http.StatusNotFound)
		case err != nil:
			http.Error(w, err.Error(), http.StatusInternalServerError)
		default:
			writeJSON(w, round)
		}
	}
}
