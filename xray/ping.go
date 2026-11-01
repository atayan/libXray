package xray

import (
	"github.com/xtls/libxray/nodep"
)

// Ping Xray config and find the delay and country code of its outbound.
// configPath means the config.json file path.
// timeout means how long the http request will be cancelled if no response, in units of seconds.
// url means the website we use to test speed. "https://www.google.com" is a good choice for most cases.
// proxy means the local http/socks5 proxy, like "socks5://[::1]:1080".
func Ping(configJSON string, timeout int, url string, proxy string) (int64, error) {
	t, err := PingWith(configJSON, timeout, url, proxy, "", 0)
	return t.FirstByte, err
}

// PingWith is Ping with a choice of method: "HEAD" (default) only waits for
// the response headers; "GET" downloads the whole body uncompressed and
// fails if it is shorter than minBytes — see nodep.MeasureTimingWith.
func PingWith(configJSON string, timeout int, url string, proxy string, method string, minBytes int64) (nodep.Timing, error) {
	failed := nodep.Timing{FirstByte: nodep.PingDelayError, Total: nodep.PingDelayError}
	server, err := StartXrayFromJSON(configJSON)
	if err != nil {
		return failed, err
	}

	if err := server.Start(); err != nil {
		return failed, err
	}
	defer server.Close()

	return nodep.MeasureTimingWith(timeout, url, proxy, method, minBytes)
}
