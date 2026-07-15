package main

import "os"

func main() {
	appID := os.Getenv("APP_ID")
	Serve(appID)
}
