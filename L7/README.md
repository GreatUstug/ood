# Команды для тестирования и сборки

## Для тестов
* `go test ./...` - тестирование - с указанием только факта прохождения тестов
* `go test ./... -v` - тестирование - с указанием подробной информации, касаемо прохождения тестов

## Для сборки и запуска исполняемого файла
* `go build -o programm`
* `go run programm`
- **hint: вместо `programm` используйте своё имя**

## Для сборки и использования Docker(Подобие CI/CD)
* `docker build -t demonstrate .`
* `docker run demonstrate`
- **hint: вместо ` demonstrate` используйте своё имя**

## Соответствие правил и тестов

| Правило | Описание                                      | Файл с тестом                                                                                                                             |
|---------|-----------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------|
| R1      | Доступ только при `Accepted`                  | `services/DiscussionService/DiscussionService_test.go`, `services/PostService/PostService_test.go`                                        |
| R2      | Организатор не читает/пишет в своё обсуждение | `services/DiscussionService/DiscussionService_test.go`, `services/PostService/PostService_test.go`, `domain/access/access_policy_test.go` |
| R3      | После отзыва доступ прекращается              | `services/DiscussionService/DiscussionService_test.go`, `domain/invitation/invitation_test.go`                                            |
| R5      | Чужое событие по ID — отказ                   | `services/DiscussionService/DiscussionService_test.go::TestReadDiscussion_AnotherEvent_Denied`                                            |
| R6      | Повторное приглашение идемпотентно            | `services/GuestService/GuestService_test.go::TestInviteGuest_Idempotent`                                                                  |
| S1      | Приглашение гостья                            | `services/GuestService/GuestService_test.go`                                                                                              |
| S2      | Принятие приглашения                          | `services/InvitationService/InvitationService_test.go`                                                                                    |
| S3      | Написание сообщения                           | `services/PostService/PostService_test.go`                                                                                                |
| S4      | Чтение обсуждения                             | `services/DiscussionService/DiscussionService_test.go`                                                                                    |
| S5      | Отзыв приглашения                             | `services/RevokeService/RevokeService_test.go`                                                                                            |