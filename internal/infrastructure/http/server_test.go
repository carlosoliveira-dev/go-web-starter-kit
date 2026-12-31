package web

import (
	"bytes"
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// TestTemplatesParseAndRender carrega os templates incorporados e confere o token do form.
func TestTemplatesParseAndRender(t *testing.T) {
	templates, err := template.ParseFS(assets, "ui/templates/*.html")
	if err != nil {
		t.Fatal(err)
	}

	// Renderiza a página de login e verifica que o formulário inclui o CSRF recebido.
	var output bytes.Buffer
	err = templates.ExecuteTemplate(&output, "base", page{
		Title: "Entrar", CSRFToken: "token-de-teste",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), `name="csrf_token" value="token-de-teste"`) {
		t.Fatal("formulário de login não renderizou o token CSRF")
	}
}

// TestSessionCookieSignature aceita sessão íntegra e rejeita alteração no cookie assinado.
func TestSessionCookieSignature(t *testing.T) {
	s := &Server{sessionSecret: []byte(strings.Repeat("s", 32))}
	response := httptest.NewRecorder()
	s.setSessionCookie(response, 42)

	// Reaproveita o cookie emitido em uma requisição e confirma o ID autenticado.
	cookie := response.Result().Cookies()[0]
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.AddCookie(cookie)
	if id, ok := s.sessionUserID(request); !ok || id != 42 {
		t.Fatalf("sessão válida não foi reconhecida: id=%d ok=%t", id, ok)
	}

	// Modifica o conteúdo assinado e verifica que não seja aceito como sessão válida.
	cookie.Value += "alterado"
	request = httptest.NewRequest(http.MethodGet, "/", nil)
	request.AddCookie(cookie)
	if _, ok := s.sessionUserID(request); ok {
		t.Fatal("sessão adulterada foi aceita")
	}
}

// TestCSRFProtection valida a criação do cookie, um POST correspondente e um POST forjado.
func TestCSRFProtection(t *testing.T) {
	s := &Server{}
	protected := s.csrfProtection(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	// A primeira navegação cria e devolve o cookie que os formulários precisam enviar.
	getResponse := httptest.NewRecorder()
	protected.ServeHTTP(getResponse, httptest.NewRequest(http.MethodGet, "/", nil))
	cookies := getResponse.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != csrfCookie {
		t.Fatal("requisição GET não recebeu cookie CSRF")
	}

	// Envia token idêntico em cookie e formulário; o middleware deve liberar a rota.
	form := url.Values{"csrf_token": {cookies[0].Value}}
	postRequest := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(form.Encode()))
	postRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	postRequest.AddCookie(cookies[0])
	postResponse := httptest.NewRecorder()
	protected.ServeHTTP(postResponse, postRequest)
	if postResponse.Code != http.StatusNoContent {
		t.Fatalf("POST com token válido retornou %d", postResponse.Code)
	}

	// Envia um valor diferente no formulário; o middleware deve bloquear a requisição.
	badRequest := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("csrf_token=incorreto"))
	badRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	badRequest.AddCookie(cookies[0])
	badResponse := httptest.NewRecorder()
	protected.ServeHTTP(badResponse, badRequest)
	if badResponse.Code != http.StatusForbidden {
		t.Fatalf("POST com token inválido retornou %d", badResponse.Code)
	}
}
