package DiscusionService

import (
	"L7/contracts"
	"L7/domain"
	"L7/domain/access"
	"L7/domain/discussion"
	"L7/services"
)

type ReadDiscussionService struct {
	events      contracts.EventQueryService
	identity    contracts.IdentityProvider
	invitations contracts.InvitationRepo
	discussions contracts.DiscussionRepo
	policy      *access.GuestAccessPolicy
}

func NewReadDiscussionService(
	events contracts.EventQueryService,
	identity contracts.IdentityProvider,
	invitations contracts.InvitationRepo,
	discussions contracts.DiscussionRepo,
	policy *access.GuestAccessPolicy,
) *ReadDiscussionService {
	return &ReadDiscussionService{
		events:      events,
		identity:    identity,
		invitations: invitations,
		discussions: discussions,
		policy:      policy,
	}
}

func (s *ReadDiscussionService) Execute(eventID domain.EventID) ([]discussion.Message, error) {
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
