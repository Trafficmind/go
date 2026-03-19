package main

import (
	"context"
	"fmt"
	"log"
	"os"

	trafficmind "github.com/trafficmind/go"
	"github.com/trafficmind/go/domains"
)

func main() {
	// Required env:
	//   TRAFFICMIND_AUTH_KEY
	//   TRAFFICMIND_AUTH_EMAIL
	//
	// Optional env:
	//   TRAFFICMIND_BASE_URL (staging/private deployments). If empty, SDK default baseURL is used.

	apiKey := os.Getenv("TRAFFICMIND_AUTH_KEY")
	apiEmail := os.Getenv("TRAFFICMIND_AUTH_EMAIL")
	baseURL := os.Getenv("TRAFFICMIND_BASE_URL")

	if apiKey == "" || apiEmail == "" {
		log.Fatal("missing required env: TRAFFICMIND_AUTH_KEY or TRAFFICMIND_AUTH_EMAIL")
	}

	opts := []trafficmind.Option{}
	if baseURL != "" {
		opts = append(opts, trafficmind.WithBaseURL(baseURL))
	}

	client, err := trafficmind.New(apiKey, apiEmail, opts...)
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	// 1) List domains
	domainsPage, err := client.Domains.List(ctx, domains.ListParams{Page: 1, PageSize: 20})

	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("domains: %d\n", len(domainsPage.Payload.Items))
	if len(domainsPage.Payload.Items) == 0 {
		fmt.Println("no domains - create one first")
		return
	}

	fmt.Printf("%v\n", domainsPage)
}
