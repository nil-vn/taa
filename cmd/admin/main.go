// Command admin is the operational administration entrypoint.
package main

import "recruitment-automation/internal/platform/database"

func main() {
	// Migration and administrative commands are introduced by WP-02.
	_ = database.DriverName
}
