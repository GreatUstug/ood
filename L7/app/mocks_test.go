package app

import (
	"L7/domain"
	"L7/domain/access"
	"L7/domain/discussion"
	"L7/domain/invitation"
)

type mockInvitationRepo struct {
	saved []*invitation.Invitation
	items map[domain.InvitationID]*invitation.Invitation
}

func (m *mockInvitationRepo) Save(inv *invitation.Invitation) error {
	if m.items == nil {
		m.items = make(map[domain.InvitationID]*invitation.Invitation)
	}
	m.items[inv.ID()] = inv
	m.saved = append(m.saved, inv)
	return nil
}
func (m *mockInvitationRepo) FindByID(id domain.InvitationID) (*invitation.Invitation, error) {
	inv, ok := m.items[id]
	if !ok {
		return nil, nil
	}
	return inv, nil
}
func (m *mockInvitationRepo) FindByEventAndEmail(eventID domain.EventID, email string) (*invitation.Invitation, error) {
	for _, inv := range m.items {
		if inv.EventID() == eventID && inv.Email() == email {
			return inv, nil
		}
	}
	return nil, nil
}
func (m *mockInvitationRepo) FindAcceptedByEvent(eventID domain.EventID) ([]*invitation.Invitation, error) {
	var res []*invitation.Invitation
	for _, inv := range m.items {
		if inv.EventID() == eventID && inv.Status() == invitation.StatusAccepted {
			res = append(res, inv)
		}
	}
	return res, nil
}

type mockPublisher struct {
	publishedEventID domain.EventID
	participants     []domain.UserID
}

func (m *mockPublisher) Publish(eventID domain.EventID, participantIDs []domain.UserID) error {
	m.publishedEventID = eventID
	m.participants = participantIDs
	return nil
}

type mockIdentity struct {
	userID domain.UserID
	email  string
}

func (m *mockIdentity) CurrentUser() (domain.UserID, string) {
	return m.userID, m.email
}

func (m *mockIdentity) SetCurrUser(id domain.UserID, email string) {
	m.userID = id
	m.email = email
}

type mockEventQuery struct {
	ref access.EventRef
}

func (m *mockEventQuery) GetEventRef(eventID domain.EventID) (access.EventRef, error) {
	return m.ref, nil
}

type mockDiscussionRepo struct {
	items map[domain.EventID]*discussion.Discussion
}

func (m *mockDiscussionRepo) Save(disc *discussion.Discussion) error {
	m.items[disc.EventID()] = disc
	return nil
}
func (m *mockDiscussionRepo) FindByEvent(eventID domain.EventID) (*discussion.Discussion, error) {
	disc, ok := m.items[eventID]
	if !ok {
		return nil, nil
	}
	return disc, nil
}
