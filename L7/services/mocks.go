package services

import (
	"L7/contracts"
	"L7/domain"
	"L7/domain/access"
	"L7/domain/discussion"
	"L7/domain/invitation"
)

type MockInvitationRepo struct {
	Saved []*invitation.Invitation
	Items map[domain.InvitationID]*invitation.Invitation
}

func (m *MockInvitationRepo) Save(inv *invitation.Invitation) error {
	if m.Items == nil {
		m.Items = make(map[domain.InvitationID]*invitation.Invitation)
	}
	m.Items[inv.ID()] = inv
	m.Saved = append(m.Saved, inv)
	return nil
}

func (m *MockInvitationRepo) FindByID(id domain.InvitationID) (*invitation.Invitation, error) {
	inv, ok := m.Items[id]
	if !ok {
		return nil, nil
	}
	return inv, nil
}

func (m *MockInvitationRepo) FindByEventAndEmail(eventID domain.EventID, email string) (*invitation.Invitation, error) {
	for _, inv := range m.Items {
		if inv.EventID() == eventID && inv.Email() == email {
			return inv, nil
		}
	}
	return nil, nil
}

func (m *MockInvitationRepo) FindAcceptedByEvent(eventID domain.EventID) ([]*invitation.Invitation, error) {
	var res []*invitation.Invitation
	for _, inv := range m.Items {
		if inv.EventID() == eventID && inv.Status() == invitation.StatusAccepted {
			res = append(res, inv)
		}
	}
	return res, nil
}

type MockPublisher struct {
	PublishedEventID domain.EventID
	Participants     []domain.UserID
}

func (m *MockPublisher) Publish(eventID domain.EventID, participantIDs []domain.UserID) error {
	m.PublishedEventID = eventID
	m.Participants = participantIDs
	return nil
}

type MockIdentity struct {
	UserID domain.UserID
	Email  string
}

func (m *MockIdentity) CurrentUser() (domain.UserID, string) {
	return m.UserID, m.Email
}

func (m *MockIdentity) SetCurrentUser(id domain.UserID, email string) {
	m.UserID = id
	m.Email = email
}

type MockEventQuery struct {
	Refs map[domain.EventID]access.EventRef
}

func (m *MockEventQuery) GetEventRef(eventID domain.EventID) (access.EventRef, error) {
	ref, ok := m.Refs[eventID]
	if !ok {
		return access.EventRef{}, contracts.ErrEventNotFound
	}
	return ref, nil
}

type MockDiscussionRepo struct {
	Items map[domain.EventID]*discussion.Discussion
}

func (m *MockDiscussionRepo) Save(disc *discussion.Discussion) error {
	if m.Items == nil {
		m.Items = make(map[domain.EventID]*discussion.Discussion)
	}
	m.Items[disc.EventID()] = disc
	return nil
}

func (m *MockDiscussionRepo) FindByEvent(eventID domain.EventID) (*discussion.Discussion, error) {
	disc, ok := m.Items[eventID]
	if !ok {
		return nil, nil
	}
	return disc, nil
}

func (m *MockDiscussionRepo) GetOrCreate(eventID domain.EventID) (*discussion.Discussion, error) {
	if m.Items == nil {
		m.Items = make(map[domain.EventID]*discussion.Discussion)
	}
	if disc, ok := m.Items[eventID]; ok {
		return disc, nil
	}
	disc := discussion.NewDiscussion(eventID)
	m.Items[eventID] = &disc
	return &disc, nil
}
