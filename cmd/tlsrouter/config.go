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
	"io"
	"regexp"
	"sync"
)

// A Route maps a match on a domain name to a backend.
type Route struct {
	match     *regexp.Regexp
	backend   string
	proxyInfo bool
}

// Config stores the TLS routing configuration.
type Config struct {
	mu     sync.Mutex
	routes []Route
}

func dnsRegex(s string) (*regexp.Regexp, error) { _ = "STUB: not implemented"; return nil, nil }

// Match returns the backend for hostname, and whether to use the PROXY protocol.
func (c *Config) Match(hostname string) (string, bool) { _ = "STUB: not implemented"; return "", false }

// Read replaces the current Config with one read from r.
func (c *Config) Read(r io.Reader) error { _ = "STUB: not implemented"; return nil }

// Comment, ignore.

// TODO: multiple backends?

// ReadFile replaces the current Config with one read from path.
func (c *Config) ReadFile(path string) error { _ = "STUB: not implemented"; return nil }

// ReadString replaces the current Config with one read from cfg.
func (c *Config) ReadString(cfg string) error { _ = "STUB: not implemented"; return nil }
