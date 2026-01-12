package main

import "net/http"

func main() {
	serveM := http.NewServeMux()
	serveM.Handle("/", http.FileServer(http.Dir(".")))
	serveS := &http.Server{
		Addr:    ":8080",
		Handler: serveM,
	}

	serveS.ListenAndServe()
}
