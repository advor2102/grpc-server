package main

import (
	"context"
	"log"
	"time"

	pb "github.com/advor2102/grpc-server/employees/proto"
	"google.golang.org/grpc"
)

func main() {
	conn, err := grpc.Dial("localhost:8888", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("Connection error: %v", err)
	}
	defer conn.Close()

	client := pb.NewEmployeesClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// CREATE
	createResp, err := client.Create(ctx, &pb.EmpCreateRequest{
		EmpName:  "John Doe",
		Position: "Backend Developer",
	})
	if err != nil {
		log.Fatalf("error with creating: %v", err)
	}
	log.Printf("Employee created successfully: %+v\n", createResp.Employee)

	// READ
	readResp, err := client.Read(ctx, &pb.EmpReadRequest{
		ID: createResp.Employee.ID,
	})
	if err != nil {
		log.Fatalf("error with reading: %v", err)
	}
	log.Printf("Employee was found: %+v\n", readResp.Employee)

	// UPDATE
	updateResp, err := client.Update(ctx, &pb.EmpUpdateRequest{
		ID:       createResp.Employee.ID,
		EmpName:  "John Doe",
		Position: "Senior Backend Developer",
	})
	if err != nil {
		log.Fatalf("error with updating: %v", err)
	}
	log.Printf("Employee was updated: %+v\n", updateResp.Employee)

	// DELETE
	deleteResp, err := client.Delete(ctx, &pb.EmpDeleteRequest{
		ID: createResp.Employee.ID,
	})
	if err != nil {
		log.Fatalf("error with deleting: %v", err)
	}
	log.Printf("Employee was deleted: %+v\n", deleteResp.Employee)
}
