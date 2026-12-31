package web

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go-web-starter-kit/internal/domain"
	"go-web-starter-kit/internal/ports"
)

//go:embed ui/templates/*.html ui/static/*
var assets embed.FS

const (
	sessionCookie = "session"
	csrfCookie    = "csrf_token"
	sessionAge    = 7 * 24 * time.Hour
	maxFormSize   = 1 << 20
)

type Server struct {
	auth          ports.AuthService
	templates     *template.Template
	sessionSecret []byte
	secureCookies bool
}

type page struct {
	Title     string
	Error     string
	CSRFToken string
	User      domain.User
}

// New monta templates, arquivos estáticos, rotas e middlewares; recebe somente o caso de uso
// do núcleo e as opções específicas de sessão do adaptador web.
func New(auth ports.AuthService, sessionSecret []byte, secureCookies bool) (http.Handler, error) {
	if len(sessionSecret) < 32 {
		return nil, errors.New("SESSION_SECRET precisa ter pelo menos 32 caracteres")
	}

	templates, err := template.ParseFS(assets, "ui/templates/*.html")
	if err != nil {
		return nil, fmt.Errorf("carregar templates HTML: %w", err)
	}
	staticFiles, err := fs.Sub(assets, "ui/static")
	if err != nil {
		return nil, fmt.Errorf("carregar arquivos estáticos: %w", err)
	}

	s := &Server{
		auth:          auth,
		templates:     templates,
		sessionSecret: append([]byte(nil), sessionSecret...),
		secureCookies: secureCookies,
	}
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFiles))))
	mux.HandleFunc("GET /{$}", s.home)
	mux.HandleFunc("GET /register", s.registerPage)
	mux.HandleFunc("POST /register", s.register)
	mux.HandleFunc("GET /login", s.loginPage)
	mux.HandleFunc("POST /login", s.login)
	mux.HandleFunc("GET /dashboard", s.dashboard)
	mux.HandleFunc("POST /logout", s.logout)
	return s.securityHeaders(s.csrfProtection(mux)), nil
}

// render monta os dados de página e executa o template base com status HTTP apropriado.
func (s *Server) render(w http.ResponseWriter, r *http.Request, status int, title, pageError string, currentUser domain.User) {
	token, err := r.Cookie(csrfCookie)
	if err != nil {
		http.Error(w, "Token de segurança indisponível. Recarregue a página.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := s.templates.ExecuteTemplate(w, "base", page{
		Title: title, Error: pageError, CSRFToken: token.Value, User: currentUser,
	}); err != nil {
		log.Printf("renderizar template %q: %v", title, err)
	}
}

// home redireciona sessões válidas ao painel e mostra a página inicial a visitantes.
func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.sessionUserID(r); ok {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}
	s.render(w, r, http.StatusOK, "Início", "", domain.User{})
}

// registerPage mostra o formulário de criação de conta.
func (s *Server) registerPage(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, http.StatusOK, "Criar conta", "", domain.User{})
}

// register entrega os dados ao caso de uso, converte erros de domínio em respostas HTTP
// e cria a sessão após o cadastro ser concluído.
func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	created, err := s.auth.Register(
		r.Context(),
		r.FormValue("name"),
		r.FormValue("email"),
		r.FormValue("password"),
	)
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		s.render(w, r, http.StatusUnprocessableEntity, "Criar conta",
			"Informe um nome (até 100 caracteres), e-mail válido e senha de 8 a 72 bytes.", domain.User{})
		return
	case errors.Is(err, domain.ErrEmailExists):
		s.render(w, r, http.StatusConflict, "Criar conta", "Este e-mail já está cadastrado.", domain.User{})
		return
	case err != nil:
		log.Printf("criar usuário: %v", err)
		http.Error(w, "Não foi possível criar a conta.", http.StatusInternalServerError)
		return
	}

	s.setSessionCookie(w, created.ID)
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

// loginPage mostra o formulário de autenticação.
func (s *Server) loginPage(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, http.StatusOK, "Entrar", "", domain.User{})
}

// login envia as credenciais ao núcleo; em sucesso cria a sessão, em falha responde
// com mensagem genérica para não revelar se determinado e-mail existe.
func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	found, err := s.auth.Login(r.Context(), r.FormValue("email"), r.FormValue("password"))
	if errors.Is(err, domain.ErrInvalidCredentials) {
		s.render(w, r, http.StatusUnauthorized, "Entrar", "E-mail ou senha inválidos.", domain.User{})
		return
	}
	if err != nil {
		log.Printf("buscar usuário para login: %v", err)
		http.Error(w, "Não foi possível entrar.", http.StatusInternalServerError)
		return
	}

	s.setSessionCookie(w, found.ID)
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

