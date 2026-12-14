package PostService

import (
	"L7/contracts"
	"L7/domain"
	"L7/domain/access"
	"L7/domain/discussion"
	"L7/services"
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

	decision := s.policy.CanPostMessage(ref, inv, currUserID, currEmail)
	if !decision.Allow {
		return services.ErrAccessDenied
	}

	disc, err := s.discussions.GetOrCreate(eventID)
	if err != nil {
		return err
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
