package main

import (
	"fmt"
	"net/http"
)

func getMessage() string {
	return "Hello! CI/CD Golang dengan GitHub Actions, Docker, dan Docker Hub berhasil!"
}

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, getMessage())
}

func main() {
	http.HandleFunc("/", handler)
	fmt.Println("Server berjalan di http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Error:", err)
	}
}