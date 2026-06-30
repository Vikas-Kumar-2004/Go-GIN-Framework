package main

import (
	"context"
	"net/http"

	pb "grpc_tutorial/protoc"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var client pb.ExampleClient

func sendMessageToServer(c *gin.Context) {

	message := c.Param("message")
	// --------------
	// create gRPC request:
	req := &pb.HelloRequest{
		SomeString: message,
	}
	/*	that becomes: HelloRequest{
		 SomeString: "hey this is vikas"
		}
	*/

	// --------------------------------
	// This looks like local function call…, but it is NOT., It goes across network.,  It sends request to gRPC server.
	res, err := client.ServerReply(
		context.Background(),
		req,
	)

	if err != nil {
		c.JSON(
			http.StatusInternalServerError,
			gin.H{
				"error": err.Error(),
			},
		)
		return
	}

	c.JSON(
		http.StatusOK,
		gin.H{
			"message": res.Reply,
		},
	)
}

func main() {

	conn, err := grpc.Dial(
		"localhost:9000",
		grpc.WithTransportCredentials(
			insecure.NewCredentials(),
		),
	)
	if err != nil {
		panic(err)
	}

	defer conn.Close()

	client = pb.NewExampleClient(conn)

	r := gin.Default()

	r.GET(
		"/send-message-to-server/:message",
		sendMessageToServer,
	)

	r.Run(":8000")
}
