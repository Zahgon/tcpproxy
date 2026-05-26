// Copyright 2017 Google Inc.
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

package tcpproxy

import (
	"bufio"
	"context"
	"io"
	"net"
)

// AddSNIRoute appends a route to the ipPort listener that routes to
// dest if the incoming TLS SNI server name is sni. If it doesn't
// match, rule processing continues for any additional routes on
// ipPort.
//
// The ipPort is any valid net.Listen TCP address.
func (p *Proxy) AddSNIRoute(ipPort, sni string, dest Target) { _ = "STUB: not implemented"; return }

// AddSNIMatchRoute appends a route to the ipPort listener that routes
// to dest if the incoming TLS SNI server name is accepted by
// matcher. If it doesn't match, rule processing continues for any
// additional routes on ipPort.
//
// The ipPort is any valid net.Listen TCP address.
func (p *Proxy) AddSNIMatchRoute(ipPort string, matcher Matcher, dest Target) {
	_ = "STUB: not implemented"
	return
}

// SNITargetFunc is the func callback used by Proxy.AddSNIRouteFunc.
type SNITargetFunc func(ctx context.Context, sniName string) (t Target, ok bool)

// AddSNIRouteFunc adds a route to ipPort that matches an SNI request and calls
// fn to map its nap to a target.
func (p *Proxy) AddSNIRouteFunc(ipPort string, fn SNITargetFunc) { _ = "STUB: not implemented"; return }

type sniMatch struct {
	matcher Matcher
	target  Target

	// Alternatively, if targetFunc is non-nil, it's used instead:
	targetFunc SNITargetFunc
}

func (m sniMatch) match(br *bufio.Reader) (Target, string) {
	_ = "STUB: not implemented"
	return *new(Target), ""
}

// clientHelloServerName returns the SNI server name inside the TLS ClientHello,
// without consuming any bytes from br.
// On any error, the empty string is returned.
func clientHelloServerName(br *bufio.Reader) (sni string) { _ = "STUB: not implemented"; return "" }

// Not TLS.

// ignoring version in hdr[1:3]

// sniSniffConn is a net.Conn that reads from r, fails on Writes,
// and crashes otherwise.
type sniSniffConn struct {
	r        io.Reader
	net.Conn // nil; crash on any unexpected use
}

func (c sniSniffConn) Read(p []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }
func (sniSniffConn) Write(p []byte) (int, error)  { _ = "STUB: not implemented"; return 0, nil }
