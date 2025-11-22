# OAuth за 15 минут: Добавляем «Войти через...» в свой проект

> Или как делегировать авторизацию профессионалам

## Введение

Помните времена, когда каждый сайт требовал создать новый аккаунт? Придумать пароль, подтвердить email, запомнить логин... А потом через месяц — кнопка "забыли пароль?". Знакомо?

Сегодня пользователи ожидают увидеть кнопку "Войти через ...". Это удобно, быстро и безопасно. И если вы разработчик, который до сих пор не добавил OAuth в свой проект, эта статья для вас.

Я покажу, как за пару десятков минут интегрировать OAuth 2.0 в ваше приложение на Go.

## Немного теории: OAuth 2.0

Прежде чем писать код, давайте быстро разберемся, что такое OAuth 2.0 и почему он вам нужен.

### Что такое OAuth 2.0?

OAuth 2.0 — это не протокол аутентификации (определения личности), а протокол **авторизации** (выдачи прав). Его задача — позволить одному приложению получить ограниченный доступ к данным пользователя на другом сервисе **без передачи пароля**.

### Основные участники процесса

- **Resource Owner** (Владелец ресурса) — это пользователь
- **Client** (Клиент) — ваше приложение
- **Authorization Server** (Сервер авторизации) — Google, Яндекс, VK и т.д.
- **Resource Server** (Сервер ресурсов) — API, где хранятся данные пользователя

В статье в качестве сервера авторизации я буду использовать Яндекс (почему бы и нет?).
Алгоритм подключения других провайдеров моментами может отличаться, но поняв сам процесс, разобраться в новом провайдере не 
составит большого труда.

### Как это работает
1. Пользователь нажимает "Войти через Яндекс" в вашем приложении
2. Ваше приложение перенаправляет пользователя на страницу авторизации Yandex
3. Пользователь авторизуется и разрешает доступ к своим данным
4. Yandex перенаправляет пользователя обратно в ваше приложение с **кодом авторизации**
5. Ваше приложение обменивает этот код на **access token** (токен доступа)
6. С помощью токена вы запрашиваете данные пользователя из API

Звучит сложно? На практике это всего несколько строк кода!

## Пишем код

### Шаг 0: Настройка окружения

Установим зависимости:

```bash
go get golang.org/x/oauth2
```

**Почему именно эти библиотеки?**
- `golang.org/x/oauth2` — официальная библиотека от команды Go для работы с OAuth 2.0

### Шаг 1: Регистрация приложения у провайдера

Прежде чем писать код, нужно зарегистрировать ваше приложение у OAuth-провайдера.

#### Регистрация приложения

