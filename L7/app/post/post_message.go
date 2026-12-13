package post

import (
	"L7/app"
	"L7/contracts"
	"L7/domain"
	"L7/domain/access"
	"L7/domain/discussion"
	"time"
)

type PostMessageService struct {
	events      contracts.EventQueryService
	identity    contracts.IdentityProvider
	invitations contracts.InvitationRepo
	discussions contracts.DiscussionRepo
	policy      *access.GuestAccessPolicy
}

func NewPostMessageService(
	events contracts.EventQueryService,
	identity contracts.IdentityProvider,
	invitations contracts.InvitationRepo,
	discussions contracts.DiscussionRepo,
	policy *access.GuestAccessPolicy,
) *PostMessageService {
	return &PostMessageService{
		events:      events,
		identity:    identity,
		invitations: invitations,
		discussions: discussions,
		policy:      policy,
	}
}

func (s *PostMessageService) Execute(eventID domain.EventID, text string) error {
	currUserID, currEmail := s.identity.CurrentUser()

	ref, err := s.events.GetEventRef(eventID)
	if err != nil {
		return err
	}

	inv, _ := s.invitations.FindByEventAndEmail(eventID, currEmail)

	var decision access.Decision
	decision = s.policy.CanPostMessage(ref, inv, currUserID, currEmail)

	if !decision.Allow {
		return app.ErrAccessDenied
	}

	disc, err := s.discussions.FindByEvent(eventID)
	if err != nil {
		return err
	}
	if disc == nil {
		disc = discussion.NewDiscussion(eventID)
	}

	msg := discussion.Message{
		ID:        "msg-" + time.Now().Format("150405"),
		AuthorID:  currUserID,
		EventID:   eventID,
		Text:      text,
		CreatedAt: time.Now(),
	}

	newDisc, err := disc.Post(msg, decision)
	if err != nil {
		return err
	}

	return s.discussions.Save(&newDisc)
}
