package server

import (
	"context"
	"net"
	"os"
	"testing"

	api "example.com/xingw/proglog/api/v1"
	internal_config "example.com/xingw/proglog/internal/config"
	internal_log "example.com/xingw/proglog/internal/log"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

var (
	HELLO = []byte("hello world")
)

func TestGrpcServer(t *testing.T) {
	for scenario, fn := range map[string]func(t *testing.T, client api.LogClient, cfg *Config){
		"produce/consume a message to/from the log succeeds": testProduceConsume,
	} {
		t.Run(scenario, func(t *testing.T) {
			client, cfg, teardown := setupTest(t, nil)
			defer teardown()
			fn(t, client, cfg)
		})
	}
}

func setupTest(t *testing.T, fn func(config *Config)) (api.LogClient, *Config, func()) {
	t.Helper()

	lis, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	clientTlsConfig, err := internal_config.SetupTLSConfig(internal_config.TLSConfig{
		CertFile: internal_config.RootClientCertFile,
		KeyFile:  internal_config.RootClientKeyFile,
		CAFile:   internal_config.CAFile,
		Server:   false,
	})
	require.NoError(t, err)
	clientCreds := credentials.NewTLS(clientTlsConfig)
	require.NoError(t, err)

	clientOpts := []grpc.DialOption{
		//grpc.WithInsecure(),
		grpc.WithTransportCredentials(clientCreds),
	}
	//conn, err := grpc.Dial(lis.Addr().String(), grpc.WithTransportCredentials(clientCreds))
	conn, err := grpc.Dial(lis.Addr().String(), clientOpts...)
	require.NoError(t, err)
	client := api.NewLogClient(conn)

	dir, err := os.MkdirTemp("", "server-test")
	require.NoError(t, err)

	commitLog, err := internal_log.NewLog(dir, internal_log.Config{})
	require.NoError(t, err)
	cfg := &Config{CommitLog: commitLog}
	if fn != nil {
		fn(cfg)
	}

	serverTLSConfig, err := internal_config.SetupTLSConfig(internal_config.TLSConfig{
		CertFile:      internal_config.ServerCertFile,
		KeyFile:       internal_config.ServerKeyFile,
		CAFile:        internal_config.CAFile,
		ServerAddress: lis.Addr().String(),
		Server:        true,
	})
	require.NoError(t, err)
	serverCreds := credentials.NewTLS(serverTLSConfig)
	gServer, err := NewGrpcServer(cfg, grpc.Creds(serverCreds))
	require.NoError(t, err)

	go func() {
		gServer.Serve(lis)
	}()

	return client, cfg, func() {
		gServer.Stop()
		conn.Close()
		lis.Close()
		commitLog.Remove()
	}
}

func testProduceConsume(t *testing.T, client api.LogClient, cfg *Config) {
	ctx := context.Background()
	record := &api.Record{
		Value: HELLO,
	}
	p, err := client.Produce(ctx, &api.ProduceRequest{Record: record})
	require.NoError(t, err)

	c, err := client.Consume(ctx, &api.ConsumeRequest{Offset: p.GetOffset()})
	require.NoError(t, err)
	require.Equal(t, record.Value, c.Record.Value)
	require.Equal(t, record.Offset, c.Record.Offset)
}

func testProduceConsumeStream(t *testing.T, client api.LogClient, cfg *Config) {
	ctx := context.Background()
	records := []*api.Record{
		{
			Value:  []byte("1st msg"),
			Offset: 0,
		},
		{
			Value:  []byte("2nd msg"),
			Offset: 1,
		},
	}

	{
		stream, err := client.ProduceStream(ctx)
		require.NoError(t, err)
		for offset, record := range records {
			err = stream.Send(&api.ProduceRequest{Record: record})
			require.NoError(t, err)
			resp, err := stream.Recv()
			require.NoError(t, err)
			if resp.Offset != uint64(offset) {
				t.Fatalf("got offset: %d, want: %d", resp.Offset, offset)
			}
		}
	}

	{
		stream, err := client.ConsumeStream(ctx, &api.ConsumeRequest{Offset: 0})
		require.NoError(t, err)
		for i, record := range records {
			resp, err := stream.Recv()
			require.NoError(t, err)
			require.Equal(t, resp.Record, &api.Record{
				Value:  record.Value,
				Offset: uint64(i),
			})
		}
	}

}
