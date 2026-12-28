package contracts

import (
	"L7/domain"
)

type IdentityProvider interface {
	CurrentUser() (domain.UserID, string)
}
