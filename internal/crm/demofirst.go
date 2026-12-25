package crm

import (
	"context"
	"encoding/json"
	"regexp"
	"time"

	"github.com/eigen-hq/eigen-kit/ai"
	"github.com/eigen-hq/eigen-kit/store"
)

// demoStrangers are addresses in the example's mailbox that are no customers.
var demoStrangers = [][3]string{
	{"rohkaffee-kontor.example", "other", "Verkauft euch Rohkaffee"},
	{"elbe-papier.example", "other", "Liefert euch Tüten"},
	{"praxis-behn.example", "private", "Eine Arztpraxis"},
	{"steuerbuero-lund.example", "other", "Euer Steuerbüro"},
	{"sv-ottensen.example", "private", "Ein Sportverein"},
	{"messe-gastro.example", "other", "Will euch einen Stand verkaufen"},
	{"hafenstrom.example", "other", "Euer Stromanbieter"},
	{"lea.winter@post.example", "other", "Bewirbt sich in der Rösterei"},
}

// demoArrives is the first look through a mailbox in the example that starts empty: Ida's customers
// come in one after the other. What takes a real mailbox minutes is over in seconds.
func (c *CRM) demoArrives(ctx context.Context, box int64) error {
	tick := func() { time.Sleep(c.Pace / 2) }
	var all []demoCompany
	if n, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM company WHERE source='mail'`); err != nil {
		return err
	} else if n == 0 {
		for _, d := range demoCompanies() {
			if d.by == "" {
				all = append(all, d)
			}
		}
	}
	wait := func(key string) error {
		_, _, err := c.DB.Exec(ctx, `INSERT OR IGNORE INTO x_wait (key,mailbox_id,message_id,mail,dir,at) VALUES (?1,?2,?1,'{}','them',?3)`, key, box, store.Now())
		return err
	}
	for i := range all {
		all[i].company["at"] = store.Now()
		if err := wait(all[i].company["domain"].(string)); err != nil {
			return err
		}
	}
	for i := range demoStrangers {
		if len(all) > 0 {
			if err := wait(demoStrangers[i][0]); err != nil {
				return err
			}
		}
	}
	for range 4 {
		if err := c.count(ctx, box, 321); err != nil {
			return err
		}
		tick()
	}
	if _, _, err := c.DB.Exec(ctx, `UPDATE x_box SET state='on', fault='', looked_at=? WHERE mailbox_id=?`, store.Now(), box); err != nil {
		return err
	}
	judged := func(key string) error {
		_, _, err := c.DB.Exec(ctx, `DELETE FROM x_wait WHERE key=?`, key)
		c.DB.Tell("mailbox")
		return err
	}
	at := demoAt(time.Now().In(c.Config.Zone))
	for i, d := range all {
		if i < len(demoStrangers) {
			s := demoStrangers[i]
			if _, _, err := c.DB.Exec(ctx, `INSERT OR REPLACE INTO x_who (key,is_a,why,at) VALUES (?,?,?,?)`, s[0], s[1], s[2], store.Now()); err != nil {
				return err
			}
			if err := judged(s[0]); err != nil {
				return err
			}
		}
		if err := c.demoAdd(ctx, d, box, at, time.Now()); err != nil {
			return err
		}
		if err := judged(d.company["domain"].(string)); err != nil {
			return err
		}
		tick()
	}
	if _, _, err := c.DB.Exec(ctx, `DELETE FROM x_wait`); err != nil {
		return err
	}
	c.DB.Tell("mailbox")
	return c.lookedThrough(ctx, box)
}

var demoBuys = regexp.MustCompile(`(?i)^(.+?) in (\pL+) (?:kauft jetzt bei uns|now buys from us)`)

// demoWon adds a customer told in one sentence, the first thing one can try with nobody in here yet.
func demoWon(ask string, result func(string) (string, bool)) (ai.Msg, bool) {
	m := demoBuys.FindStringSubmatch(ask)
	if m == nil {
		return ai.Msg{}, false
	}
	r, ok := result("createCompany")
	if !ok {
		return call("createCompany", map[string]any{"name": m[1], "city": m[2]}), true
	}
	var x Company
	_ = json.Unmarshal([]byte(r), &x)
	if _, ok := result("createDeal"); !ok {
		return call("createDeal", map[string]any{"companyId": x.ID, "title": m[1], "stage": Won}), true
	}
	return say("[" + x.Name + "](#" + ref("company", x.ID) + ") steht jetzt als Kunde da. Wen kennst du dort, und was kaufen sie?"), true
}
