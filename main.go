package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/PretendoNetwork/friends/coreevents"
	"github.com/PretendoNetwork/friends/crossnotify"
	"github.com/PretendoNetwork/friends/crosspresence"
	"github.com/PretendoNetwork/friends/erase"
	"github.com/PretendoNetwork/friends/grpc"
	"github.com/PretendoNetwork/friends/nex"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	gs, lis := grpc.NewServer()
	admin := erase.NewServer()
	errs := make(chan error, 2)
	go func() { errs <- gs.Serve(lis) }()
	if admin != nil {
		go func() { errs <- admin.ListenAndServe() }()
	}

	go nex.StartAuthenticationServer()
	go nex.StartSecureServer()
	go coreevents.Start()
	go coreevents.PurgeOrphans()
	// Wii U and 3DS presence into the account core, and friends live on other
	// platforms back out to the consoles here.
	go crosspresence.Start(crossnotify.Tick)

	select {
	case err := <-errs:
		log.Fatalf("listener stopped: %v", err)
	case <-ctx.Done():
	}
	stop()
	drain(6*time.Second, gs, admin)
}
