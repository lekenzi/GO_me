package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"

	"github.com/lekenzi/GO_me/proto/llmv1"
)

type server struct {
	llmv1.UnimplementedLLMServiceServer
}

func (server) StreamComplete(req *llmv1.CompleteRequest, stream grpc.ServerStreamingServer[llmv1.Token]) error {
	for i, w := range strings.Fields(req.GetPrompt()) {
		if req.MaxTokens != nil && int32(i) >= req.GetMaxTokens() { // optional field: nil means "not set"
			break
		}
		if err := stream.Send(&llmv1.Token{Text: strings.ToUpper(w)}); err != nil {
			return err // the client has gone
		}
	}
	return nil // ends the stream with status OK
}

func main() {
	lis := bufconn.Listen(1 << 16)
	srv := grpc.NewServer()
	llmv1.RegisterLLMServiceServer(srv, server{})
	go srv.Serve(lis)
	defer srv.Stop()

	conn, err := grpc.NewClient("passthrough:///mem",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	stream, err := llmv1.NewLLMServiceClient(conn).StreamComplete(context.Background(),
		&llmv1.CompleteRequest{Prompt: "tokens arrive one by one", MaxTokens: new(int32(3))})
	if err != nil {
		log.Fatal(err)
	}
	for {
		tok, err := stream.Recv()
		if errors.Is(err, io.EOF) { // a normal end, not a failure
			fmt.Println("(end)")
			return
		}
		if err != nil {
			log.Fatal(err)
		}
		fmt.Print(tok.GetText(), " ")
	}
}
