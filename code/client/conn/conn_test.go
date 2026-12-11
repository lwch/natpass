package conn

import (
	"net"
	"testing"

	"github.com/lwch/natpass/code/client/global"
	"github.com/lwch/natpass/code/hash"
)

func TestConnectReportsInsecureTLSHandshakeFailure(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	go func() {
		peer, err := listener.Accept()
		if err == nil {
			peer.Close()
		}
	}()

	client := &Conn{cfg: &global.Configure{
		Server:      listener.Addr().String(),
		UseSSL:      true,
		SSLInsecure: true,
		Hasher:      hash.New("test", 60),
	}}
	defer client.close()

	if err := client.connect(); err == nil {
		t.Fatal("connect succeeded after the peer closed during the TLS handshake")
	}
	if client.conn != nil {
		t.Fatal("connect saved a connection after the TLS handshake failed")
	}
}
