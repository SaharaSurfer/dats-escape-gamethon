package game

// Regenerate the Go and TypeScript models from the organiser specification.
//go:generate go tool oapi-codegen -config oapi.yaml ../contracts/openapi.yml
//go:generate -command tsgen bunx openapi-typescript@7.13.0
//go:generate tsgen ../contracts/openapi.yml -o ../viewer/src/game.gen.ts
