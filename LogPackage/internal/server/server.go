package server

import (
	"context"
	api "example.com/xingw/proglog/api/v1"
	"google.golang.org/grpc"
)

type Config struct {
	CommitLog CommitLog
}

type CommitLog interface {
	Append(*api.Record) (uint64, error)
	Read(uint64) (*api.Record, error)
}

var _ api.LogServer

func NewGrpcServer(cfg *Config, opts ...grpc.ServerOption) (*grpc.Server, error) {
	gsrv := grpc.NewServer(opts...)
	logServer, err := newGrpcServer(cfg)
	api.RegisterLogServer(gsrv, logServer)
	return gsrv, err
}

type grpcServer struct {
	api.UnimplementedLogServer
	*Config
}

func newGrpcServer(config *Config) (*grpcServer, error) {
	srv := &grpcServer{
		Config: config,
	}
	return srv, nil
}

func (s *grpcServer) Produce(ctx context.Context, req *api.ProduceRequest) (*api.ProduceResponse, error) {
	offset, err := s.CommitLog.Append(req.GetRecord())
	if err != nil {
		return nil, err
	}
	return &api.ProduceResponse{Offset: offset}, nil
}

func (s *grpcServer) Consume(ctx context.Context, req *api.ConsumeRequest) (*api.ConsumeResponse, error) {
	record, err := s.CommitLog.Read(req.GetOffset())
	if err != nil {
		return nil, err
	}
	return &api.ConsumeResponse{Record: record}, nil
}

func (s *grpcServer) ProduceStream(streamServer api.Log_ProduceStreamServer) error {
	for {
		req, err := streamServer.Recv()
		if err != nil {
			return err
		}
		resp, err := s.Produce(streamServer.Context(), req)
		if err != nil {
			return err
		}
		if err := streamServer.Send(resp); err != nil {
			return err
		}
	}
}

func (s *grpcServer) ConsumeStream(req *api.ConsumeRequest, streamServer api.Log_ConsumeStreamServer) error {
	for {
		select {
		case <-streamServer.Context().Done():
			return nil
		default:
			resp, err := s.Consume(streamServer.Context(), req)
			switch err.(type) {
			case nil:
			case api.ErrOffsetOutOfRange:
				continue
			default:
				return err
			}
			if err := streamServer.Send(resp); err != nil {
				return err
			}
		}
	}
}
