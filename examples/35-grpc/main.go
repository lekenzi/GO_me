package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	"github.com/lekenzi/GO_me/proto/llmv1"
)

type server struct {
	llmv1.UnimplementedLLMServiceServer // new methods in the .proto will not break the build
}

func (server) Complete(ctx context.Context, req *llmv1.CompleteRequest) (*llmv1.CompleteResponse, error) {
	if strings.TrimSpace(req.GetPrompt()) == "" {
		return nil, status.Error(codes.InvalidArgument, "prompt is empty")
	}
	if req.GetPrompt() == "slow" {
		select {
		case <-time.After(time.Second):
		case <-ctx.Done(): // the client's deadline crossed the network
			return nil, status.FromContextError(ctx.Err()).Err()
		}
	}
	return &llmv1.CompleteResponse{
		Text:  "echo: " + req.GetPrompt(),
		Usage: &llmv1.Usage{TokensIn: int32(len(strings.Fields(req.GetPrompt()))), TokensOut: 2},
	}, nil
}

// An interceptor is gRPC's middleware.
func logCalls(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
	_, hasDeadline := ctx.Deadline() // set by the client, received by the server
	fmt.Println("  [server]", info.FullMethod, "deadline:", hasDeadline)
	return next(ctx, req)
}

func main() {
	lis := bufconn.Listen(1 << 16) // in memory; a real server uses net.Listen("tcp", ":50051")
	srv := grpc.NewServer(grpc.ChainUnaryInterceptor(logCalls))
	llmv1.RegisterLLMServiceServer(srv, server{})
	go srv.Serve(lis)
	defer srv.GracefulStop()

	conn, err := grpc.NewClient("passthrough:///mem",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials())) // use TLS outside a demo
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	client := llmv1.NewLLMServiceClient(conn) // generated: typed calls, no URLs

	for _, prompt := range []string{"hello there", "", "slow"} {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		resp, err := client.Complete(ctx, &llmv1.CompleteRequest{Prompt: prompt})
		cancel()
		switch status.Code(err) {
		case codes.OK:
			fmt.Println(resp.GetText(), "| tokens in:", resp.GetUsage().GetTokensIn())
		case codes.InvalidArgument:
			fmt.Println("our fault, do not retry:", status.Convert(err).Message())
		case codes.DeadlineExceeded:
			fmt.Println("too slow, maybe retry")
		default:
			fmt.Println("other:", err)
		}
	}
}
