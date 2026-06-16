package redis

import (
	"bufio"
	"fmt"
	"net"
	"strconv"
	"strings"
)

type Client struct {
	conn   net.Conn
	reader *bufio.Reader
}

func NewClient(addr string) (*Client, error) {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}
	return &Client{
		conn:   conn,
		reader: bufio.NewReader(conn),
	}, nil
}

func (c *Client) Close() {
	c.conn.Close()
}

func (c *Client) sendCommand(args ...string) error {
	cmd := fmt.Sprintf("*%d\r\n", len(args))
	for _, arg := range args {
		cmd += fmt.Sprintf("$%d\r\n%s\r\n", len(arg), arg)
	}
	_, err := c.conn.Write([]byte(cmd))
	return err
}

func (c *Client) readResponse() (string, error) {
	line, err := c.reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	line = strings.TrimRight(line, "\r\n")

	switch line[0] {
	case '+':
		return line[1:], nil
	case '-':
		return "", fmt.Errorf(line[1:])
	case ':':
		return line[1:], nil
	case '$':
		length, err := strconv.Atoi(line[1:])
		if err != nil {
			return "", err
		}
		if length == -1 {
			return "", nil
		}
		buf := make([]byte, length+2)
		_, err = c.reader.Read(buf)
		if err != nil {
			return "", err
		}
		return string(buf[:length]), nil
	default:
		return line, nil
	}
}

func (c *Client) Incr(key string) (int64, error) {
	if err := c.sendCommand("INCR", key); err != nil {
		return 0, err
	}
	resp, err := c.readResponse()
	if err != nil {
		return 0, err
	}
	return strconv.ParseInt(resp, 10, 64)
}

func (c *Client) Expire(key string, seconds int) error {
	if err := c.sendCommand("EXPIRE", key, strconv.Itoa(seconds)); err != nil {
		return err
	}
	_, err := c.readResponse()
	return err
}

func (c *Client) TTL(key string) (int64, error) {
	if err := c.sendCommand("TTL", key); err != nil {
		return 0, err
	}
	resp, err := c.readResponse()
	if err != nil {
		return 0, err
	}
	return strconv.ParseInt(resp, 10, 64)
}

func (c *Client) Get(key string) (string, error) {
	if err := c.sendCommand("GET", key); err != nil {
		return "", err
	}
	return c.readResponse()
}

// Set stores a string value with optional TTL
func (c *Client) Set(key, value string) error {
	if err := c.sendCommand("SET", key, value); err != nil {
		return err
	}
	_, err := c.readResponse()
	return err
}

// SetEx stores a string value with TTL in seconds
// Perfect for cache entries that should expire
func (c *Client) SetEx(key, value string, seconds int) error {
	if err := c.sendCommand("SETEX", key, strconv.Itoa(seconds), value); err != nil {
		return err
	}
	_, err := c.readResponse()
	return err
}

// Del deletes a key from Redis
// Used for cache invalidation — when data changes, delete old cache
func (c *Client) Del(key string) error {
	if err := c.sendCommand("DEL", key); err != nil {
		return err
	}
	_, err := c.readResponse()
	return err
}

// Exists checks if a key exists in Redis
func (c *Client) Exists(key string) (bool, error) {
	if err := c.sendCommand("EXISTS", key); err != nil {
		return false, err
	}
	resp, err := c.readResponse()
	if err != nil {
		return false, err
	}
	return resp == "1", nil
}