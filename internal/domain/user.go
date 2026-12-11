package domain

type User struct {
	ID           ID
	FirstName    string
	LastName     string
	Email        string
	PasswordHash string
	IsActive     bool
	IsAdmin      bool
	Timestamps
	SoftDelete
}

func (u User) FullName() string {
	if u.FirstName == "" {
		return u.LastName
	}
	if u.LastName == "" {
		return u.FirstName
	}
	return u.FirstName + " " + u.LastName
}

// CanLogin правило: нельзя логиниться, если не активен или удалён.
func (u User) CanLogin() bool {
	return u.IsActive && !u.IsDeleted()
}

// IsSuperAdmin — «поле IsAdmin» + «условие активности».
func (u User) IsSuperAdmin() bool {
	return u.IsAdmin && u.IsActive && !u.IsDeleted()
}