1. Переходим в [Yandex OAuth](https://oauth.yandex.ru/)
2. Создаем новое приложение
5. Выбираем тип приложения: **Для авторизации пользователей**. Далее вам предложат пройти верификацию, этот шаг необязателен,
поэтому сейчас мы его пропустим
6. Заполняем:
   - **Название вашего сервиса:** Любое название (например, "My App OAuth")
   - **Иконка**: Иконка вашего приложения
   - **Почта**: Email, куда провайдер будет использовать для отправки вам различных уведомлений
   - **Платформы приложений**: в нашем случае, Веб-севрисы
   - **RedirectURI**: `http://localhost:8080/auth/yandex/callback`. В будущем мы напишем для него обработчик
   - **Suggest Hostname**: При локальной разработке он нам не нужен, но для использования в продакшене следует указать хост вашего сайта (где будет кнопка авторизации)  В будущем этот URL мы
   - **Права доступа к данным пользователей**: выбираем данные, которые будут доступны нашему серверу после успешной авторизации. Пользователь, нажимая авторизоваться, будет видеть, что
мы у него запрашиваем. Сейчас выберем базовый минимум - доступ к адресу электронной почты
7. Видим превью окошка с авторизацей и если все ок, нажимаем "Создать приложение". Получаем поля, которые понадобятся нам в коде:
   - **Client ID** 
   - **Client Secret**

**Важно:** Client Secret — это секретный ключ. Никогда не коммитьте его в публичный репозиторий!

### Шаг 2: Настраиваем OAuth в коде

Предполагается, что у вас уже реализован сервер, а в качестве примера я буду использовать HTTP-сервер стандартной библиотеки.

```go
package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/auth/yandex/callback", authCallbackHandler)
	http.HandleFunc("/auth/yandex", authHandler)

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatalf("can't run server: %v", err)
	}

	fmt.Println("Сервер запущен на http://localhost:8080")
}
```

Для работы авторизации базово нам нужно 2 обработчика и oauth2 конфиг, я поместил их в пакет httpapi
```go
package httpapi

import (
	"net/http"
	"os"

	"golang.org/x/oauth2"
)

var yandexOAuthConfig = &oauth2.Config{
	ClientID:     os.Getenv("YANDEX_CLIENT_ID"),
	ClientSecret: os.Getenv("YANDEX_CLIENT_SECRET"),
	RedirectURL:  "http://localhost:8080/auth/yandex/callback",
	Scopes:       []string{"login:email", "login:info"},
	Endpoint: oauth2.Endpoint{
		AuthURL:  "https://oauth.yandex.ru/authorize",
		TokenURL: "https://oauth.yandex.ru/token",
	},
}
```

**Разберем, что здесь происходит:**

**OAuth Config:** Создаем конфигурацию для провайдера
- `ClientID` и `ClientSecret` — ваши credentials, полученные ранее. Я тяну их из переменных окружения
- `RedirectURL` — куда провайдер вернет пользователя (тот самый RedirectURI, который мы указали ранее)
- `Scopes` — какие данные мы запрашиваем (email, профиль и т.д.)
- `Endpoint` — URL'ы для авторизации и обмена токена

### Шаг 3: Реализуем обработчики

#### Обработчик начала авторизации

```go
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
    url := yandexOAuthConfig.AuthCodeURL(state)
    
    // Перенаправляем пользователя на страницу авторизации Yandex
    http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

func generateRandomState() string {
    b := make([]byte, 16)
    rand.Read(b)
    return fmt.Sprintf("%x", b)
}
```

**Что здесь важно:**
- **State** — это защита от CSRF-атак. Мы генерируем случайную строку, сохраняем ее в cookie и проверяем при возврате

#### Обработчик callback

```go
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
```

**Пошагово что происходит:**

1. **Проверяем state** — защита от CSRF
2. **Получаем код** из query параметров
3. **Обмениваем код на токен** — здесь происходит магия OAuth
4. **Запрашиваем данные пользователя** из Yandex API
5. **Возвращаем результат** — в реальном приложении здесь создается сессия. 
Например, генерируется JWT токен и устанавливается в Cookie. Для простоты, мы просто установим заглушку в Cookie, 
наличие которой будет означать, что пользователь авторизован


#### Главная страница с кнопкой входа
Добавим страницу авторизации и обработчик для ее отображения в `main.go`

```go
http.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
    http.ServeFile(w, r, "files/auth.html")
})
```

Создаем папку `files` и файл `templates/auth.html`:

```html
<!DOCTYPE html>
<html lang="RU-ru">
<head>
    <title>OAuth Demo</title>
    <style>
        body {
            font-family: Arial, sans-serif;
            max-width: 600px;
            margin: 50px auto;
            padding: 20px;
        }
        .login-btn {
            display: block;
            width: 100%;
            padding: 15px;
            margin: 10px 0;
            font-size: 16px;
            cursor: pointer;
            border: none;
            border-radius: 5px;
            text-decoration: none;
            text-align: center;
            color: white;
        }
        .yandex { background-color: #fc0; color: black; }
        .login-btn:hover { opacity: 0.9; }
    </style>
</head>
<body>
<h1>Добро пожаловать!</h1>
<p>Выберите способ входа:</p>

<a href="/auth/yandex" class="login-btn yandex">
    Войти через Яндекс
</a>

</body>
</html>
```

#### Приватноая страница
Чтобы убедиться, что наш механизм работает, создадим простой обработчик **/private**, отдающий файл с картинкой, НО только 
авторизованным пользователям:

```go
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
```

Вуаля! Мы сделали простую проверку наличия куки, которую проставляет обработчик успешной авторизации. Отсутствие такой куки
будет означать, что пользователь не был авторизован.
В реальном приложении, конечно, проверка была бы сложнее и происходила бы скорее всего на каком-нибудь Nginx или в middleware слое.
Но это уже тема для отдельной статьи

### Выход и выбор другого аккаунта
У вас может возникнуть закономерный вопрос: если пользователь авторизовался и позже он надумает сменить аккаунт, как же ему быть?
Ответ прост — давайте добавим возможность разлогиниться!

Только вот в случае с Yandex OAuth, все не так просто и API провайдрера не предоставляет отдельного endpoint'а на logout. Поэтому, поступим хитрее:
каждый раз, когда пользователь будет вызывать метод авторизации, будем давать ему возможность выбора аккаунта.

Такое решение никак не мешает уже авторизованному пользователю, так как наше приложение будет понимать, что он авторизован и не 
будет вести его на **/auth**). А вот когда пользователь захочет выйти, удалим наши авторизационные данные и поведем его на повторную авторизацию с 
выбором аккаунта.

Для этого в методе `YandexAuth` добавим опицию, позволяющую указать провайдеру, что мы хотим потребовать от пользователя подтверждение пользователя
```go
// Формируем URL для авторизации
url := yandexOAuthConfig.AuthCodeURL(state, oauth2.SetAuthURLParam("force_confirm", "true"))
```

И создадим обработчик, удаляющий нашу авторизационную куку и ведущий на страницу */login*
```go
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
```

## Результат
Теперь мы готовы посмотреть, что получилось:

1) Запускаем сервер
2) Открываем браузер: `http://localhost:8080/login`
3) Нажимаем на кнопку входа и проходим авторизацию. Если все сделано правильно, вы увидите JSON с данными пользователя!
4) Проверяем, что картинка по адресу `http://localhost:8080/private` нам доступна
5) Выходим: `http://localhost:8080/logout`
6) Проверяем, что картинка по адресу `http://localhost:8080/private` больше недоступна
7) И мы снова можем авторизоваться через `http://localhost:8080/login`

Теперь, вы знаете как буквально за пару минут добавить авторизацию в свой проект и сделать жизнь пользователей лучше!

В продолжении этой статьи, я планирую рассказать про дальнейшую настройку на стороне сервера, а именно — про использование
JWT для аутентификации пользователя и про проверку авторизационной куки на Nginx. 

Полный код ждет вас в [репозитории](https://github.com/DmitySH/oauth-demo)

## Полезные ссылки
- [OAuth 2.0 RFC 6749](https://datatracker.ietf.org/doc/html/rfc6749) — официальная спецификация
- [golang.org/x/oauth2](https://pkg.go.dev/golang.org/x/oauth2) — документация библиотеки
- [OAuth 2.0 Playground](https://www.oauth.com/playground/) — интерактивная песочница
- [Auth0 Blog](https://auth0.com/blog/oauth2-best-practices/) — best practices

---

#go #golang #oauth #oauth2 #authentication #authorization #security #tutorial #backend #webdev
