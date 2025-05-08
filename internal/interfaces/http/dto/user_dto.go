package dto

type ProfileDTO struct {
	FullName     string `json:"fullName" example:"Cliente test"`
	PhoneNumber  string `json:"phoneNumber" example:"16999493490"`
	ImageProfile string `json:"imageProfile" example:"https://code-crafterrs-ecommerce-admin-api.nyc3.cdn.digitaloceanspaces.com/code-crafterrs-ecommerce-admin-api/NavLogo.svg"`
	CNPJ         string `json:"cnpj" example:"4592830172"`
	Address      string `json:"address" example:"Rua Exemplo, 123, Bairro Centro, Cidade Exemplo, Estado, 12345-678"`
}

type CreateUserDTO struct {
	Username string     `json:"username" example:"johndoe"`
	Email    string     `json:"email" example:"johndoe@example.com"`
	Password string     `json:"password" example:"senha123"`
	Profile  ProfileDTO `json:"profile"`
}

type UpdateUserDTO struct {
	Username string     `json:"username" example:"novonome"`
	Email    string     `json:"email" example:"novoemail@example.com"`
	Password string     `json:"password" example:"novasenha"`
	Profile  ProfileDTO `json:"profile"`
}
