package main

import (
	"L7/app/invite"
	"L7/app/post"
	"L7/app/read"
	"L7/domain"
	"L7/domain/access"
	"L7/infra/memory"
	"L7/infra/stub"
	"fmt"
)

func main() {
	eventQuery := stub.NewEventQuery()
	identity := stub.NewIdentity()
	publisher := stub.NewParticipantPublisher()
	invRepo := memory.NewInvitationRepo()
	discRepo := memory.NewDiscussionRepo()

	orgID := domain.UserID("org-1")
	eventQuery.AddEvent(access.EventRef{
		ID:          "event-1",
		OrganizerID: orgID,
		State:       access.StatusActive,
	})

	inviteSvc := invite.NewInviteGuestService(eventQuery, identity, invRepo)
	acceptSvc := invite.NewAcceptInvitationService(eventQuery, identity, invRepo, publisher)
	postSvc := post.NewPostMessageService(eventQuery, identity, invRepo, discRepo, access.NewGuestAccessPolicy())
	readSvc := read.NewReadDiscussionService(eventQuery, identity, invRepo, discRepo, access.NewGuestAccessPolicy())
	revokeSvc := invite.NewRevokeInvitationService(eventQuery, identity, invRepo, publisher)

	fmt.Println("=== Начало работы сервиса ===")

	// --- Организатор приглашает ---
	identity.SetCurrUser(orgID, "org@example.com")
	fmt.Println("\n1. Организатор приглашает гостя...")
	inv, err := inviteSvc.Execute("event-1", "guest@example.com")
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		return
	}
	fmt.Printf("Успех! Приглашение: %s (Статус: %v)\n", inv.ID(), inv.Status())

	// --- Гость принимает ---
	identity.SetCurrUser("guest-1", "guest@example.com")
	fmt.Println("\n2. Гость принимает приглашение...")
	err = acceptSvc.Execute(inv.ID())
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		return
	}
	fmt.Printf("Успех! Снимок участников в BC2: %v\n", publisher.PublishedSnapshots["event-1"])

	// --- Гость пишет ---
	fmt.Println("\n3. Гость пишет в обсуждение...")
	err = postSvc.Execute("event-1", "Привет! Я приду на праздник!")
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		return
	}
	fmt.Println("Успех! Сообщение добавлено.")

	// --- Организатор пытается читать ---
	identity.SetCurrUser(orgID, "org@example.com")
	fmt.Println("\n4. Организатор пытается прочитать обсуждение (ожидаем отказ)...")
	_, err = readSvc.Execute("event-1")
	if err != nil {
		fmt.Printf("Ожидаемая ошибка: %v\n", err)
	} else {
		fmt.Println("ОШИБКА! Организатор прочитал обсуждение.")
	}

	// --- Организатор отзывает ---
	fmt.Println("\n5. Организатор отзывает приглашение...")
	err = revokeSvc.Execute(inv.ID())
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		return
	}
	fmt.Println("Успех! Приглашение отозвано.")

	// --- Гость пытается читать ---
	identity.SetCurrUser("guest-1", "guest@example.com")
	fmt.Println("\n6. Гость пытается прочитать после отзыва (ожидаем отказ)...")
	_, err = readSvc.Execute("event-1")
	if err != nil {
		fmt.Printf("Ожидаемая ошибка: %v\n", err)
	} else {
		fmt.Println("ОШИБКА! Гость прочитал обсуждение после отзыва.")
	}
	fmt.Println("\n=== Завершение работы сервиса ===")
}
