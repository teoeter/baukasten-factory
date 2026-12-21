---
id: sign-in-proxy
title: Sign-in proxy
kind: system
---
# Sign-in proxy

## Description
The part of the environment of the operator that knows who a person is. It stands between the browser of the person and the web API. The factory has no login of its own.

## Goals
- Let only the people of the operator reach the web UI.

## Responsibilities
- Sign the person in, by the rules of the operator.
- Name the person to the web API with every request.
- Keep a request that it did not sign in away from the web API.
