// Copyright 2016 Google Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"flag"
	"log"
	"net"
	"sync"
	"time"
)

var (
	cfgFile      = flag.String("conf", "", "configuration file")
	listen       = flag.String("listen", ":443", "listening port")
	helloTimeout = flag.Duration("hello-timeout", 3*time.Second, "how long to wait for the TLS ClientHello")
)

func main() {
	flag.Parse()

	p := &Proxy{}
	if err := p.Config.ReadFile(*cfgFile); err != nil {
		log.Fatalf("Failed to read config %q: %s", *cfgFile, err)
	}

	log.Fatalf("%s", p.ListenAndServe(*listen))
}

// Proxy routes connections to backends based on a Config.
type Proxy struct {
	Config Config
	l      net.Listener
}

// Serve accepts connections from l and routes them according to TLS SNI.
func (p *Proxy) Serve(l net.Listener) error { _ = "STUB: not implemented"; return nil }

// ListenAndServe creates a listener on addr calls Serve on it.
func (p *Proxy) ListenAndServe(addr string) error { _ = "STUB: not implemented"; return nil }

// A Conn handles the TLS proxying of one user connection.
type Conn struct {
	*net.TCPConn
	config *Config

	tlsMinor    int
	hostname    string
	backend     string
	backendConn *net.TCPConn
}

func (c *Conn) logf(msg string, args ...interface{}) { _ = "STUB: not implemented"; return }

func (c *Conn) abort(alert byte, msg string, args ...interface{}) {
	_ = "STUB: not implemented"
	return
}

// Do NOT send the alert if we can't set a write deadline,
// that could result in leaking a connection for an extended
// period.

func (c *Conn) internalError(msg string, args ...interface{}) { _ = "STUB: not implemented"; return }
func (c *Conn) sniFailed(msg string, args ...interface{})     { _ = "STUB: not implemented"; return }

func (c *Conn) proxy() { _ = "STUB: not implemented"; return }

// If the backend supports the HAProxy PROXY protocol, give it the
// real source information about the connection.

// Replay the piece of the handshake we had to read to do the
// routing, then blindly proxy any other bytes.

func proxy(wg *sync.WaitGroup, a, b net.Conn) { _ = "STUB: not implemented"; return }
