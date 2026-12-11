package web

import "net/http"

func NewRouter(gamehandler *GameHandler, authhandler *AuthHandler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /game", gamehandler.Create)
	mux.HandleFunc("POST /game/{uuid}", gamehandler.MakeMove)
	mux.HandleFunc("/auth/signin", authhandler.Register)
	mux.HandleFunc("/auth/signin", authhandler.Authenticate)
	return mux
}
