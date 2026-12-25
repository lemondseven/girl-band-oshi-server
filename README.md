# Girl Band Oshi (Server)

Like Akinator, but only for girl bands. Think of a character from BanG Dream!, K-On!, Girls Band Cry, and more, answer a few questions, and it will try to guess your oshi.

This repo is the backend API, written in Go with Gin and PostgreSQL.

## Status

🚧 Currently working on it. The basic server setup is in place, but the guessing game isn't playable yet.

## TODO

- [ ] Rate limit per IP, especially on `POST /games`
- [ ] Delete old games that were never finished
- [ ] Let players type a name when their character is not in the list
