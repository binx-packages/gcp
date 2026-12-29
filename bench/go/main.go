// The same work as ../speed.bx, with Google's own libraries for Go.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"cloud.google.com/go/auth"
	"cloud.google.com/go/auth/credentials"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/option"
	secretmanager "google.golang.org/api/secretmanager/v1"
)

const scope = "https://www.googleapis.com/auth/cloud-platform"

func report(what string, started time.Time, count int, answer int) {
	us := float64(time.Since(started).Nanoseconds()) / float64(count) / 1000
	fmt.Printf("%s|Go|%.4f|%d\n", what, us, answer)
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func open(file []byte) *auth.Credentials {
	c, err := credentials.NewCredentialsFromJSON(credentials.ServiceAccount, file, &credentials.DetectOptions{
		Scopes:           []string{scope},
		UseSelfSignedJWT: true,
	})
	must(err)
	return c
}

func main() {
	ctx := context.Background()
	file, err := os.ReadFile(os.Getenv("BENCH_KEY"))
	must(err)

	at, n := time.Now(), 0
	for i := 0; i < 200; i++ {
		t, err := open(file).Token(ctx)
		must(err)
		if len(t.Value) > 400 {
			n++
		}
	}
	report("a key file to a signed token", at, 200, n)

	creds := open(file)
	_, err = creds.Token(ctx)
	must(err)
	at, n = time.Now(), 0
	for i := 0; i < 200_000; i++ {
		t, err := creds.Token(ctx)
		must(err)
		h := map[string]string{"authorization": t.Type + " " + t.Value}
		if len(h["authorization"]) > 400 {
			n++
		}
	}
	report("the headers with a kept token", at, 200_000, n)

	api, err := secretmanager.NewService(ctx, option.WithAuthCredentials(creds), option.WithEndpoint("http://127.0.0.1:"+os.Getenv("BENCH_PORT")))
	must(err)
	one := "projects/montreal-shop/secrets/db/versions/latest"
	call := func() int {
		v, err := api.Projects.Secrets.Versions.Access(one).Do()
		must(err)
		return len(v.Payload.Data)
	}
	call()

	at, n = time.Now(), 0
	for i := 0; i < 5_000; i++ {
		n += call()
	}
	report("a small call", at, 5_000, n)

	at, n = time.Now(), 0
	for i := 0; i < 5_000; i++ {
		_, err := api.Projects.Secrets.Get("projects/montreal-shop/secrets/gone").Do()
		var e *googleapi.Error
		if errors.As(err, &e) && e.Code == 404 && len(e.Details) == 1 {
			if d, ok := e.Details[0].(map[string]any); ok && d["reason"] == "RESOURCE_NOT_FOUND" {
				n++
			}
		}
	}
	report("a call that fails (404)", at, 5_000, n)

	at, n = time.Now(), 0
	for i := 0; i < 300; i++ {
		all, err := api.Projects.Secrets.List("projects/montreal-shop").Do()
		must(err)
		n += len(all.Secrets) + len(all.Secrets[999].Labels["city"])
	}
	report("a list of 1,000 secrets", at, 300, n)

	at = time.Now()
	var sum atomic.Int64
	var wait sync.WaitGroup
	for i := 0; i < 32; i++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for j := 0; j < 1_000; j++ {
				sum.Add(int64(call()))
			}
		}()
	}
	wait.Wait()
	report("a small call, 32 at a time", at, 32_000, int(sum.Load()))
}
