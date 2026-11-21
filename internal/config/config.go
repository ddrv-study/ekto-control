package config

import (
	"flag"
	"fmt"
	"net"
	"strconv"
)

type Config struct {
	storageDir string
	host       string
	port       uint16
	debug      bool
}

func (c *Config) StorageDir() string {
	return c.storageDir
}

func (c *Config) Host() string {
	return c.host
}

func (c *Config) Port() uint16 {
	return c.port
}

func (c *Config) Debug() bool {
	return c.debug
}

func Read() (*Config, error) {
	var address, stroageDir string
	var debug bool
	flag.StringVar(&address, "addr", ":4242", "HTTP server address")
	flag.StringVar(&stroageDir, "storage", "./storage", "storage directory")
	flag.BoolVar(&debug, "debug", false, "enable debug mode")
	flag.Parse()

	host, port, err := parseAddress(address)
	if err != nil {
		return nil, fmt.Errorf("config reading error: %w", err)
	}

	config := &Config{
		storageDir: stroageDir,
		host:       host,
		port:       port,
		debug:      debug,
	}

	return config, nil
}

func parseAddress(address string) (string, uint16, error) {
	host, portStr, err := net.SplitHostPort(address)
	if err != nil {
		return "", 0, fmt.Errorf("invalid address (host:port format): %w", err)
	}

	port, err := strconv.Atoi(portStr)
	if err != nil {
		return "", 0, fmt.Errorf("invalid port %q: %w", portStr, err)
	}

	if port < 1 || port > 65535 {
		return "", 0, fmt.Errorf("port must be in range 1-65535, got %d", port)
	}

	return host, uint16(port), nil
}
