package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

func envOr(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func run(ctx context.Context, name string, repeat int, upper bool) error {
	if repeat < 1 {
		return fmt.Errorf("repeat must be at least 1")
	}

	message := fmt.Sprintf("Hello, %s", name)
	if upper {
		message = strings.ToUpper(message)
	}

	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()

	for i := 0; i < repeat; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			fmt.Println(message)
		}
	}

	return nil
}

func main() {
	name := flag.String("name", envOr("WORKBOOK_NAME", "gopher"), "name to greet")
	repeat := flag.Int("n", 1, "number of greetings")
	upper := flag.Bool("upper", false, "print uppercase output")
	timeout := flag.Duration("timeout", 2*time.Second, "overall timeout")

	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	if err := run(ctx, *name, *repeat, *upper); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
