---
id: UC-003
title: Record a note
primary_actor: professional
---
# UC-003 Record a note

## Goal
The professional wants to write down a note during the workday in the notes web application, so that it is not forgotten and can be found again later.

## Actors
- professional (primary)

## Preconditions
- The professional has opened the notes web application in a web browser.

## Main flow
1. The professional writes the content of a note.
2. The professional asks the notes application to keep the note.
3. The notes application keeps the note together with the time it was written.
4. The notes application shows the note in the list of notes, newest first.

## Alternative flows
- 3a. The note has no content: the notes application tells the professional that a note needs content, and the use case ends without keeping a note.

## Postconditions
- The note is kept and appears in the list of notes.
- The note is still there when the professional returns on a later day.

## Business rules
- BR-004
