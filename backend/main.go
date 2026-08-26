package main

import (
	"time"
)

func main() {
	config := loadConfig()
	app := newOpsApp(seedOpsRecords())
	server := newEnterpriseServer(":"+config.Port, newOpsMux(newUnitStore(), app))
	cancel := startOpsBackground(app)
	defer stopOpsBackground(app, cancel, 50*time.Millisecond)
	if err := serveHTTP(server); err != nil {
		panic(err)
	}
}
