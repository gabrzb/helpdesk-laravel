package registrations

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type SignUp struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *SignUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name,
			rule.Required.Message("Informe seu nome."),
			rule.Max(255).Message("O nome pode ter no máximo :max caracteres."),
		),
		rule.Field(&f.Email,
			rule.Required.Message("Informe seu e-mail."),
			rule.Email.Message("Informe um e-mail válido."),
			rule.Max(255).Message("O e-mail pode ter no máximo :max caracteres."),
			model.Unique[models.User]().Message("Já existe uma conta com este e-mail."),
		),
		rule.Field(&f.Password,
			rule.Required.Message("Crie uma senha."),
			rule.Password.Message("A senha precisa ter pelo menos 8 caracteres."),
			hash.Password,
			rule.Confirmed.Message("As senhas não conferem."),
		),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Register")
}

// Só clientes se registram; atendentes são criados por seed ou pelo banco.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: hashed, Role: models.RoleCustomer}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard")
}
