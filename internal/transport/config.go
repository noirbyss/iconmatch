package transport

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Addr         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	MaxBodySize  int64
}

func NewConfig(
	readTimeout time.Duration,
	writeTimeout time.Duration,
	maxBodySize int64,
) (*Config, error) {
	addr, err := envAddress()
	if err != nil {
		return nil, err
	}

	if readTimeout == 0 {
		readTimeout, err = envReadTimeout()
		if err != nil {
			return nil, err
		}
	}

	if writeTimeout == 0 {
		writeTimeout, err = envWritTimeout()
		if err != nil {
			return nil, err
		}
	}

	if maxBodySize == 0 {
		maxBodySize, err = envMaxBodySize()
		if err != nil {
			return nil, err
		}
	}

	return &Config{
		Addr:         addr,
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
		MaxBodySize:  maxBodySize,
	}, nil
}

func (c Config) isValid() bool {
	return false
}

func envAddress() (string, error) {
	address := os.Getenv("ADDRESS")

	if address == "" {
		return "", fmt.Errorf("env 'ADDRESS' not set")
	}

	return address, nil
}

func envReadTimeout() (time.Duration, error) {
	stringTimeout := os.Getenv("READ_TIMEOUT")

	if stringTimeout == "" {
		return 0, fmt.Errorf("env 'READ_TIMEOUT' not set")
	}

	timeOut, err := strconv.Atoi(stringTimeout)
	if err != nil {
		return 0, fmt.Errorf("failed convert env 'READ_TIMEOUT' (string) to int: %w", err)
	}

	return time.Duration(timeOut) * time.Second, nil
}

func envWritTimeout() (time.Duration, error) {
	stringTimeout := os.Getenv("WRITE_TIMEOUT")

	if stringTimeout == "" {
		return 0, fmt.Errorf("env 'WRITE_TIMEOUT' not set")
	}

	timeOut, err := strconv.Atoi(stringTimeout)
	if err != nil {
		return 0, fmt.Errorf("failed convert env 'WRITE_TIMEOUT' (string) to int: %w", err)
	}

	return time.Duration(timeOut) * time.Second, nil
}

func envMaxBodySize() (int64, error) {
	stringMbs := os.Getenv("MAX_BODY_SIZE")

	if stringMbs == "" {
		return 0, fmt.Errorf("env 'MAX_BODY_SIZE' not set")
	}

	mbs, err := strconv.Atoi(stringMbs)
	if err != nil {
		return 0, fmt.Errorf("failed convert env 'MAX_BODY_SIZE' (string) to int: %w", err)
	}

	return int64(mbs), nil
}
