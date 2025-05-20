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

type CreateManualTimeEntryRequest struct {
	WorkDate    string  `json:"work_date" example:"2021-01-01"`
	Duration    int     `json:"duration" example:"3600"`
	Description string  `json:"description" example:"Descrição da entrada manual"`
	EntityID    *uint64 `json:"entity_id" example:"1"`
	EntityType  *string `json:"entity_type" example:"ponto-hora"`
}

type CreateTrackingRequest struct {
	Description string `json:"description" example:"Descrição da entrada manual"`
}
