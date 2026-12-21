---
id: chat-channel
title: Chat channel
kind: system
---
# Chat channel

## Description
A channel of a chat program where a team reads messages. The web API posts to it through an address that the operator gives.

## Goals
- Show a team what waits for a person and what was decided.

## Responsibilities
- Accept a message at the address that the operator gave.
- Show the message with its link to the web UI.
- Record no decision. A button or a reply in the channel only opens the web UI.
