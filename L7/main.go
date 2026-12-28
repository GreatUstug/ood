package main

import (
	"L7/domain"
	"L7/domain/access"
	"L7/infra/memory"
	"L7/infra/stub"
	"L7/services/DiscussionService"
	"L7/services/GuestService"
	"L7/services/InvitationService"
	"L7/services/MessageService"
	"L7/services/RevokeService"
	"fmt"
)

func main() {
	eventQuery := stub.NewEventQuery()
	identity := stub.NewIdentity()
	publisher := stub.NewParticipantPublisher()
	invRepo := memory.NewInvitationRepo()
	discRepo := memory.NewDiscussionRepo()

	orgID := domain.UserID("org-1")
	otherOrgID := domain.UserID("other-org")
	guestID := domain.UserID("guest-1")

	eventQuery.AddEvent(access.EventRef{ID: "event-1", OrganizerID: orgID, State: access.EventActive})
	eventQuery.AddEvent(access.EventRef{ID: "event-2", OrganizerID: otherOrgID, State: access.EventActive})

	inviteSvc := GuestService.NewGuestService(eventQuery, identity, invRepo)
	acceptSvc := InvitationService.NewInvitationService(eventQuery, identity, invRepo, publisher)
	revokeSvc := RevokeService.NewRevokeService(eventQuery, identity, invRepo, publisher)
	postSvc := MessageService.NewPostService(eventQuery, identity, invRepo, discRepo, access.NewGuestAccessPolicy())
	readSvc := DiscussionService.NewDiscussionService(eventQuery, identity, invRepo, discRepo, access.NewGuestAccessPolicy())

	fmt.Println("=== Начало работы сервиса ===")

	identity.SetCurrentUser(orgID, "org@example.com")
	fmt.Println("\n1. Организатор приглашает гостя...")
	inv, err := inviteSvc.InviteGuest("event-1", "guest@example.com")
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		return
	}
	fmt.Printf("Успех! Приглашение: %s (Статус: %v)\n", inv.ID(), inv.Status())

	fmt.Println("\n2. Повторное приглашение того же email (R6)...")
	inv2, err := inviteSvc.InviteGuest("event-1", "guest@example.com")
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		return
	}
	if inv2.ID() == inv.ID() {
		fmt.Println("Успех! Возвращено существующее приглашение.")
	} else {
		fmt.Println("ОШИБКА! Создано новое приглашение.")
	}

	identity.SetCurrentUser(guestID, "guest@example.com")
	fmt.Println("\n3. Гость принимает приглашение...")
	if err := acceptSvc.AcceptInvite(inv.ID()); err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		return
	}
	fmt.Printf("Успех! Снимок участников: %v\n", publisher.PublishedSnapshots["event-1"])

	fmt.Println("\n4. Гость пишет в обсуждение...")
	if err := postSvc.PostMessage("event-1", "Привет! Я приду!"); err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		return
	}
	fmt.Println("Успех! Сообщение добавлено.")

	identity.SetCurrentUser(orgID, "org@example.com")
	fmt.Println("\n5. Организатор пытается читать (R2)...")
	if _, err := readSvc.ReadDiscussion("event-1"); err != nil {
		fmt.Printf("Ожидаемая ошибка: %v\n", err)
	} else {
		fmt.Println("ОШИБКА! Организатор прочитал обсуждение.")
	}

	fmt.Println("\n6. Организатор пытается писать (R2)...")
	if err := postSvc.PostMessage("event-1", "Я тоже хочу!"); err != nil {
		fmt.Printf("Ожидаемая ошибка: %v\n", err)
	} else {
		fmt.Println("ОШИБКА! Организатор написал в обсуждение.")
	}

	identity.SetCurrentUser(guestID, "guest@example.com")
	fmt.Println("\n7. Гость event-1 читает event-2 по ID (R5)...")
	if _, err := readSvc.ReadDiscussion("event-2"); err != nil {
		fmt.Printf("Ожидаемая ошибка: %v\n", err)
	} else {
		fmt.Println("ОШИБКА! Гость прочитал чужое событие.")
	}

	identity.SetCurrentUser(orgID, "org@example.com")
	fmt.Println("\n8. Организатор отзывает приглашение...")
	if err := revokeSvc.RevokeInvitation(inv.ID()); err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		return
	}
	fmt.Println("Успех! Приглашение отозвано.")

	identity.SetCurrentUser(guestID, "guest@example.com")
	fmt.Println("\n9. Гость читает после отзыва (R3)...")
	if _, err := readSvc.ReadDiscussion("event-1"); err != nil {
		fmt.Printf("Ожидаемая ошибка: %v\n", err)
	} else {
		fmt.Println("ОШИБКА! Гость прочитал обсуждение после отзыва.")
	}

	fmt.Println("\n10. Гость пишет после отзыва (R3)...")
	if err := postSvc.PostMessage("event-1", "Ещё одно"); err != nil {
		fmt.Printf("Ожидаемая ошибка: %v\n", err)
	} else {
		fmt.Println("ОШИБКА! Гость написал после отзыва.")
	}

	fmt.Println("\n=== Завершение работы сервиса ===")
}
