package availability

import (
	"context"
	"net"
	"time"
)

// A CDN check has a fixed destination port, sends no application data and
// accepts only public numeric addresses from the project's managed exits.
func transitCheck(ctx context.Context, t Target, dial func(context.Context, string, string) (net.Conn, error)) Sample {
	started := time.Now()
	for attempt := 0; attempt < 2; attempt++ {
		c, e := dial(ctx, "tcp", net.JoinHostPort(t.IP, "2053"))
		if e == nil {
			c.Close()
			return Sample{Code: "ok", TCP: max(1, int(time.Since(started).Milliseconds()))}
		}
		if ctx.Err() != nil {
			return Sample{Code: "unknown"}
		}
	}
	return Sample{Code: "tcp", Elapsed: int(time.Since(started).Milliseconds())}
}
