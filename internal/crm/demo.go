package crm

import (
	"context"
	"net/http"

	"github.com/eigen-hq/eigen-kit/app"
	"github.com/eigen-hq/eigen-kit/who"
)

var demoPeople = []who.Person{}

func demo(ctx context.Context, k *app.Kit) error { return nil }

func demoModel(k *app.Kit) http.RoundTripper { return nil }
