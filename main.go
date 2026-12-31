package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"go-web-starter-kit/internal/application"
	"go-web-starter-kit/internal/infrastructure/database/postgres"
	web "go-web-starter-kit/internal/infrastructure/http"
	"go-web-starter-kit/internal/infrastructure/security"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

// main executa a inicialização e encerra o processo se alguma etapa obrigatória falhar.
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// run: carrega configuração; conecta ao banco; monta as implementações concretas;
// registra o servidor HTTP; e encerra com segurança ao receber sinal do sistema.
func run() error {
	// Carrega .env quando existir sem sobrescrever variáveis já configuradas no ambiente.
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("carregar arquivo .env: %w", err)
	}

	// Valida configurações obrigatórias e escolhe a porta padrão se PORT estiver vazia.
	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		return errors.New("DATABASE_URL não foi definida")
	}
	sessionSecret := os.Getenv("SESSION_SECRET")
	if len(sessionSecret) < 32 {
		return errors.New("SESSION_SECRET precisa ter pelo menos 32 caracteres")
	}

	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}
	if strings.ContainsAny(port, ":/") {
		return errors.New("PORT inválida")
	}

	// Abre o pool PostgreSQL e verifica a conexão antes de aceitar requisições.
	pool, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return fmt.Errorf("abrir conexão com PostgreSQL: %w", err)
	}
	defer pool.Close()

	pingCtx, cancelPing := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelPing()
	if err := pool.PingContext(pingCtx); err != nil {
		return fmt.Errorf("conectar ao PostgreSQL: %w", err)
	}

	// Injeta os adaptadores no núcleo e entrega os casos de uso ao servidor web.
	users := postgres.New(pool)
	auth := application.NewAuth(users, security.Bcrypt{})
	handler, err := web.New(auth, []byte(sessionSecret), strings.EqualFold(os.Getenv("COOKIE_SECURE"), "true"))
	if err != nil {
		return err
	}

	// Define timeouts e inicia o servidor em uma goroutine para aguardar sinais.
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("Servidor iniciado em http://localhost:%s", port)
		serverErrors <- server.ListenAndServe()
	}()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("servidor HTTP: %w", err)
		}
	case <-signals:
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("encerrar servidor HTTP: %w", err)
		}
	}
	return nil
}
