// Package ilysha knows how to reach the IlyshaGram server: its MTProto
// address, its home data centre, and the RSA key it answers key exchange with.
//
// IlyshaGram is a private gramsrv deployment. gramsrv signs its own MTProto
// key exchange instead of using Telegram's production RSA keys, and it serves
// the public half at GET /owpengram/server-info on the MTProto listener. A
// stock gotd client trusts Telegram's keys, so the fork passes the key it reads
// here through telegram.Options.PublicKeys.
package ilysha

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gotd/td/exchange"
	"github.com/gotd/td/telegram/dcs"
	"github.com/gotd/td/tg"
)

const (
	// DefaultAddress is the MTProto listener of the IlyshaGram deployment.
	// Port 2401 is the public-link web listener; MTProto is 2398.
	DefaultAddress = "26.97.4.152:2398"
	// DefaultDC is the data-centre id the deployment advertises.
	DefaultDC = 2
	// ServerInfoPath is the gramsrv discovery endpoint on the MTProto port.
	ServerInfoPath = "/owpengram/server-info"
)

// Info is what gramsrv publishes about itself. Only the fields the client
// needs are decoded; the server may add more.
type Info struct {
	DCID            int    `json:"dc_id"`
	RSAPublicKeyPEM string `json:"rsa_public_key_pem"`
	Name            string `json:"name"`
	Description     string `json:"description"`
}

// EmbeddedPublicKey is the IlyshaGram key observed when this client was
// written. It is only a fallback for a server that is briefly unreachable at
// startup; whenever /owpengram/server-info answers, its key wins.
const EmbeddedPublicKey = `-----BEGIN RSA PUBLIC KEY-----
MIIBCgKCAQEAxF//0M0+/5PzgdNagTX+J+dJgr75ZCTuiG8i4x7YwmJF+jiOGCjm
7X7BLCaMc1+hOZYDL3+Gvle/AKykW1qouaCJMVx/H+2l8LFXLelZ2PLawTb8A7Bl
TqWzL3db5BugMNWziL9TuhR8In1bwKY07QVpR9in5zjAsAGLBk+mGt0DnVyMf1Xo
p2lLCFNmm0F4ykcAeaLCCIPbGWddliLY8xEEhI4GO2l1U3kZMwIOdOnAGJFtgUAo
Te+FHR6F1s9adCVZB1teL/hf9R+WmekJwygVz0MYEH7y6U49T45+/W7OF6X6g0W0
j1uSSrsY4qN7twxbTad9zdGZ7ys+9v+PuQIDAQAB
-----END RSA PUBLIC KEY-----
`

// Resolved is everything a gotd client needs to talk to the deployment.
type Resolved struct {
	Address    string
	DC         int
	DCList     dcs.List
	PublicKeys []exchange.PublicKey
	Name       string
}

// NormalizeAddress accepts host:port, http(s)://host:port and a bare host.
// A bare host gets the MTProto port, not the public web port.
func NormalizeAddress(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		raw = DefaultAddress
	}
	if strings.Contains(raw, "://") {
		u, err := url.Parse(raw)
		if err != nil {
			return "", fmt.Errorf("server address %q: %w", raw, err)
		}
		raw = u.Host
	}
	host, port, err := net.SplitHostPort(raw)
	if err != nil {
		// No port: add the MTProto default.
		host, port = raw, strconv.Itoa(portOf(DefaultAddress))
		if strings.Contains(host, ":") && !strings.HasPrefix(host, "[") {
			// Bare IPv6 without brackets.
			host = "[" + host + "]"
		}
	}
	if host == "" {
		return "", fmt.Errorf("server address %q has no host", raw)
	}
	p, err := strconv.Atoi(port)
	if err != nil || p < 1 || p > 65535 {
		return "", fmt.Errorf("server address %q has no valid port", raw)
	}
	return net.JoinHostPort(strings.Trim(host, "[]"), strconv.Itoa(p)), nil
}

func portOf(address string) int {
	_, port, err := net.SplitHostPort(address)
	if err != nil {
		return 2398
	}
	p, err := strconv.Atoi(port)
	if err != nil || p == 0 {
		return 2398
	}
	return p
}

// Resolve asks the deployment for its key and home DC, falling back to the
// embedded key and default DC if /owpengram/server-info cannot be read. A
// reachable server therefore always gets the current key, while a temporary
// network failure does not stop the client from starting and reconnecting.
func Resolve(ctx context.Context, address string) (Resolved, error) {
	addr, err := NormalizeAddress(address)
	if err != nil {
		return Resolved{}, err
	}
	resolved := Resolved{
		Address: addr,
		DC:      DefaultDC,
		DCList:  DCList(addr, DefaultDC),
	}
	pub, err := ParsePublicKey(EmbeddedPublicKey)
	if err != nil {
		return Resolved{}, fmt.Errorf("embedded IlyshaGram public key: %w", err)
	}
	resolved.PublicKeys = []exchange.PublicKey{{RSA: pub}}

	info, err := Fetch(ctx, addr)
	if err != nil {
		return resolved, err
	}
	if info.DCID > 0 {
		resolved.DC = info.DCID
		resolved.DCList = DCList(addr, info.DCID)
	}
	if info.RSAPublicKeyPEM != "" {
		pub, err := ParsePublicKey(info.RSAPublicKeyPEM)
		if err != nil {
			return resolved, fmt.Errorf("server public key: %w", err)
		}
		resolved.PublicKeys = []exchange.PublicKey{{RSA: pub}}
	}
	resolved.Name = info.Name
	return resolved, nil
}

// DCList is a one-data-centre list pointing at the deployment. gramsrv is a
// single backend; media and messages stay on the same address.
func DCList(address string, dc int) dcs.List {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return dcs.List{}
	}
	p, err := strconv.Atoi(port)
	if err != nil {
		return dcs.List{}
	}
	return dcs.List{Options: []tg.DCOption{{
		ID:        dc,
		IPAddress: host,
		Port:      p,
		Static:    true,
	}}}
}

// Fetch reads /owpengram/server-info. The endpoint is HTTP on the MTProto
// listener, so it is a plain GET with a short timeout.
func Fetch(ctx context.Context, address string) (Info, error) {
	addr, err := NormalizeAddress(address)
	if err != nil {
		return Info{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+addr+ServerInfoPath, nil)
	if err != nil {
		return Info{}, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return Info{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Info{}, fmt.Errorf("server-info: HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Info{}, err
	}
	var info Info
	if err := json.Unmarshal(body, &info); err != nil {
		return Info{}, fmt.Errorf("server-info: %w", err)
	}
	return info, nil
}

// ParsePublicKey accepts the PEM gramsrv publishes: PKIX or PKCS#1.
func ParsePublicKey(text string) (*rsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(text))
	if block == nil {
		return nil, fmt.Errorf("no PEM block")
	}
	if key, err := x509.ParsePKIXPublicKey(block.Bytes); err == nil {
		if pub, ok := key.(*rsa.PublicKey); ok {
			return pub, nil
		}
		return nil, fmt.Errorf("PEM holds %T, not an RSA public key", key)
	}
	pub, err := x509.ParsePKCS1PublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	return pub, nil
}
