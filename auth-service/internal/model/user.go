package model

type User struct {
	Id       string
	Email    string
	Password string
}

func (u *User) GetID() string {
	if u != nil {
		return u.Id
	}
	return ""
}

func (u *User) GetEmail() string {
	if u != nil {
		return u.Email
	}
	return ""
}

func (u *User) GetPassword() string {
	if u != nil {
		return u.Password
	}
	return ""
}