// dashboard exige sessão válida, busca a conta atual e então mostra o painel.
func (s *Server) dashboard(w http.ResponseWriter, r *http.Request) {
	id, ok := s.sessionUserID(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	currentUser, err := s.auth.User(r.Context(), id)
	if errors.Is(err, domain.ErrNotFound) {
		s.clearSessionCookie(w)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if err != nil {
		log.Printf("buscar usuário da sessão: %v", err)
		http.Error(w, "Não foi possível carregar sua conta.", http.StatusInternalServerError)
		return
	}
	s.render(w, r, http.StatusOK, "Painel", "", currentUser)
}

// logout expira o cookie de sessão e redireciona para a página inicial.
func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	s.clearSessionCookie(w)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// csrfProtection cria token em navegações seguras; em POST limita o corpo e confere
// o token do formulário com o cookie antes de deixar a requisição chegar à rota.
func (s *Server) csrfProtection(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			// Cria o token somente quando o navegador ainda não possui um.
			if _, err := r.Cookie(csrfCookie); err != nil {
				token, tokenErr := randomToken()
				if tokenErr != nil {
					log.Printf("gerar token CSRF: %v", tokenErr)
					http.Error(w, "Não foi possível iniciar a sessão.", http.StatusInternalServerError)
					return
				}
				http.SetCookie(w, &http.Cookie{
					Name: csrfCookie, Value: token, Path: "/", HttpOnly: true,
					Secure: s.secureCookies, SameSite: http.SameSiteStrictMode,
				})
				r.AddCookie(&http.Cookie{Name: csrfCookie, Value: token})
			}
			next.ServeHTTP(w, r)
			return
		}

		if r.Method == http.MethodPost {
			// Limita o corpo antes de interpretar os campos enviados pelo cliente.
			r.Body = http.MaxBytesReader(w, r.Body, maxFormSize)
			if err := r.ParseForm(); err != nil {
				http.Error(w, "Formulário inválido ou muito grande.", http.StatusBadRequest)
				return
			}
			// Bloqueia a requisição quando o token CSRF não coincide com o cookie.
			cookie, err := r.Cookie(csrfCookie)
			if err != nil || !hmac.Equal([]byte(cookie.Value), []byte(r.FormValue("csrf_token"))) {
				http.Error(w, "Token de segurança inválido. Recarregue a página.", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// securityHeaders adiciona políticas defensivas básicas a toda resposta HTTP.
func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}

// setSessionCookie cria os dados de identidade e validade, assina-os e grava o cookie.
func (s *Server) setSessionCookie(w http.ResponseWriter, userID int64) {
	expires := time.Now().Add(sessionAge).Unix()
	payload := fmt.Sprintf("%d:%d", userID, expires)
	encoded := base64.RawURLEncoding.EncodeToString([]byte(payload))
	signature := s.sign(encoded)
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: encoded + "." + signature,
		Path: "/", HttpOnly: true, Secure: s.secureCookies,
		SameSite: http.SameSiteLaxMode, Expires: time.Unix(expires, 0),
		MaxAge: int(sessionAge.Seconds()),
	})
}

// sessionUserID valida a assinatura e a expiração do cookie antes de retornar o ID.
func (s *Server) sessionUserID(r *http.Request) (int64, bool) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return 0, false
	}
	parts := strings.Split(cookie.Value, ".")
	if len(parts) != 2 || !hmac.Equal([]byte(parts[1]), []byte(s.sign(parts[0]))) {
		return 0, false
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return 0, false
	}
	claims := strings.Split(string(payload), ":")
	if len(claims) != 2 {
		return 0, false
	}
	userID, idErr := strconv.ParseInt(claims[0], 10, 64)
	expires, expiryErr := strconv.ParseInt(claims[1], 10, 64)
	if idErr != nil || expiryErr != nil || userID < 1 || time.Now().Unix() >= expires {
		return 0, false
	}
	return userID, true
}

// sign calcula HMAC-SHA256 para que dados do cookie não possam ser adulterados.
func (s *Server) sign(value string) string {
	mac := hmac.New(sha256.New, s.sessionSecret)
	_, _ = mac.Write([]byte(value))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// clearSessionCookie instrui o navegador a remover o cookie de autenticação.
func (s *Server) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: "", Path: "/", HttpOnly: true,
		Secure: s.secureCookies, SameSite: http.SameSiteLaxMode,
		MaxAge: -1, Expires: time.Unix(1, 0),
	})
}

// randomToken cria bytes imprevisíveis e codifica-os para uso em um cookie e formulário.
func randomToken() (string, error) {
	token := make([]byte, 32)
	if _, err := rand.Read(token); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(token), nil
}
