package main

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

type Client struct {
	addr string

	ctx    []string
	reader *bufio.Reader
}

func (c *Client) ClientHelp() {
	fmt.Print(`Commands:
	1. help - Help info
	2. paste - Send paste to server(reads input until Ctrl-D). Outputs key
	3. list - Lists all sent keys
	4. get [key] - Get paste by key
	5. quit
`)
}

func (c *Client) ClientPaste() {
	text, err := io.ReadAll(c.reader)
	if err != nil {
		fmt.Println(err)
		return
	}
	body := strings.NewReader(string(text))
	respone, err := http.Post("http://"+c.addr+"/paste", "text/html", body)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer respone.Body.Close()
	key, err := io.ReadAll(respone.Body)
	if err != nil {
		fmt.Println("Error while reading response body:", err)
		return
	}
	c.ctx = append(c.ctx, string(key))
	fmt.Println(string(key))
}

func (c *Client) ClientList() {
	for ind, key := range c.ctx {
		fmt.Printf("%d. %s\n", ind+1, key)
	}
}

func (c *Client) ClientGet(key string) {
	response, err := http.Get("http://" + c.addr + "/get?id=" + key)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer response.Body.Close()
	_, err = io.Copy(os.Stdout, response.Body)
	fmt.Println()
	if err != nil {
		fmt.Println(err)
	}
}

func (c *Client) RunClient(addr string) {
	c.reader = bufio.NewReader(os.Stdin)
	c.addr = addr
	for {
		fmt.Printf("[Pastebin]: ")
		line, err := c.reader.ReadString('\n')
		if err != nil {
			fmt.Println(err)
			continue
		}
		cmds := strings.Fields(line)
		if len(cmds) == 0 {
			continue
		}

		switch strings.ToLower(cmds[0]) {
		case "help":
			c.ClientHelp()
		case "h":
			c.ClientHelp()
		case "paste":
			c.ClientPaste()
		case "p":
			c.ClientPaste()
		case "list":
			c.ClientList()
		case "l":
			c.ClientList()
		case "get":
			if len(cmds) < 2 {
				fmt.Println("get: not enough arguments")
			} else {
				c.ClientGet(cmds[1])
			}
		case "g":
			if len(cmds) < 2 {
				fmt.Println("get: not enough arguments")
			} else {
				c.ClientGet(cmds[1])
			}
		case "quit":
			goto EndEventLoop
		case "q":
			goto EndEventLoop
		default:
			fmt.Println("Unknown command:", cmds[0])
			fmt.Println("help - for help")
		}
	}
EndEventLoop:
}
