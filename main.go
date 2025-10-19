package main

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/uranoxyd/govrageremote.v1"
)

func main() {
	fmt.Println("Space Engineers idle watcher started")
	client := govrageremote.NewVRageRemoteClient(os.Getenv("SE_URL"), os.Getenv("SE_PWD"))

	empty_loops := 0
	for empty_loops < 3 {
		time.Sleep(5 * time.Minute)
		players, err := client.GetPlayers()

		if err != nil {
			fmt.Println("Unable to fetch players")
		} else if len(players.Data.Players) == 0 {
			fmt.Printf("There are no players online (empty for %d loops)\n", empty_loops)
			empty_loops++
		} else {
			fmt.Println("Therea are players online")
			empty_loops = 0
		}
	}

	fmt.Println("Server empty threshold reached, attempting shutdown")
	err := client.StopServer()
	if err == nil {
		fmt.Println("Server shutdown sent")
		os.Exit(0)
	} else {
		fmt.Println("Unable to trigger shutdown")
	}
}
