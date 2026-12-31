# Go Web Starter Kit

Template para iniciar projetos web acadêmicos com Go, HTML templates, CSS, PostgreSQL e autenticação por e-mail e senha. A arquitetura separa as regras de negócio das tecnologias externas.

## Funcionalidades

- Cadastro, login, painel protegido e logout.
- Senhas protegidas com hash bcrypt.
- Consultas SQL parametrizadas usando `database/sql` e PostgreSQL.
- Cookies de sessão assinados, proteção CSRF e cabeçalhos básicos de segurança.
- Templates e CSS incorporados ao binário.
- As entidades e regras puras ficam em `internal/domain`.
- Os casos de uso ficam em `internal/application`.
- Os contratos ficam em `internal/ports`.
- Banco, segurança e HTTP ficam em `internal/infrastructure`.

## Estrutura

```text
.
├── main.go              # Inicialização e injeção de dependências
├── internal/
│   ├── domain/                           # Entidades e regras de negócio puras
│   ├── application/                      # Casos de uso
│   ├── ports/                            # Interfaces/contratos
│   └── infrastructure/
│       ├── database/postgres/            # Adaptador PostgreSQL e schema.sql
│       ├── security/                     # Adaptador bcrypt
│       └── http/                         # Adaptador HTTP e interface HTML/CSS
├── .env.example
└── go.mod
```

### Direção das dependências

`application` implementa os casos de uso com base em entidades do `domain` e interfaces do `ports`. Os adaptadores em `infrastructure` implementam ou consumem esses contratos. `main.go` conecta as implementações concretas na inicialização.

## Preparar depois de instalar o PostgreSQL

1. Crie o banco no terminal do PostgreSQL (`psql`):

   ```sql
   CREATE DATABASE projeto_academico;
   ```

2. Na pasta do projeto, aplique o schema:

   ```powershell
   psql -U postgres -d projeto_academico -f internal/infrastructure/database/postgres/schema.sql
   ```

3. Crie a configuração local e ajuste a URL com seu usuário e senha:

   ```powershell
   Copy-Item .env.example .env
   ```

4. Gere uma chave aleatória para sessões e substitua `SESSION_SECRET` no `.env`:

   ```powershell
   $bytes = New-Object byte[] 32
   [Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($bytes)
   [Convert]::ToBase64String($bytes)
   ```

5. Inicie o servidor:

   ```powershell
   go run .
   ```

   Acesse `http://localhost:8080`. `.env` é carregado automaticamente e não deve ser enviado ao Git.

## Configuração

| Variável | Obrigatória | Descrição |
|---|---:|---|
| `DATABASE_URL` | Sim | URL de conexão PostgreSQL |
| `SESSION_SECRET` | Sim | Chave de sessão com pelo menos 32 caracteres |
| `PORT` | Não | Porta HTTP; padrão `8080` |
| `COOKIE_SECURE` | Não | Defina `true` quando servir a aplicação via HTTPS |

Para desenvolvimento local, o exemplo usa `sslmode=disable` e `COOKIE_SECURE=false`. Em produção, use HTTPS e uma conexão PostgreSQL protegida.

## Testes

```powershell
go test ./...
go vet ./...
```

## Adaptar para outro projeto

- Altere telas em `internal/infrastructure/http/ui/templates/base.html` e estilos em `internal/infrastructure/http/ui/static/style.css`.
- Coloque entidades e erros em `internal/domain`; mantenha essa pasta sem dependências externas.
- Coloque casos de uso em `internal/application`.
- Defina interfaces em `internal/ports`.
- Para outra persistência, implemente `ports.UserRepository` em um novo adaptador.
- Para outro algoritmo de senha, implemente `ports.PasswordHasher` em um adaptador diferente.
- Nunca concatene dados do usuário diretamente em SQL; use parâmetros como `$1`.
