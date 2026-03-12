package main

import "net"

type Server struct {
	IP          net.IP
	Credentials Credentials

	ICMPOk        bool
	CollectDataOk bool

	Info ServerInfo
}

type ServerInfo struct {
	ModelName    string
	VendorName   string
	SerialNumber string
	InterfaceMac string
}

type Credentials struct {
	Username string
	Password string
}
