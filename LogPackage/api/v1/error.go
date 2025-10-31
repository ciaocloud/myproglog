package log_v1

import (
	"fmt"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/status"
)

type ErrOffsetOutOfRange struct {
	Offset uint64
}

func (e ErrOffsetOutOfRange) GrpcStatus() *status.Status {
	s := status.New(404, fmt.Sprintf("offset out of range: %d", e.Offset))
	msg := fmt.Sprintf("The requested offset is outside the log's range: %d", e.Offset)
	detail := &errdetails.LocalizedMessage{
		Locale:  "en-US",
		Message: msg,
	}
	sd, err := s.WithDetails(detail)
	if err != nil {
		return s
	}
	return sd
}

func (e ErrOffsetOutOfRange) Error() string {
	return e.GrpcStatus().Err().Error()
}
