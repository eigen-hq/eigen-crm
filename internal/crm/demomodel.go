package crm

import (
	"net/http"

	"github.com/eigen-hq/eigen-kit/app"
)

func demoModel(k *app.Kit) http.RoundTripper { return &fake{k} }

type fake struct{ k *app.Kit }

func (f *fake) RoundTrip(r *http.Request) (*http.Response, error) { return nil, http.ErrNotSupported }
