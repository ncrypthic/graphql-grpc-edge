package server

import (
	"context"

	"github.com/ncrypthic/graphql-grpc-edge/example/grpc/sample"
	"github.com/opentracing/opentracing-go"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

type HelloServer struct {
	sample.UnimplementedHelloServiceServer
	sample.UnimplementedHelloTestServiceServer
}

func (h *HelloServer) Greeting(ctx context.Context, req *sample.HelloRequest) (*sample.HelloResponse, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "Greeting")
	defer span.Finish()
	return &sample.HelloResponse{
		Data: &sample.Hello{
			Name: req.Name,
		},
	}, nil
}

func (h *HelloServer) SetGreeting(ctx context.Context, req *sample.Hello) (*sample.HelloResponse, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "SetGreeting")
	defer span.Finish()
	return &sample.HelloResponse{
		Data: &sample.Hello{
			Name:      req.Name,
			Type:      req.Type,
			Messages:  req.Messages,
			CreatedAt: req.CreatedAt,
		},
	}, nil
}

func (h *HelloServer) HelloQuery(ctx context.Context, req *sample.Test) (*sample.Test, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "SetGreeting")
	defer span.Finish()
	return req, nil
}

func (h *HelloServer) GetGreeting(ctx context.Context, req *sample.Hello) (*emptypb.Empty, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "SetGreeting")
	defer span.Finish()
	return &emptypb.Empty{}, nil
}

func (h *HelloServer) SetDuration(ctx context.Context, req *durationpb.Duration) (*durationpb.Duration, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "SetGreeting")
	defer span.Finish()
	return req, nil
}

func (h *HelloServer) SetTimestamp(ctx context.Context, req *timestamppb.Timestamp) (*timestamppb.Timestamp, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "SetGreeting")
	defer span.Finish()
	return req, nil
}

func (h *HelloServer) SetInt32Value(ctx context.Context, req *wrapperspb.Int32Value) (*wrapperspb.Int32Value, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "SetGreeting")
	defer span.Finish()
	return req, nil
}

func (h *HelloServer) SetBoolValue(ctx context.Context, req *wrapperspb.BoolValue) (*wrapperspb.BoolValue, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "SetGreeting")
	defer span.Finish()
	return req, nil
}

func (h *HelloServer) SetStringValue(ctx context.Context, req *wrapperspb.StringValue) (*wrapperspb.StringValue, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "SetGreeting")
	defer span.Finish()
	return req, nil
}
