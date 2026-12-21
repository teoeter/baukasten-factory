---
id: BR-0704
title: A notification only tells
---
# BR-0704 A notification only tells

## Statement
No reply to a notification, and no button of a message in a channel, records a decision.

## Rationale
Only a person records an approval, and the factory must know which person (BR-0402, BR-0702). A reply to an email or a click in a chat channel does not come through the sign-in proxy.

## Enforced by
- `api/internal/notify/chat.go` (`Message`): a message to the chat channel is one text that ends with a link into the web UI. It says that a reply records nothing.
- `api/internal/server/notifications.go`: no route of the notifications records a decision. Reading and putting aside change only the data folder of the web API.
- `api/internal/notify/notify_test.go::TestAMessageInTheChatChannelLeadsToTheWebUIAndDecidesNothing`

## Applies to
- UC-0703
- UC-0704
- UC-0706
