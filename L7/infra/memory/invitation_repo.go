package memory

import (
	"L7/domain"
	"L7/domain/invitation"
	"sync"
)

type InvitationRepo struct {
	mu    sync.RWMutex
	items map[domain.InvitationID]*invitation.Invitation
}

func NewInvitationRepo() *InvitationRepo {
	return &InvitationRepo{
		items: make(map[domain.InvitationID]*invitation.Invitation),
	}
}

func (r *InvitationRepo) Save(inv *invitation.Invitation) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[inv.ID()] = inv
	return nil
}

func (r *InvitationRepo) FindByID(id domain.InvitationID) (*invitation.Invitation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	inv, ok := r.items[id]
	if !ok {
		return nil, nil
	}
	return inv, nil
}

func (r *InvitationRepo) FindByEventAndEmail(eventID domain.EventID, email string) (*invitation.Invitation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, inv := range r.items {
		if eventID == inv.EventID() && email == inv.Email() {
			return inv, nil
		}
	}
	return nil, nil
}

func (r *InvitationRepo) FindAcceptedByEvent(eventID domain.EventID) ([]*invitation.Invitation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []*invitation.Invitation
	for _, inv := range r.items {
		if inv.EventID() == eventID && inv.Status() == invitation.StatusAccepted {
			result = append(result, inv)
		}
	}
	return result, nil
}
