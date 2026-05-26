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
)

func extractSNI(r io.Reader) (string, int, error) { _ = "STUB: not implemented"; return "", 0, nil }

// ClientHello did not present an SNI extension. Valid packet,
// no hostname.

// Extract the indicated hostname, if any, from the given SNI
// extension bytes.
func parseSNI(b []byte) (string, error) { _ = "STUB: not implemented"; return "", nil }

// No DNS-based SNI present.

const sniExtensionID = 0
const sniHostnameID = 0

// Parse a TLS handshake record as a ClientHello message and extract
// the SNI extension bytes, if any.
func parseHello(b []byte) ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

// We're expecting a stricter TLS parser to run after we've
// proxied, so we ignore any trailing bytes that might be present
// (e.g. another handshake message).

// ClientHello must be at least 34 bytes to reach the first vector
// length byte. The actual minimal size is larger than that, but
// vector() will correctly handle truncated packets.

// TLS 1.0, TLS 1.1, TLS 1.2

// Skip over version and random struct

// We don't technically care about SessionID, but we care that the
// framing is well-formed all the way up to the SNI field, so that
// we are sure that we're pulling the same SNI bytes as the
// eventual TLS implementation.

// Likewise, we're just checking the bare minimum of framing.

// Finally, we reach the extensions.

// No extensions. This is not an error, it just means we have
// no SNI payload.

// Found the SNI extension, return its payload. We don't
// care about anything in the packet beyond this point.

// Successfully parsed all extensions, but there was no SNI.

const maxTLSRecordLength = 16384

// Read one TLS record, which must be for the handshake protocol, from r.
func handshakeRecord(r io.Reader) ([]byte, int, error) {
	_ = "STUB: not implemented"
	return nil, 0, nil
}

// TLS 1.0, TLS 1.1, TLS 1.2

func vector(b []byte, lenBytes int) ([]byte, []byte, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}
