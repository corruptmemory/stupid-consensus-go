package main

import (
	"fmt"
	"net/netip"
	"os"
	"strings"
	"time"

	"github.com/jessevdk/go-flags"
)

type Args struct {
	Address               string        `short:"a" long:"multicast-address" description:"The UDP multicast address to use" default:"224.0.0.1"`
	Port                  int           `short:"p" long:"multicast-port" description:"The UDP multicast port to use" default:"9099"`
	LeaderResponseTimeout time.Duration `short:"L" long:"leader-response-timeout" description:"Timeout for the leader request" default:"1s"`
	ElectionTimeout       time.Duration `short:"E" long:"election-timeout" description:"The maximum length of an election" default:"1s"`
	NodeStartPort         int           `short:"P" long:"node-start-port" description:"The port address where the node addresses begin" default:"10099"`
	NodeCount             int           `short:"N" long:"node-count" description:"The node count to simulate" default:"3"`
}

func (a *Args) validate() (err error) {
	a.Address = strings.TrimSpace(a.Address)
	if len(a.Address) == 0 {
		return fmt.Errorf("multicast-address is required and cannot be empty")
	}
	addr, err := netip.ParseAddr(a.Address)
	if err != nil {
		return fmt.Errorf("invalid multicast address '%s': %v", a.Address, err)
	}
	if !addr.IsMulticast() {
		return fmt.Errorf("'%s' is not a multicast addess", a.Address)
	}

	if a.Port < 0 || a.Port > 65535 {
		return fmt.Errorf("invalid port %d, must be between 0 and 65535 inclusive", a.Port)
	}

	if a.LeaderResponseTimeout <= 0 {
		return fmt.Errorf("leader-response-timeout must be strictly positive")
	}
	if a.ElectionTimeout <= 0 {
		return fmt.Errorf("election-timeout must be strictly positive")
	}
	if a.NodeCount <= 0 {
		return fmt.Errorf("node-count must be strictly positive")
	}
	if a.NodeStartPort < 0 || (a.NodeStartPort+a.NodeCount > 65535) {
		return fmt.Errorf("node-start-port must be greater than or equal to 0 and less than (65535-<node-count>): %d", 65535-a.NodeCount)
	}

	return nil
}

type multicastInfo struct {
	leaderResponseTimeout time.Duration
	electionTimeout       time.Duration
	address               string
	port                  int
}

func node(mi multicastInfo, listenPort int) {

}

func main() {
	var args Args
	parser := flags.NewParser(&args, flags.Default)
	if _, err := parser.Parse(); err != nil {
		if flagsErr, ok := err.(*flags.Error); ok && flagsErr.Type == flags.ErrHelp {
			os.Exit(0)
		}
		os.Exit(1)
	}

	err := args.validate()
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

}
