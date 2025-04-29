package main

import (
	"context"
	"fmt"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"grpc-study/service_proto/proto"
	"log"
)

func main() {
	addr := "localhost:8080"
	// 使用grpc.Dail 创建一个到指定地址的grpc连接
	// 此处使用不安全的证书来实现 ssl/tls连接
	conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("grpc connect  addr  not connect: %v", err)
	}
	defer conn.Close()

	orderClient := proto.NewOrderServiceClient(conn)
	res, err := orderClient.Look(context.Background(), &proto.Request{
		Name: "order",
	})
	fmt.Println(res, err)

	videoClient := proto.NewVideoServiceClient(conn)
	res, err = videoClient.Look(context.Background(), &proto.Request{
		Name: "order",
	})
	fmt.Println(res, err)

}
