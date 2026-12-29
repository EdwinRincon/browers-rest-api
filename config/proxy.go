package config

import "os"

// TrustedProxies are the private networks where the reverse proxy runs. Only these
// peers may set X-Forwarded-For, so clients cannot forge the IP address in the logs.
func TrustedProxies() []string {
	return []string{"127.0.0.0/8", "::1/128", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7"}
}

// GetClientIPHeader returns the header in which the network in front of the API writes the address
// of each client, such as CF-Connecting-IP. Set it only if clients cannot reach the API in any
// other way: they could write the header themselves.
func GetClientIPHeader() string {
	return os.Getenv("CLIENT_IP_HEADER")
}
