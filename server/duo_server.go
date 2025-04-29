package main

import (
	"context"
	"fmt"
	"google.golang.org/grpc"
	"grpc-study/service_proto/proto"
	"log"
	"net"
)

type VideoServer struct {
	proto.UnimplementedVideoServiceServer
}

func (VideoServer) Look(ctx context.Context, request *proto.Request) (res *proto.Response, err error) {
	fmt.Println("video:", request)
	return &proto.Response{Name: "video look success"}, nil
}

type OrderServer struct {
	proto.UnimplementedOrderServiceServer
}

func (OrderServer) Look(ctx context.Context, request *proto.Request) (res *proto.Response, err error) {
	fmt.Println("order:", request)
	return &proto.Response{Name: "order buy success"}, nil
}

func main() {
	listen, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}
	s := grpc.NewServer()
	proto.RegisterVideoServiceServer(s, VideoServer{})
	proto.RegisterOrderServiceServer(s, OrderServer{})
	fmt.Println("grpc server listen on :8080")

	err = s.Serve(listen)
}
