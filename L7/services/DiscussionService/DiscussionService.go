package DiscussionService

import (
	"L7/contracts"
	"L7/domain"
	"L7/domain/access"
	"L7/domain/discussion"
	"L7/services"
)

type DiscussionService struct {
	events      contracts.EventQueryService
	identity    contracts.IdentityProvider
	invitations contracts.InvitationByEmail
	discussions contracts.DiscussionReader
	policy      *access.GuestAccessPolicy
}

func NewDiscussionService(
	events contracts.EventQueryService,
	identity contracts.IdentityProvider,
	invitations contracts.InvitationByEmail,
	discussions contracts.DiscussionReader,
	policy *access.GuestAccessPolicy,
) *DiscussionService {
	return &DiscussionService{
		events:      events,
		identity:    identity,
		invitations: invitations,
		discussions: discussions,
		policy:      policy,
	}
}

func (s *DiscussionService) ReadDiscussion(eventID domain.EventID) ([]discussion.Message, error) {
	currUserID, currEmail := s.identity.CurrentUser()

	ref, err := s.events.GetEventRef(eventID)
	if err != nil {
		return nil, err
	}

	inv, _ := s.invitations.FindByEventAndEmail(eventID, currEmail)

	decision := s.policy.CanReadDiscussion(ref, inv, currUserID, currEmail)
	if !decision.Allow {
		return nil, services.ErrAccessDenied
	}

	disc, err := s.discussions.FindByEvent(eventID)
	if err != nil {
		return nil, err
	}
	if disc == nil {
		return []discussion.Message{}, nil
	}

	return disc.Read(decision)
}
