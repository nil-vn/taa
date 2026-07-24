// Command api is the HTTP API entrypoint.
package main

import "recruitment-automation/internal/platform/httpx"

func main() {
	// Server lifecycle and routes are introduced by WP-02.
	_ = httpx.NewRouter()
}
