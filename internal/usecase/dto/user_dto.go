package dto

type CreateUserInput struct {
	ID    string
	Name  string
	Email string
}

type UserOutput struct {
	ID        string
	Name      string
	Email     string
	CreatedAt string
}
