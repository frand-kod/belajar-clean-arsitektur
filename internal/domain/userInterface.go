package domain

//User Repo Contracts
type UserRepository interface {
	Save(user *User) error
	FindByID(id int) (*User, error)
	Update(user *User) error
	Delete(id int) error
	FindAll() ([]User, error)
	DeleteAll() error
}

// User Usecase Contracts
type UserUseCase interface {
	Register(user *User) error
	GetProfile(id int) (*User, error)
	UpdateUser(id int, user *User) error
	RemoveUser(id int) error
	GetAllUsers() ([]User, error)
	TruncateUser() error
}
