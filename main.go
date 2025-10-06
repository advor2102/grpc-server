package main

import (
	"context"
	"fmt"
	"log"
	"net"

	pb "github.com/advor2102/grpc-server/employees/proto"

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedEmployeesServer
	employees map[int32]*pb.Employee
	counter   int32
}

func NewEmployeeServer() *server {
	return &server{
		employees: make(map[int32]*pb.Employee),
		counter:   1,
	}
}

func main() {
	lis, err := net.Listen("tcp", ":8888")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterEmployeesServer(s, NewEmployeeServer())

	log.Printf("gRPC server has started on: 8888")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}

func (s *server) Create(ctx context.Context, req *pb.EmpCreateRequest) (*pb.EmpCreateResponse, error) {
	id := s.counter
	s.counter++

	employee := &pb.Employee{
		ID:       id,
		EmpName:  req.EmpName,
		Position: req.Position,
	}

	s.employees[id] = employee
	s.counter++
	log.Printf("Employee created successfully : %s", employee)
	return &pb.EmpCreateResponse{Employee: employee}, nil
}

func (s *server) Read(ctx context.Context, req *pb.EmpReadRequest) (*pb.EmpReadResponse, error) {
	employee, ok := s.employees[req.ID]
	if !ok {
		return nil, fmt.Errorf("employee with ID %d not found", req.ID)
	}

	log.Printf("Employee read: %+v", employee)
	return &pb.EmpReadResponse{Employee: employee}, nil
}

func (s *server) Update(ctx context.Context, req *pb.EmpUpdateRequest) (*pb.EmpUpdateResponse, error) {
	employee, ok := s.employees[req.ID]
	if !ok {
		return nil, fmt.Errorf("employee with ID %d not found", req.ID)
	}

	employee.EmpName = req.EmpName
	employee.Position = req.Position
	s.employees[req.ID] = employee

	log.Printf("Employee updated: %+v", employee)
	return &pb.EmpUpdateResponse{Employee: employee}, nil
}

func (s *server) Delete(ctx context.Context, req *pb.EmpDeleteRequest) (*pb.EmpDeleteResponse, error) {
	employee, ok := s.employees[req.ID]
	if !ok {
		return nil, fmt.Errorf("employee with ID %d not found", req.ID)
	}

	delete(s.employees, req.ID)
	log.Printf("Employee deleted: %+v", employee)

	return &pb.EmpDeleteResponse{Employee: employee}, nil
}
