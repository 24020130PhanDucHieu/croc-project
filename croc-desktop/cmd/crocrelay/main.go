// Command crocrelay runs a croc relay (one control port plus transfer ports)
// on a server, the same relay the desktop app starts from its Relay tab.
//
//	crocrelay -ports 8080,8081,8082,8083,8084 -pass <password>
//
// Clients use `<server-ip>:<first port>` as relay address and the same password.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/schollz/croc/v11/src/models"
	"github.com/schollz/croc/v11/src/tcp"
)

func main() {
	portsFlag := flag.String("ports", "9009,9010,9011,9012,9013", "comma separated ports; the first is the control port")
	pass := flag.String("pass", "", "relay password (empty: croc's default password)")
	flag.Parse()

	var ports []string
	for _, p := range strings.Split(*portsFlag, ",") {
		if p = strings.TrimSpace(p); p != "" {
			ports = append(ports, p)
		}
	}
	if len(ports) < 2 {
		fmt.Fprintln(os.Stderr, "crocrelay: need at least two ports (control + transfer)")
		os.Exit(2)
	}
	password := *pass
	if password == "" {
		password = models.DEFAULT_PASSPHRASE
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	banner := strings.Join(ports[1:], ",")
	errCh := make(chan error, len(ports))
	for i, port := range ports {
		var banners []string
		if i == 0 {
			banners = append(banners, banner)
		}
		go func(portStr string, b ...string) {
			errCh <- tcp.Ignore(tcp.RunCtx(ctx, "info", "", portStr, password, b...))
		}(port, banners...)
	}
	fmt.Printf("crocrelay listening on ports %s\n", strings.Join(ports, ", "))
	select {
	case err := <-errCh:
		if err != nil {
			fmt.Fprintln(os.Stderr, "crocrelay:", err)
			os.Exit(1)
		}
	case <-ctx.Done():
	}
}
