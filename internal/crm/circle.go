package crm

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/words"
)

// most is how many companies one answer holds.
const most = 10000

// Only picks a part of all companies.
type Only string

const (
	onlyCustomers Only = "customers"
	onlyOpen      Only = "open"
	onlyQuiet     Only = "quiet"
	onlyNever     Only = "never"
)

const quietAfter = 31 // days

func (o Only) where() string {
	switch o {
	case onlyCustomers:
		return `AND d.stage='won' `
	case onlyOpen:
		return `AND EXISTS (SELECT 1 FROM deal WHERE company_id=c.id AND stage NOT IN ('won','lost')) `
	case onlyQuiet:
		return `AND coalesce(d.stage,'')<>'lost' AND l.at<'` + store.Time(time.Now().AddDate(0, 0, -quietAfter)) + `' `
	case onlyNever:
		return `AND l.at IS NULL `
	}
	return ""
}

// Ring is everyone whose last contact lies about as far back.
type Ring struct {
	Days      int       `json:"days" jsonschema:"the last contact is less than this many days ago; 0: longer"`
	N         int       `json:"n" jsonschema:"how many they are"`
	Companies []Company `json:"companies" jsonschema:"those that matter most of them"`
}

// Circle is how close all of them are.
type Circle struct {
	Total     int      `json:"total"`
	Customers int      `json:"customers"`
	Open      int      `json:"open" jsonschema:"with a deal under way"`
	Quiet     int      `json:"quiet" jsonschema:"no contact for more than a month"`
	Never     int      `json:"never" jsonschema:"nobody here knows of any contact, such as after a list came in"`
	Quietest  *Company `json:"quietest,omitempty" jsonschema:"when it is only one: who"`
	Rings     []Ring   `json:"rings"`
}

func (c *CRM) circles() {
	op.Enum(c.R, onlyCustomers, onlyOpen, onlyQuiet, onlyNever)
	op.Add(c.R, op.Op{Name: "getCircle", Kind: op.Read, Title: words.T{De: "Wie nah alle sind", En: "How close everyone is"},
		About: "How many companies there are, how many buy, how many have gone quiet, and who is close: the companies by how long ago the last contact was. For the names behind a number use findCompanies with only."},
		func(ctx context.Context, _ none) (Circle, error) {
			out := Circle{Rings: []Ring{{Days: 7}, {Days: 31}, {Days: 92}, {}}}
			xs, err := store.All[Company](ctx, c.DB, companyCols+`ORDER BY l.at DESC`)
			now := time.Now()
			for i := range out.Rings {
				out.Rings[i].Companies = []Company{}
			}
			for i := range xs {
				x := &xs[i]
				out.Total++
				out.Customers += b2i(x.Stage == Won)
				out.Open += b2i(x.Beside != "" || x.Stage != "" && x.Stage != Won && x.Stage != Lost)
				at := store.Parse(x.LastAt)
				if at.IsZero() {
					out.Never++
					continue
				}
				days := now.Sub(at).Hours() / 24
				if x.Stage != Lost && days > quietAfter {
					if out.Quiet++; out.Quietest == nil {
						out.Quietest = x
					}
				}
				for j := range out.Rings {
					if r := &out.Rings[j]; r.Days == 0 || days < float64(r.Days) {
						r.N++
						r.Companies = append(r.Companies, *x)
						break
					}
				}
			}
			for i := range out.Rings { // more than one can see at once: those that are worth most
				r := &out.Rings[i]
				if len(r.Companies) > 16 {
					slices.SortStableFunc(r.Companies, func(a, b Company) int {
						return cmp.Or(cmp.Compare(yearly(b.Amount, b.Per), yearly(a.Amount, a.Per)), b2i(b.Stage == Won)-b2i(a.Stage == Won))
					})
					r.Companies = r.Companies[:16]
				}
				for j := range r.Companies {
					x := &r.Companies[j]
					x.Warmth, x.Standing, x.About, x.MoodWhy = warmth(x.LastAt, x.Stage), "", "", ""
				}
			}
			if out.Quiet != 1 {
				out.Quietest = nil
			}
			return out, err
		})
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
