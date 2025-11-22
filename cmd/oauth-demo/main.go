package main

import (
	"fmt"
	"log"
	"net/http"

	"oauth-demo/internal/handler/httpapi"
)

func main() {
	http.HandleFunc("/auth/yandex", httpapi.YandexAuth)
	http.HandleFunc("/auth/yandex/callback", httpapi.YandexAuthCallback)
	http.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "files/auth.html")
	})
	http.HandleFunc("/private", httpapi.PrivateHandler)
	http.HandleFunc("/logout", httpapi.Logout)

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatalf("can't run server: %v", err)
	}

	fmt.Println("Сервер запущен на http://localhost:8080")
}
