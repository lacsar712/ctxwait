package main

import (
	"context"
	"fmt"
	"time"
	"example.com/ctxwait/internal/wait"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	fmt.Println(wait.Until(ctx, time.Second))
}
