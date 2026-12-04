package apitokens

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Credentials struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Credentials) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email,
			rule.Required.Message("Informe seu e-mail."),
			rule.Email.Message("Informe um e-mail válido."),
		),
		rule.Field(&f.Password, rule.Required.Message("Informe sua senha.")),
	)
}

// User é o guard da API: lê o Bearer token e acha o dono pelo hash.
func User(r *web.Request) (*models.User, error) {
	token := r.BearerToken()
	if token == "" {
		return nil, nil
	}

	user, err := model.Query[models.User]().Where("api_token", "=", hashToken(token)).First(r)

	return auth.Found(&user, err)
}

// shortcut: um token por usuário (emitir outro revoga o anterior); tabela de tokens se precisar de vários dispositivos.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Credentials]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.Invalid("email", "E-mail ou senha incorretos.")
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return web.Fail(err)
	}
	token := hex.EncodeToString(raw)
	hashed := hashToken(token)
	user.APIToken = &hashed

	if err := model.Save(r, user); err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]string{"token": token})
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}
