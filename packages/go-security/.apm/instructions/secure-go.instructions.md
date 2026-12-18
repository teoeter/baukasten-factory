---
description: How to write Go code that takes input from outside safely.
applyTo: "app/**"
---
# Write safe code

The gates of this factory check these rules with code and with a reviewer. Follow them while you write, so that the gate has nothing to send back.

- Check every value that comes from outside (a request, a form, a file, an argument) where it enters the code: its length, its form, and that it names something the caller may use.
- Build a file path from input only after you made sure that it stays inside its directory.
- Write pages with `html/template`. Never build HTML by joining strings.
- Give SQL its values as arguments with placeholders. Never join them into the text.
- Run a program by its name in the code. Pass what varies as an argument. Do not run a shell.
- Make tokens, session ids and keys with `crypto/rand`.
- Keep secrets out of the code and out of the specs. Read them from the environment.
- Tell a user what went wrong in words of the specs. Do not show paths, queries or the text of an internal error.
- Do not switch off the check of a TLS certificate, and do not import `unsafe`.
