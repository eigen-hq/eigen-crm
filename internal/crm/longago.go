package crm

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/words"
)

// What about people nobody needs any more may not lie around for good (GDPR, article 5 (1) (e)). The law names
// no number for prospects; the authorities point to when claims lapse (Hamburg's, 19 March 2025): after three
// years, counted from the end of the year (sections 195 and 199 of the German civil code). Who ever bought
// here stays ten years: letters about a deal have to be kept for six in Germany (section 257 of the commercial
// code), seven in Austria (section 212 of the business code), ten in Switzerland (article 958f of the code of
// obligations), each from the end of the year.
const (
	forgetAsked  = 3
	forgetBought = 10
	forgetMost   = 200 // in one card
)

// LongAgo is a customer nobody was in touch with for years.
type LongAgo struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Web    string `json:"web,omitempty"`
	Owner  string `json:"owner,omitempty"`
	LastAt string `json:"lastAt,omitempty" db:"last_at" jsonschema:"when somebody was last in touch; empty: never"`
	People int    `json:"people" jsonschema:"how many people we know there"`
	Bought bool   `json:"bought,omitempty" jsonschema:"they bought from us once"`
}

type manyIDs struct {
	IDs []int64 `json:"ids" jsonschema:"the companies"`
}

func (c *CRM) forgettingLongAgo() {
	op.Add(c.R, op.Op{Name: "listLongAgo", Kind: op.Read, Rare: true, Title: words.T{De: "Alte Kontakte angesehen", En: "Looked at old contacts"},
		About: "Customers nobody has been in touch with for so long that what we know about their people should go (GDPR): three full years for those who never bought, ten for those who did. For \"what do we have to delete\", \"clean up old contacts\". forgetCompanies deletes those who are not needed."},
		func(ctx context.Context, _ none) (struct {
			Companies []LongAgo `json:"companies"`
		}, error) {
			l, err := c.longAgo(ctx)
			return struct {
				Companies []LongAgo `json:"companies"`
			}{l}, err
		})
	op.Add(c.R, op.Op{Name: "forgetCompanies", Kind: op.Final, Rare: true, Lasting: store.WhyGone, Title: words.T{De: "Alte Kontakte endgültig gelöscht", En: "Deleted old contacts for good"}, Does: words.T{De: "Alte Kontakte endgültig löschen", En: "Delete old contacts for good"},
		About: "Deletes several companies for good, each with its people and everything that was said, also from the log, such as those listLongAgo names. Nothing brings them back. Who said they want no advertising is still not written to."},
		func(ctx context.Context, in manyIDs) (Done, error) {
			xs, err := c.these(ctx, in.IDs)
			if err != nil {
				return Done{}, err
			}
			store.Note(ctx, "", said(ctx, manyOf(len(xs), "Firma", "Firmen"), manyOf(len(xs), "company", "companies")))
			return done, c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
				for _, x := range xs {
					if err := c.forgetAll(ctx, x); err != nil {
						return err
					}
				}
				return nil
			})
		}, op.Card(func(ctx context.Context, in manyIDs) (string, string) {
			return said(ctx, manyOf(len(in.IDs), "Firma", "Firmen")+" endgültig löschen", "Delete "+manyOf(len(in.IDs), "company", "companies")+" for good"), "longago/" + me(ctx)
		}), op.May(func(ctx context.Context, in manyIDs) error {
			xs, err := c.these(ctx, in.IDs)
			if err != nil {
				return err
			}
			for _, x := range xs {
				if f := c.theirs(ctx, x.Owner, x.Name, "Für immer löschen", "delete for good"); f != nil {
					return f
				}
			}
			return nil
		}))
}

// manyOf is a number with its word.
func manyOf(n int, one, more string) string {
	if n == 1 {
		return "1 " + one
	}
	return itoa(n) + " " + more
}

