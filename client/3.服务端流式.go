package main

import (
	"bufio"
	"context"
	"fmt"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"grpc-study/stream_proto/proto"
	"io"
	"log"
	"os"
)

//func main() {
//	addr := "localhost:8080"
//	// 使用grpc.Dail 创建一个到指定地址的grpc连接
//	// 此处使用不安全的证书来实现 ssl/tls连接
//	conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
//	if err != nil {
//		log.Fatalf("grpc connect  addr  not connect: %v", err)
//	}
//	defer conn.Close()
//
//	//初始化客户端
//	client := proto.NewServiceStreamClient(conn)
//
//	stream, err := client.Fun(context.Background(), &proto.Request{
//		Name: "stream请求",
//	})
//	for i := 0; i < 11; i++ {
//		response, err := stream.Recv()
//		if err == io.EOF {
//			break
//		}
//		fmt.Println(response, err)
//	}
//
//}

// 下载文件
func main() {
	var (
		index int
	)
	addr := "localhost:8080"
	// 使用grpc.Dail 创建一个到指定地址的grpc连接
	// 此处使用不安全的证书来实现 ssl/tls连接
	conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("grpc connect  addr  not connect: %v", err)
	}
	defer conn.Close()

	//初始化客户端
	client := proto.NewServiceStreamClient(conn)
	stream, err := client.DownLoadFile(context.Background(), &proto.Request{
		Name: "stream下载文件",
	})

	file, err := os.OpenFile("static/下载的棋牌视频-01.mp4", os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		log.Fatalf("open file error %v", err)
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	for {
		index++
		response, err := stream.Recv()
		if err == io.EOF {
			break
		}
		fmt.Println("第%d次接收%d数据", index, len(response.Content))
		writer.Write(response.Content)
	}
	writer.Flush()
}
