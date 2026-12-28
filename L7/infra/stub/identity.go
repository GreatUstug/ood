package stub

import "L7/domain"

type Identity struct {
	currentUserID domain.UserID
	currentEmail  string
}

func NewIdentity() *Identity {
	return &Identity{}
}

func (i *Identity) SetCurrentUser(id domain.UserID, email string) {
	i.currentUserID = id
	i.currentEmail = email
}

func (i *Identity) CurrentUser() (domain.UserID, string) {
	return i.currentUserID, i.currentEmail
}
