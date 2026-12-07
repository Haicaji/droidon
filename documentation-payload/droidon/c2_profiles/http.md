+++
title = "HTTP"
chapter = false
weight = 102
+++
## Summary

The agent uses HTTP POST for both tasking and responses, so that responses, SOCKS traffic and any
delegated messages can all ride along on a single request. The GET URI is not used.

Every request body is `base64(<uuid><payload>)`, where `<payload>` is either JSON, or
`IV || AES-256-CBC(json) || HMAC-SHA256` when a key is present.

### Profile Option Notes

- `callback_host` **must be an IP address**. The agent is built without cgo, so its resolver only
  reads `/system/etc/resolv.conf`, which on Android usually contains nothing useful.
- `encrypted_exchange_check` enables EKE staging: the agent generates a 4096-bit RSA key, posts
  `staging_rsa`, and receives the AES session key encrypted with RSA-OAEP-SHA1.
- `AESPSK` lets you bake the encryption key in instead, skipping the stage.
