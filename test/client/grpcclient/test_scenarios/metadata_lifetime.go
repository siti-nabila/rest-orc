package test_scenarios

import (
	"context"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/siti-nabila/rest-orc/internal/client/grpcclient"
	"github.com/siti-nabila/rest-orc/test/client/grpcclient/fixtures"
	"github.com/valyala/fasthttp"
	"golang.org/x/net/http2/hpack"
	"google.golang.org/grpc/metadata"
)

func metadataClient(t *testing.T) *grpcclient.Client {
	t.Helper()
	client, err := grpcclient.New(fixtures.ValidConfig())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := client.Close(); err != nil {
			t.Error(err)
		}
	})
	return client
}

func requestMetadataOwnsHeaderValues(t *testing.T) {
	client := metadataClient(t)
	app := fiber.New()
	ctx := app.AcquireCtx(&fasthttp.RequestCtx{})
	defer app.ReleaseCtx(ctx)
	want := metadata.MD{}
	borrowed := metadata.MD{}
	for _, name := range []string{"authorization", "idempotency-key", "version", "x-request-id", "accept-language"} {
		value := "header-value-" + name
		ctx.Request().Header.Set(name, value)
		borrowed.Set(name, ctx.Get(name))
		want.Set(name, value)
	}
	parent := metadata.NewOutgoingContext(context.Background(), borrowed)
	parent = metadata.AppendToOutgoingContext(parent, "x-extra", ctx.Get("x-request-id"), "x-extra", "stable-second-value")
	want.Set("x-extra", want.Get("x-request-id")[0], "stable-second-value")
	request, cancel := client.RequestContext(parent)
	defer cancel()
	for name := range borrowed {
		ctx.Request().Header.Set(name, strings.Repeat("z", len(borrowed.Get(name)[0])))
	}
	if borrowed.Get("authorization")[0] == want.Get("authorization")[0] {
		t.Fatal("test did not reuse the Fiber header buffer")
	}
	got, ok := metadata.FromOutgoingContext(request)
	if !ok || !reflect.DeepEqual(got, want) {
		t.Fatal("outbound metadata changed after the HTTP header buffer was reused")
	}
	// Metadata slices from another request must also remain independent.
	other, cancelOther := client.RequestContext(parent)
	defer cancelOther()
	otherMD, _ := metadata.FromOutgoingContext(other)
	otherMD.Set("authorization", "another-request")
	got, _ = metadata.FromOutgoingContext(request)
	if !reflect.DeepEqual(got, want) {
		t.Fatal("another request changed the retained metadata")
	}
}

func requestMetadataSurvivesHPACKEviction(t *testing.T) {
	client := metadataClient(t)
	app := fiber.New()
	ctx := app.AcquireCtx(&fasthttp.RequestCtx{})
	defer app.ReleaseCtx(ctx)
	for iteration := range 16 {
		original := fmt.Sprintf("Bearer test-%02d-%s", iteration, strings.Repeat("a", 350))
		ctx.Request().Header.Set(fiber.HeaderAuthorization, original)
		parent := metadata.NewOutgoingContext(context.Background(), metadata.Pairs("authorization", ctx.Get(fiber.HeaderAuthorization)))
		request, cancel := client.RequestContext(parent)
		md, _ := metadata.FromOutgoingContext(request)
		encoder := hpack.NewEncoder(io.Discard)
		if err := encoder.WriteField(hpack.HeaderField{Name: "authorization", Value: md.Get("authorization")[0]}); err != nil {
			cancel()
			t.Fatal(err)
		}
		cancel()
		// A completed RPC's headers remain in HPACK's connection-level table.
		// Reusing the HTTP buffer must not mutate its keys before eviction.
		ctx.Request().Header.Set(fiber.HeaderAuthorization, strings.Repeat("z", len(original)))
		encoder.SetMaxDynamicTableSize(0)
		ctx.Request().Header.Set(fiber.HeaderAuthorization, original)
		if err := encoder.WriteField(hpack.HeaderField{Name: "authorization", Value: original}); err != nil {
			t.Fatal(err)
		}
	}
}
