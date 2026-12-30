# Go Web Starter Kit

Template para iniciar projetos web acadêmicos com Go, HTML templates, CSS, PostgreSQL e autenticação por e-mail e senha. A arquitetura separa as regras de negócio das tecnologias externas.

## Funcionalidades

- Cadastro, login, painel protegido e logout.
- Senhas protegidas com hash bcrypt.
- Consultas SQL parametrizadas usando `database/sql` e PostgreSQL.
- Cookies de sessão assinados, proteção CSRF e cabeçalhos básicos de segurança.
- Templates e CSS incorporados ao binário.
- O núcleo (`internal/core`) depende somente da biblioteca padrão do Go.

## Estrutura

```text
.
├── main.go              # Inicialização e injeção de dependências
├── internal/
│   ├── core/            # Entidades, portas e casos de uso sem libs externas
│   ├── db/              # Adaptador PostgreSQL e schema.sql
│   ├── hash/            # Adaptador bcrypt
│   └── web/             # Adaptador HTTP, sessões e interface HTML/CSS
├── .env.example
└── go.mod
```

### Direção das dependências

`core` define as interfaces `UserRepo` e `Passwords` e implementa os casos de uso. Os adaptadores `db` e `hash` implementam essas interfaces. `web` chama os casos de uso e `main.go` conecta as implementações concretas. Assim, o núcleo não importa PostgreSQL, bcrypt, HTTP ou bibliotecas externas.

## Preparar depois de instalar o PostgreSQL

1. Crie o banco no terminal do PostgreSQL (`psql`):

   ```sql
   CREATE DATABASE projeto_academico;
   ```

2. Na pasta do projeto, aplique o schema:

   ```powershell
   psql -U postgres -d projeto_academico -f internal/db/schema.sql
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

- Altere telas em `internal/web/ui/templates/base.html` e estilos em `internal/web/ui/static/style.css`.
- Coloque regras de negócio em `internal/core`; mantenha a pasta sem dependências externas.
- Para outra persistência, implemente `core.UserRepo` em um novo adaptador.
- Para outro algoritmo de senha, implemente `core.Passwords` em um adaptador diferente.
- Nunca concatene dados do usuário diretamente em SQL; use parâmetros como `$1`.
