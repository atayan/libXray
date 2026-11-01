package nodep

import (
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"strings"
	"time"
)

const (
	PingDelayTimeout int64 = 11000
	PingDelayError   int64 = 10000
)

// get the delay of some outbound.
// timeout means how long the http request will be cancelled if no response, in units of seconds.
// url means the website we use to test speed. "https://www.google.com" is a good choice for most cases.
// proxy means the local http/socks5 proxy, like "socks5://[::1]:1080". If proxy is empty, it means no proxy.
func MeasureDelay(timeout int, url string, proxy string) (int64, error) {
	t, err := MeasureTimingWith(timeout, url, proxy, "", 0)
	return t.FirstByte, err
}

// Timing of one ping. FirstByte is the time until the first byte of the
// response arrived — what to show as the ping. Total also covers reading
// the whole body; for HEAD the two are the same.
type Timing struct {
	FirstByte int64
	Total     int64
}

// MeasureTimingWith is MeasureDelay with a choice of method. "GET" downloads
// the whole body with compression disabled (so the bytes on the wire are the
// file's real size) and fails on a non-2xx status or a body shorter than
// minBytes. Anything else is HEAD. On error both timings carry the error
// code (PingDelayError / PingDelayTimeout).
func MeasureTimingWith(timeout int, url string, proxy string, method string, minBytes int64) (Timing, error) {
	httpTimeout := time.Second * time.Duration(timeout)
	c, err := CoreHTTPClient(httpTimeout, proxy)
	if err != nil {
		return Timing{PingDelayError, PingDelayError}, err
	}
	if !strings.EqualFold(method, http.MethodGet) {
		delay, err := PingHTTPRequest(c, url, timeout)
		return Timing{delay, delay}, err
	}
	if tr, ok := c.Transport.(*http.Transport); ok {
		tr.DisableCompression = true
	}
	return DownloadHTTPRequest(c, url, timeout, minBytes)
}

// DownloadHTTPRequest GETs url and reads the whole body: the time to the
// first response byte, and to the last one. Errors are classified like
// PingHTTPRequest's.
func DownloadHTTPRequest(c *http.Client, url string, timeout int, minBytes int64) (Timing, error) {
	start := time.Now()
	fail := func(err error) (Timing, error) {
		delay := time.Since(start).Milliseconds()
		precision := delay - int64(timeout)*1000
		if math.Abs(float64(precision)) < 50 {
			return Timing{PingDelayTimeout, PingDelayTimeout}, err
		}
		return Timing{PingDelayError, PingDelayError}, err
	}
	var firstByte time.Duration
	trace := &httptrace.ClientTrace{
		GotFirstResponseByte: func() { firstByte = time.Since(start) },
	}
	req, _ := http.NewRequest(http.MethodGet, url, nil)
	req = req.WithContext(httptrace.WithClientTrace(req.Context(), trace))
	resp, err := c.Do(req)
	if err != nil {
		return fail(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return Timing{PingDelayError, PingDelayError}, fmt.Errorf("unexpected status %s", resp.Status)
	}
	n, err := io.Copy(io.Discard, resp.Body)
	if err != nil {
		return fail(err)
	}
	if n < minBytes {
		return Timing{PingDelayError, PingDelayError}, fmt.Errorf("body is %d bytes, expected at least %d", n, minBytes)
	}
	return Timing{FirstByte: firstByte.Milliseconds(), Total: time.Since(start).Milliseconds()}, nil
}

func CoreHTTPClient(timeout time.Duration, proxy string) (*http.Client, error) {
	tr := &http.Transport{
		DisableKeepAlives: true,
	}

	if len(proxy) > 0 {
		tr.Proxy = func(r *http.Request) (*url.URL, error) {
			return url.Parse(proxy)
		}
	}

	c := &http.Client{
		Transport: tr,
		Timeout:   timeout,
	}

	return c, nil
}

func PingHTTPRequest(c *http.Client, url string, timeout int) (int64, error) {
	start := time.Now()
	req, _ := http.NewRequest("HEAD", url, nil)
	_, err := c.Do(req)
	delay := time.Since(start).Milliseconds()
	if err != nil {
		precision := delay - int64(timeout)*1000
		if math.Abs(float64(precision)) < 50 {
			return PingDelayTimeout, err
		} else {
			return PingDelayError, err
		}
	}
	return delay, nil
}
