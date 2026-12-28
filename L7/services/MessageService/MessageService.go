package MessageService

import (
	"L7/contracts"
	"L7/domain"
	"L7/domain/access"
	"L7/domain/discussion"
	"L7/services"
	"strconv"
	"time"
)

type MessageService struct {
	events      contracts.EventQueryService
	identity    contracts.IdentityProvider
	invitations contracts.InvitationByEmail
	discussions contracts.DiscussionWriter
	policy      *access.GuestAccessPolicy
}

func NewPostService(
	events contracts.EventQueryService,
	identity contracts.IdentityProvider,
	invitations contracts.InvitationByEmail,
	discussions contracts.DiscussionWriter,
	policy *access.GuestAccessPolicy,
) *MessageService {
	return &MessageService{
		events:      events,
		identity:    identity,
		invitations: invitations,
		discussions: discussions,
		policy:      policy,
	}
}

func (s *MessageService) PostMessage(eventID domain.EventID, text string) error {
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

	now := time.Now()
	msg := discussion.NewMessage(
		"msg-"+strconv.FormatInt(now.UnixNano(), 10),
		currUserID,
		eventID,
		text,
		now,
	)

	newDisc, err := disc.Post(msg, decision)
	if err != nil {
		return err
	}

	return s.discussions.Save(&newDisc)
}
