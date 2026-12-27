# GO_me

The core of Go for someone who already writes Python and C++. For each topic: what it is, why Go does it that way, how it works, and what is different.

**Read it:** https://lekenzi.github.io/GO_me/ or open `docs/index.html`, which also works offline.

## Part one: the core (4 h 30 min)

| Block | Time | Topics |
|---|---|---|
| Shape of a program | 45 min | Why Go exists, packages, zero values, strings, control flow, functions, defer |
| Memory and data | 55 min | Pointers, slices, maps, structs, methods |
| Interfaces and errors | 55 min | Interfaces, embedding, errors, panic, generics |
| Concurrency | 65 min | Goroutines, channels, select, context, mutexes, worker pools |
| Building a service | 50 min | JSON, HTTP, testing, and a final project |

## Part two: building AI services (3 h 40 min)

| Block | Time | Topics |
|---|---|---|
| Design patterns in Go | 50 min | Which patterns survive, options, decorators, ports and adapters, pipelines |
| Gin | 40 min | Routing, validation, middleware, error mapping, streaming |
| gRPC | 45 min | Protobuf, server and client, status codes, deadlines, streaming |
| LLMs, RAG and agents | 85 min | A model client, vector search, a RAG pipeline, an agent loop, libraries |

## Run the code

Needs Go 1.27 (`brew install go`). Part one uses only the standard library. The Gin and gRPC examples download their libraries on first use. Every model is a fake, so no API key is needed.

```bash
go run ./examples/08-slices   # folder numbers match the topic numbers
go run ./examples/40-agent
go test -race ./...
go run ./capstone             # an LLM fan-out gateway with a fake provider
```

The typefaces in `docs/fonts` are the Go fonts by Bigelow & Holmes, under the license in that folder.
