package main

import (
	"fmt"
	"google.golang.org/grpc"
	"grpc-study/stream_proto/proto"
	"io"
	"log"
	"net"
	"os"
)

type ServiceStream struct {
	proto.UnimplementedServiceStreamServer
}

func (ServiceStream) Fun(request *proto.Request, stream proto.ServiceStream_FunServer) error {
	fmt.Println(request)
	for i := 0; i < 10; i++ {
		stream.Send(&proto.Response{
			Code: 200,
			Msg:  fmt.Sprintf("客户端请求成功、服务端第%d次流式响应", i),
		})
	}
	return nil
}

func (ServiceStream) DownLoadFile(request *proto.Request, stream proto.ServiceStream_DownLoadFileServer) error {
	file, err := os.Open("static/棋牌-01.mp4")
	if err != nil {
		return err
	}
	defer file.Close()

	for {
		buf := make([]byte, 4096)
		_, err = file.Read(buf)
		if err == io.EOF {
			break
		}

		if err != nil {
			break
		}
		stream.Send(&proto.FileResponse{
			Content: buf,
		})
	}
	return nil
}

func main() {
	listen, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}
	s := grpc.NewServer()
	proto.RegisterServiceStreamServer(s, &ServiceStream{})
	fmt.Println("grpc server listen on :8080")

	err = s.Serve(listen)
}
