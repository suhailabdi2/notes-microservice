package main

import (
	"fmt"
	"log"
	"net"
	"os"

	"github.com/joho/godotenv"
	"github.com/suhailabdi2/notes-microservice/db"
	"github.com/suhailabdi2/notes-microservice/internal/handlers"
	"github.com/suhailabdi2/notes-microservice/proto"
	"google.golang.org/grpc"
)

func main() {
	if err := godotenv.Load(); err != nil {
		fmt.Println("Error reading from env")
	}
	GRPCPort := os.Getenv("GRPC_PORT")
	ConnectionString := os.Getenv("NOTES_DB_URL")
	pool, err := db.ConnectDB(ConnectionString)
	if err != nil {
		log.Fatal("Error connecting to the db", err)
	}
	fmt.Println("Connected to the database")
	listener, err := net.Listen("tcp", ":"+GRPCPort)
	if err != nil {
		log.Fatalf("Error starting the server : %v", err)
	}
	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(handlers.AuthInterceptor),
	)
	proto.RegisterNotesServiceServer(grpcServer, &handlers.NotesServer{Db: pool})
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("Error starting server: %v", err)
	}

}