// these are the companies with these numbers. One that is gone already is no reason to stop.
func (c *CRM) these(ctx context.Context, ids []int64) ([]Company, error) {
	if len(ids) == 0 {
		return nil, fault.Bad("Welche Firmen sollen gehen? | Es ist keine ausgewählt. | Wähl mindestens eine aus.", "Which companies shall go? | None is chosen. | Choose at least one.")
	}
	return store.All[Company](ctx, c.DB, companyCols+`WHERE c.id IN (SELECT value FROM json_each(?)) ORDER BY c.id`, js(ids))
}

// longAgo finds them, those longest ago first. Whoever still buys, or has something open, is none of them, and
// nobody who came in only now with a list.
func (c *CRM) longAgo(ctx context.Context) ([]LongAgo, error) {
	from := func(years int) string {
		return store.Time(time.Date(time.Now().In(c.Config.Zone).Year()-years, 1, 1, 0, 0, 0, 0, c.Config.Zone))
	}
	return store.All[LongAgo](ctx, c.DB, `SELECT id, name, web, owner, last_at, people, bought FROM (SELECT c.id, c.name, coalesce(nullif(c.domain,''),c.website) AS web, c.owner,
			coalesce((SELECT max(at) FROM moment WHERE company_id=c.id),'') AS last_at, (SELECT count(*) FROM person WHERE company_id=c.id) AS people,
			EXISTS (SELECT 1 FROM deal WHERE company_id=c.id AND stage='won') AS bought, c.at AS came
			FROM company c WHERE c.at<? AND NOT EXISTS (SELECT 1 FROM deal WHERE company_id=c.id AND stage NOT IN ('won','lost')) AND NOT EXISTS (SELECT 1 FROM running WHERE company_id=c.id AND per<>'once'))
		WHERE coalesce(nullif(last_at,''),came) < CASE WHEN bought THEN ? ELSE ? END ORDER BY coalesce(nullif(last_at,''),came), id LIMIT 1000`, ago(90), from(forgetBought), from(forgetAsked))
}

// lookAtLongAgo lays them out once a year, for each who looks after some of them.
func (c *CRM) lookAtLongAgo(ctx context.Context) error {
	year := itoa(time.Now().In(c.Config.Zone).Year())
	if c.setting(ctx, "longago.year") == year {
		return nil
	}
	all, err := c.longAgo(ctx)
	if err != nil || len(all) == 0 {
		return err
	}
	of := map[string][]int64{}
	for _, x := range all {
		if sub := c.keeper(ctx, Company{Owner: x.Owner}); sub == x.Owner && len(of[sub]) < forgetMost { // of somebody who is gone: first someone takes them over
			of[sub] = append(of[sub], x.ID)
		}
	}
	for sub, ids := range of {
		slices.Sort(ids)
		in, _ := json.Marshal(manyIDs{ids})
		if _, err := c.Desk.Propose(act(ctx, "prepare", "Alte Kontakte gesammelt", "Collected old contacts"), desk.Proposal{Op: "forgetCompanies", Kind: "forgetCompanies", Input: in, Ref: "longago/" + sub, For: sub, Rank: 1,
			Title: words.T{De: manyOf(len(ids), "alten Kontakt", "alte Kontakte") + " löschen", En: "Delete " + manyOf(len(ids), "old contact", "old contacts")}.Both(),
			Why: words.T{De: "Mit ihnen hatte seit mindestens drei Jahren niemand mehr zu tun. Was ihr über Menschen nicht mehr braucht, dürft ihr nicht einfach behalten, so will es der Datenschutz. Wer je bei euch gekauft hat, bleibt zehn Jahre und steht erst danach hier.",
				En: "Nobody has been in touch with them for at least three years. Data protection law does not let you simply keep what you no longer need about people. Whoever bought from you stays for ten years and is listed here only after that."}.Both(),
			Without: words.T{De: "Sie bleiben, und in einem Jahr frage ich wieder.", En: "They stay, and I ask again in a year."}.Both()}); err != nil {
			return err
		}
	}
	if len(of) == 0 {
		return nil
	}
	return c.DB.SetSetting(ctx, "longago.year", year)
}
