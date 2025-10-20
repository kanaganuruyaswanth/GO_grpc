package main

import (
	"log"

	pb "github.com/kanaganuruyaswanth/Go_grpc/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	port = ":8070"
)

func main() {
	conn, err := grpc.NewClient("localhost"+port, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewGreetServiceClient(conn)
	names := &pb.NamesList{
		Names: []string{"Akhil", "Alice", "Bob"},
	}
	// callSayHello(client)
	// callSayHelloClientStream(client, names)
	// callSayHelloServerStream(client, names)
	CallHelloBidirectionalStreaming(client, names)
}
