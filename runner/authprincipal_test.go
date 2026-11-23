package runner_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/N4darae/shrt/catalog"
	"github.com/N4darae/shrt/catalog/catalogtest"
	"github.com/N4darae/shrt/chain"
	"github.com/N4darae/shrt/config"
	"github.com/N4darae/shrt/diff"
	"github.com/N4darae/shrt/runner"
	"github.com/N4darae/shrt/store"
)

func TestAFreshValueInTheLoginBodyKeepsThePrincipal(t *testing.T) {
	fds := &descriptorpb.FileDescriptorSet{}
	if err := proto.Unmarshal(catalogtest.Descriptor(), fds); err != nil {
		t.Fatal(err)
	}
	for _, m := range fds.File[0].MessageType {
		if m.GetName() == "LoginRequest" {
			m.Field = append(m.Field, &descriptorpb.FieldDescriptorProto{Name: proto.String("client_nonce"), JsonName: proto.String("clientNonce"),
				Number: proto.Int32(9), Type: descriptorpb.FieldDescriptorProto_TYPE_STRING.Enum(), Label: descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum()})
		}
	}
	raw, _ := proto.Marshal(fds)
	cat, err := catalog.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(req.URL.Path, "/Login") {
			_, _ = w.Write([]byte(`{"error":{"code":"OK"},"access_token":"tok-FAKE-123"}`))
			return
		}
		_, _ = w.Write([]byte(`{"error":{"code":"OK"},"id":"t-1","name":"widget"}`))
	}))
	defer srv.Close()
	cfg := testConfig(srv.URL)
	cfg.Auth = &config.Auth{Call: "AuthService/Login", TokenPath: "access_token",
		Body: map[string]any{"username": "staff", "password": "pw-FAKE", "client_nonce": "${uuid}"}}
	r := buildRunner(t, cfg, cat)
	var recs []*runner.Record
	for i := 1; i <= 2; i++ {
		c := &chain.Chain{Name: "p", Steps: []*chain.Step{{ID: "fetch", Call: "ThingService/Fetch", Body: map[string]any{"id": "t-1"}}}}
		if err := c.Normalize(); err != nil {
			t.Fatal(err)
		}
		rec, err := r.Run(context.Background(), c, runner.Options{})
		if err != nil {
			t.Fatal(err)
		}
		recs = append(recs, rec)
	}
	if a, b := recs[0].Steps[0].AuthPrincipal, recs[1].Steps[0].AuthPrincipal; a == "" || a != b {
		t.Fatalf("a ${uuid} nonce in the login body does not make another principal: %q vs %q", a, b)
	}
	spot := &store.SafeSpot{Chain: "p", RunID: "run-1", Steps: recs[0].Steps}
	if changes := diff.CompareRequests(spot, recs[1], nil); len(changes) > 0 {
		t.Fatalf("verify sees no request change: %+v", changes)
	}
}
