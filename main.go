package main

import (
	"flag"
	"log"
)

func main() {
	t := mustToken()
	// tgClient = telegram.New(token)

	// fetcher = fetcher.New()

	// processor = fetcher.New()

	// consumer.Start(fetcher, processor)

}

func mustToken() string {
	token := flag.String(
		"token-bot-token",
		"",
		"token fir access ti telegram bot",
	)

	flag.Parse()

	if *token == "" {
		log.Fatal("token is not specified")
	}

	return *token
}
