package email

import (
	"bytes"
	"net"
	"net/smtp"
	"strings"
	"testing"
	"time"
)

type smtpTestConn struct {
	net.Conn
	replies *strings.Reader
	sent    bytes.Buffer
}

func (c *smtpTestConn) Read(p []byte) (int, error)  { return c.replies.Read(p) }
func (c *smtpTestConn) Write(p []byte) (int, error) { return c.sent.Write(p) }
func (c *smtpTestConn) Close() error                { return nil }

func poolWithTestClient(t *testing.T) (*Pool, *smtpTestConn) {
	p, err := NewPool("localhost:25", 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	conn := &smtpTestConn{replies: strings.NewReader(
		"220 localhost\r\n250 localhost\r\n250 Sender OK\r\n" +
			"250 Recipient OK\r\n354 Send data\r\n250 Accepted\r\n")}
	c, err := smtp.NewClient(conn, "localhost")
	if err != nil {
		t.Fatal(err)
	}
	p.clients <- &client{Client: c}
	return p, conn
}

func TestPoolRejectsInvalidFromWithSender(t *testing.T) {
	for _, from := range []string{"", "invalid address"} {
		p, conn := poolWithTestClient(t)
		e := NewEmail()
		e.From = from
		e.Sender = "bounce@example.com"
		e.To = []string{"reader@example.com"}
		e.Text = []byte("hello")
		if err := p.Send(e, time.Second); err == nil || strings.Contains(conn.sent.String(), "MAIL FROM:") {
			t.Errorf("expected rejection before MAIL FROM for %q, got %v and %q", from, err, conn.sent.String())
		}
	}
}

func TestPoolSendEnvelopeSender(t *testing.T) {
	p, conn := poolWithTestClient(t)

	e := NewEmail()
	e.From = "Author <author@example.com>"
	e.Sender = "Bounces <bounce@example.com>"
	e.To = []string{"reader@example.com"}
	e.Text = []byte("hello")
	if err := p.Send(e, time.Second); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"MAIL FROM:<bounce@example.com>", `From: "Author" <author@example.com>`} {
		if !strings.Contains(conn.sent.String(), "\r\n"+want+"\r\n") {
			t.Errorf("missing %q in SMTP transaction:\n%s", want, conn.sent.String())
		}
	}
}
