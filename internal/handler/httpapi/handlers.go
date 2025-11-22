package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"golang.org/x/oauth2"
)

var yandexOAuthConfig = &oauth2.Config{
	ClientID:     os.Getenv("YANDEX_CLIENT_ID"),
	ClientSecret: os.Getenv("YANDEX_CLIENT_SECRET"),
	RedirectURL:  "http://localhost:8080/auth/yandex/callback",
	Scopes:       []string{"login:email"},
	Endpoint: oauth2.Endpoint{
		AuthURL:  "https://oauth.yandex.ru/authorize",
		TokenURL: "https://oauth.yandex.ru/token",
	},
}

func YandexAuth(w http.ResponseWriter, r *http.Request) {
	// Генерируем случайный state для защиты от CSRF
	state := generateRandomState()

	// Сохраняем state в сессии
	http.SetCookie(w, &http.Cookie{
		Name:     "oauth_state",
		Value:    state,
		HttpOnly: true,  // Защита от XSS
		Secure:   false, // Только по HTTPS (в продакшене - обязательно true!)
		Path:     "/",   // Путь действия cookie (для всех путей сайта)
		MaxAge:   3600,  // Время жизни в секундах
	})

	// Формируем URL для авторизации
	url := yandexOAuthConfig.AuthCodeURL(state, oauth2.SetAuthURLParam("force_confirm", "true"))

	// Перенаправляем пользователя на страницу авторизации Yandex
	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

func generateRandomState() string {
	b := make([]byte, 16)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}

func YandexAuthCallback(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Проверяем state для защиты от CSRF
	state := r.URL.Query().Get("state")
	savedState, _ := r.Cookie("oauth_state")

	if state != savedState.Value {
		httpErrorf(w, http.StatusBadRequest, "invalid state")
		return
	}

	code := r.URL.Query().Get("code")
	token, err := yandexOAuthConfig.Exchange(ctx, code)
	if err != nil {
		httpErrorf(w, http.StatusInternalServerError, "can't exchange token: %v", err)
		return
	}

	userInfo, err := getUserInfoYandex(ctx, token)
	if err != nil {
		httpErrorf(w, http.StatusInternalServerError, "can't get info: %v", err)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "auth-data",
		Value:    "some-value", // сюда можно поместить, например, JWT-токен
		HttpOnly: true,
		Secure:   true,
		Path:     "/",
		MaxAge:   3600,
	})

	w.WriteHeader(http.StatusOK)
	// Обычно перенаправляем на страницу вашего сайта
	json.NewEncoder(w).Encode(userInfo)
}

type YandexUserInfo struct {
	ID    string `json:"id"`
	Login string `json:"login"`
	Email string `json:"default_email"`
}

func getUserInfoYandex(ctx context.Context, token *oauth2.Token) (YandexUserInfo, error) {
	client := yandexOAuthConfig.Client(ctx, token)
	resp, err := client.Get("https://login.yandex.ru/info?format=json")
	if err != nil {
		return YandexUserInfo{}, fmt.Errorf("can't get client by token: %w", err)
	}
	defer resp.Body.Close()

	var userInfo YandexUserInfo
	json.NewDecoder(resp.Body).Decode(&userInfo)
	return userInfo, nil
}

func PrivateHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("auth-data")
	if err != nil || cookie.Value == "" {
		w.WriteHeader(http.StatusForbidden)
		return
	}

	// Просим браузер не кешировать страницу
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")

	http.ServeFile(w, r, "files/kitty.webp")
}

func Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     "auth-data",
		Value:    "",
		HttpOnly: true,
		Secure:   true,
		Path:     "/",
		MaxAge:   -1,
	})

	http.Redirect(w, r, "/login", http.StatusTemporaryRedirect)
}

func httpErrorf(w http.ResponseWriter, code int, format string, args ...any) {
	log.Printf(format, args...)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": fmt.Sprintf(format, args...),
	})
}
