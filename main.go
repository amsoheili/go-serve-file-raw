package main

import (
	"io"
	"net/http"
	"os"
)

func main() {
	http.Handle("/", http.FileServer(http.Dir("./assets")))
	http.HandleFunc("/dog", handleDog)
	http.ListenAndServe(":8080", nil)
}

func handleDog(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	io.WriteString(w, `<img src="/poodle.jpeg"></img>`)
}

func handleFile(w http.ResponseWriter, r *http.Request) {
	f, err := os.Open("poodle.jpeg")
	defer f.Close()
	if err != nil {
		respond(w, "something went wrong about the file")
		return
	}
	io.Copy(w, f)
}

func respond(w http.ResponseWriter, res string) {
	io.WriteString(w, res)
}
