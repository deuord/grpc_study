package main

import (
	"bufio"
	"fmt"
	"google.golang.org/grpc"
	"grpc-study/stream_proto/proto"
	"io"
	"log"
	"net"
	"os"
)

type ClientStream struct {
	proto.UnimplementedClientStreamServer
}

//func (ClientStream) UploadFile(stream proto.ClientStream_UploadFileServer) error {
//	for i := 0; i < 10; i++ {
//		response, err := stream.Recv()
//		fmt.Println(response, err)
//	}
//	stream.SendAndClose(&proto.Response{
//		Msg: "完毕",
//	})
//	return nil
//}
//
//func main() {
//	listen, err := net.Listen("tcp", ":8080")
//	if err != nil {
//		log.Fatal(err)
//	}
//	s := grpc.NewServer()
//	proto.RegisterClientStreamServer(s, &ClientStream{})
//	fmt.Println("grpc server listen on :8080")
//
//	err = s.Serve(listen)
//}

func (ClientStream) UploadFile(stream proto.ClientStream_UploadFileServer) error {

	file, err := os.OpenFile("static/image.png", os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		log.Fatalln(err)
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	var index int
	for {
		index++
		response, err := stream.Recv()
		if err == io.EOF {
			break
		}
		writer.Write(response.Content)
		fmt.Printf("第%d次", index)
	}
	writer.Flush()
	stream.SendAndClose(&proto.Response{
		Code: 200,
		Msg:  "完毕了",
	})
	return nil
}

func main() {
	listen, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}
	server := grpc.NewServer()
	proto.RegisterClientStreamServer(server, &ClientStream{})

	server.Serve(listen)
}
