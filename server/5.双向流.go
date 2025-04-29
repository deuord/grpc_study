package main

import (
	"fmt"
	"google.golang.org/grpc"
	"grpc-study/stream_proto/proto"
	"log"
	"net"
)

type BothStream struct {
	proto.UnimplementedBothStreamServer
}

func (BothStream) Chat(stream proto.BothStream_ChatServer) error {
	for i := 0; i < 10; i++ {
		request, _ := stream.Recv()
		fmt.Println(request)
		stream.Send(&proto.Response{
			Code: 200,
			Msg:  "你好",
		})
	}
	return nil
}

func main() {
	listen, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}
	server := grpc.NewServer()
	proto.RegisterBothStreamServer(server, &BothStream{})

	server.Serve(listen)
}
