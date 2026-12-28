package main

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"io"
	"net/url"

	Ozon "Parsik/Sites/Ozon"
	"Parsik/Sites/Wb"
	"database/sql"
	"encoding/json"
	"fmt"
	_ "github.com/mattn/go-sqlite3"
	"log"
	"net/http"
	"strings"
	"text/template"
	"time"
)

type User struct {
	ID       int
	Name     string
	Password string `json:"-"`
	Email    string
	Products string // JSON строка с продуктами
}

func home(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("pars4.html")
	if err != nil {
		http.Error(w, "Ошибка шаблона", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, "")
}

func enableCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			return
		}

		next(w, r)
	}
}

func parseHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	w.Header().Set("Content-Type", "application/json")
	var request struct {
		URL   string
		Email string
	}
	switch r.Method {
	case "GET":
		request.URL = r.URL.Query().Get("url")
	case "POST":
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&request); err != nil {
			http.Error(w, "invalid request", 400)
			return
		}
	default:
		w.WriteHeader(405)
		return
	}
	u, err := url.Parse(request.URL)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
		http.Error(w, "invalid URL", 400)
		return
	}
	var product Ozon.Product
	switch strings.ToLower(u.Hostname()) {
	case "ozon.ru", "www.ozon.ru":
		product, err = Ozon.Fetch(r.Context(), request.URL)
	case "wildberries.ru", "www.wildberries.ru":
		product, err = wb_pars.Fetch(r.Context(), request.URL)
	default:
		http.Error(w, "unsupported store", 400)
		return
	}
	if err != nil {
		http.Error(w, "product unavailable", 502)
		return
	}
	if request.Email != "" {
		if err := saveProduct(db, request.Email, product); err != nil {
			http.Error(w, "cannot save product", 500)
			return
		}
	}
	json.NewEncoder(w).Encode(product)
}

func imageProxyHandler(w http.ResponseWriter, r *http.Request) {
	imageURL := r.URL.Query().Get("url")
	u, err := url.Parse(imageURL)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" || !(strings.HasSuffix(u.Hostname(), ".wb.ru") || strings.HasSuffix(u.Hostname(), ".ozone.ru") || strings.HasSuffix(u.Hostname(), ".wbbasket.ru")) {
		http.Error(w, "URL is required", http.StatusBadRequest)
		return
	}

	client := &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Get(imageURL)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 || !strings.HasPrefix(resp.Header.Get("Content-Type"), "image/") {
		w.WriteHeader(502)
		return
	}
	w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
	io.Copy(w, io.LimitReader(resp.Body, 10<<20))
}
func passwordDigest(password string, salt []byte) string {
	key, err := pbkdf2.Key(sha256.New, password, salt, 600000, 32)
	if err != nil {
		return ""
	}
	return "pbkdf2:" + base64.RawStdEncoding.EncodeToString(salt) + ":" + base64.RawStdEncoding.EncodeToString(key)
}
func validPassword(password, stored string) bool {
	if !strings.HasPrefix(stored, "pbkdf2:") {
		return subtle.ConstantTimeCompare([]byte(password), []byte(stored)) == 1
	}
	parts := strings.Split(stored, ":")
	if len(parts) != 3 {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[1])
	return err == nil && len(salt) == 16 && subtle.ConstantTimeCompare([]byte(passwordDigest(password, salt)), []byte(stored)) == 1
}
func registerHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	var user struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	if user.Password == "" || user.Email == "" {
		http.Error(w, "missing credentials", 400)
		return
	}
	salt := make([]byte, 16)
	rand.Read(salt)
	hashedPassword := passwordDigest(user.Password, salt)

	_, err := db.Exec("INSERT INTO users (username, email, password) VALUES (?, ?, ?)",
		user.Username, user.Email, hashedPassword)

	if err != nil {
		http.Error(w, "User already exists", http.StatusConflict)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func loginHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	var credentials struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&credentials); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	var user User
	err := db.QueryRow("SELECT id, username, email, password, products FROM users WHERE email = ?",
		credentials.Email).Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.Products)

	if err != nil {
		http.Error(w, "User not found", http.StatusUnauthorized)
		return
	}

	if !validPassword(credentials.Password, user.Password) {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	if !strings.HasPrefix(user.Password, "pbkdf2:") {
		salt := make([]byte, 16)
		rand.Read(salt)
		if _, err := db.Exec("UPDATE users SET password=? WHERE id=? AND password=?", passwordDigest(credentials.Password, salt), user.ID, user.Password); err != nil {
			http.Error(w, "storage error", 500)
			return
		}
	}
	json.NewEncoder(w).Encode(user)
}

func main() {
	db, err := sql.Open("sqlite3", "db.db")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer db.Close()

	sqlStmt := `
        CREATE TABLE IF NOT EXISTS users (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            username TEXT UNIQUE NOT NULL,
            email TEXT UNIQUE NOT NULL,
            password TEXT NOT NULL,
            products TEXT DEFAULT '[]'
        );
    `
	_, err = db.Exec(sqlStmt)
	if err != nil {
		log.Printf("%q: %s\n", err, sqlStmt)
		return
	}

	http.HandleFunc("/", home)
	http.HandleFunc("/parse", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		parseHandler(w, r, db)
	}))
	http.HandleFunc("/image-proxy", imageProxyHandler)
	http.HandleFunc("/register", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		registerHandler(w, r, db)
	}))
	http.HandleFunc("/login", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		loginHandler(w, r, db)
	}))

	log.Print(http.ListenAndServe("127.0.0.1:8092", nil))
}

func saveProduct(db *sql.DB, email string, product Ozon.Product) error {
	data, err := json.Marshal(product)
	if err != nil {
		return err
	}
	result, err := db.Exec(`UPDATE users SET products=json_insert(COALESCE(NULLIF(products,''),'[]'),'$[#]',json(?)) WHERE email=?`, string(data), email)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}
