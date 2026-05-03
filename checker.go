package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"runtime"

	identify "github.com/realwhite/srv-identify"
)

type Checker struct{}

func NewChecker() *Checker {
	return &Checker{}
}
func (c *Checker) Check(ctx context.Context, server *Server) error {
	err := c.icmpChecks(server)
	if err != nil {
		return fmt.Errorf("ICMP checks failed: %w", err)
	}

	if !server.ICMPOk {
		return nil
	}

	err = c.identifyServer(ctx, server)
	if err != nil {
		return fmt.Errorf("server identify failed: %w", err)
	}

	return nil
}

func (c *Checker) icmpChecks(info *Server) error {
	info.ICMPOk = pingOnce(info.IP.String())
	return nil
}

func pingOnce(ip string) bool {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("ping", "-c", "1", "-W", "3000", ip)
	default:
		cmd = exec.Command("ping", "-c", "1", "-W", "3", ip)
	}

	return cmd.Run() == nil
}

func (c *Checker) identifyServer(ctx context.Context, server *Server) error {
	srvIdentifier := identify.NewServerIdentifier(slog.New(slog.NewTextHandler(os.Stdout, nil)))

	result, err := srvIdentifier.IdentifyRemote(ctx, server.IP, identify.IdentifyOptions{
		Credentials: identify.ServerCredentials{
			Username: server.Credentials.Username,
			Password: server.Credentials.Password,
		},
		RedfishConfig: identify.RedfishConfig{
			Port:     443,
			Insecure: true,
		},
		IPMIConfig: identify.IPMIConfig{
			Port: 623,
		},
	})

	if err != nil {
		return fmt.Errorf("failed to identify server: %w", err)
	}

	server.CollectDataOk = true
	server.Info = ServerInfo{
		ModelName:    result.Model.Name,
		VendorName:   result.Vendor.Name,
		SerialNumber: result.Model.SerialNumber,
		InterfaceMac: result.Vendor.MAC.String(),
	}

	return nil

}
