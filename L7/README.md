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

| Правило | Описание                                      | Файл с тестом                                                                                              |
|---------|-----------------------------------------------|------------------------------------------------------------------------------------------------------------|
| R1      | Доступ только при `Accepted`                  | `app/read/read_discussion_test.go`, `app/post/post_message_test.go`                                        |
| R2      | Организатор не читает/пишет в своё обсуждение | `app/read/read_discussion_test.go`, `app/post/post_message_test.go`, `domain/access/access_policy_test.go` |
| R3      | После отзыва доступ прекращается              | `app/read/read_discussion_test.go`, `domain/invitation/invitation_test.go`                                 |
| R5      | Чужое событие по ID — отказ                   | `app/read/read_discussion_test.go::TestReadDiscussion_AnotherEvent_Denied`                                 |
| R6      | Повторное приглашение идемпотентно            | `app/invite/invite_guest_test.go::TestInviteGuest_Idempotent`                                              |
| S1      | Приглашение гостья                            | `app/invite/invite_guest_test.go`                                                                          |
| S2      | Принятие приглашения                          | `app/accept/accept_invitation_test.go`                                                                     |
| S3      | Написание сообщения                           | `app/post/post_message_test.go`                                                                            |
| S4      | Чтение обсуждения                             | `app/read/read_discussion_test.go`                                                                         |
| S5      | Отзыв приглашения                             | `app/revoke/revoke_invitation_test.go`                                                                     |