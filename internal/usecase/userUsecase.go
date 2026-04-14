package usecase

import (
	"belajar-clean-arsitektur/internal/domain"
	"errors"
)

// usecase mengambil kemampuan dari kontrak repository
type userUsecase struct {
	repo domain.UserRepository
}

// inferer interface
func NewUserUsecase(r domain.UserRepository) domain.UserUseCase {
	return &userUsecase{repo: r}
}

// implementasi kontrak
// selalu gunakan kontrak.. jangan menggunakan repo
func (u *userUsecase) Register(user *domain.User) error {
	if user.Username == "" {
		return errors.New("usename kosong")
	}
	if user.Email == "" {
		return errors.New("Email jangan kosong")
	}
	return u.repo.Save(user)
}
func (u *userUsecase) GetProfile(id int) (*domain.User, error) {
	user, err := u.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// Logika pengecekan
	if user == nil {
		return nil, errors.New("user not found")
	}

	return user, nil
}
func (u *userUsecase) UpdateUser(id int, newUser *domain.User) error {
	currentUser, err := u.repo.FindByID(id)
	//
	if err != nil || currentUser == nil {
		return errors.New("user not found")
	}
	// update
	currentUser.Username = newUser.Username
	currentUser.Email = newUser.Email

	//return struct
	return u.repo.Update(currentUser)
}
func (u *userUsecase) RemoveUser(id int) error {
	_, err := u.repo.FindByID(id)
	if err != nil {
		return err
	}
	return u.repo.Delete(id)
}
func (u *userUsecase) GetAllUsers() ([]domain.User, error) {
	return u.repo.FindAll()
}
func (u *userUsecase) TruncateUser() error {
	return u.repo.DeleteAll()
}
