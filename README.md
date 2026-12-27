# GO_me

The core of Go for someone who already writes Python and C++. For each topic: what it is, why Go does it that way, how it works, and what is different.

**Read it:** https://lekenzi.github.io/GO_me/ or open `docs/index.html`, which also works offline.

It is planned for about four and a half hours.

| Block | Time | Topics |
|---|---|---|
| Shape of a program | 45 min | Why Go exists, packages, zero values, strings, control flow, functions, defer |
| Memory and data | 55 min | Pointers, slices, maps, structs, methods |
| Interfaces and errors | 55 min | Interfaces, embedding, errors, panic, generics |
| Concurrency | 65 min | Goroutines, channels, select, context, mutexes, worker pools |
| Building a service | 50 min | JSON, HTTP, testing, and a final project |

## Run the code

Needs Go 1.27 (`brew install go`). There are no other dependencies.

```bash
go run ./examples/08-slices   # folder numbers match the topic numbers
go test -race ./...
go run ./capstone             # an LLM fan-out gateway with a fake provider
```

The typefaces in `docs/fonts` are the Go fonts by Bigelow & Holmes, under the license in that folder.
