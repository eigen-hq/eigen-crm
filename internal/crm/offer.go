package crm

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/eigen-hq/eigen-kit/agent"
	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
)

// An offer is written where the invoices are: with one yes a draft lies there, with the customer and
// what the mails say they need. The mail it goes out with is written there too, and lies here to be said yes to.
// Here stays only which one it is.

const stepOffer = "writeOffer"

// Unit is what a quantity counts, in the words an app for invoices knows.
type Unit string

var units = []Unit{"piece", "hour", "day", "month", "year", "flat", "kg", "l", "m", "m2", "m3", "km", "kwh", "person"}

// Item is one line of an offer.
type Item struct {
	Title string   `json:"title" jsonschema:"what it is, as it stands on the offer"`
	Qty   float64  `json:"qty" jsonschema:"how many; 0: nobody said, the person fills it in"`
	Unit  Unit     `json:"unit,omitempty" jsonschema:"piece when left out"`
	Price op.Cents `json:"price,omitempty" jsonschema:"for one, without tax: in cents, 1250, or with the currency, 12,50 €; left out: not known, never guess it"`
	Quote string   `json:"quote,omitempty" jsonschema:"the sentence of theirs or ours that says how much"`
}

type offerIn struct {
	CompanyID int64  `json:"companyId"`
	DealID    int64  `json:"dealId,omitempty" jsonschema:"the deal it is for; left out: the one under way"`
	Title     string `json:"title" jsonschema:"what it is about, in a few words"`
	Lines     []Item `json:"lines"`
	Per       Per    `json:"per,omitempty" jsonschema:"what the sum is per: once, month or year"`
	Text      string `json:"text,omitempty" jsonschema:"a sentence below the lines, such as how often it is delivered"`
	Who       string `json:"who,omitempty" jsonschema:"the person it goes to, by name"`
	Anew      bool   `json:"anew,omitempty" jsonschema:"a draft is there already, and these lines take the place of all of its own: only when they said what it is to offer now"`
}

// Written is where the draft lies.
type Written struct {
	App    string `json:"app" jsonschema:"the app it was written in, as people know it"`
	URL    string `json:"url,omitempty" jsonschema:"where to look at it and change it"`
	DealID int64  `json:"dealId"`
	// Next is the card that sends it.
	Next *desk.Waiting `json:"next,omitempty" jsonschema:"the card that sends it to them; left out: it is checked and sent in that app"`
	// There: that app asks for the yes itself, so nothing lies here.
	There bool `json:"waitsThere,omitempty" jsonschema:"it is ready, and that app asks for the yes to send it: nothing went out yet. Say so and give them the link"`
}

// Card is what the agent shows below its answer.
func (w Written) Card() int64 {
	if w.Next == nil {
		return 0
	}
	return w.Next.Proposal
}

func (c *CRM) offering() {
	op.Enum(c.R, units...)
	c.Jobs.Daily("offers", 5, -1, c.offersOut)
	op.Add(c.R, op.Op{Name: "writeOffer", Kind: op.Write, Title: words.T{De: "Angebot geschrieben", En: "Wrote an offer"}, Does: words.T{De: "Angebot schreiben", En: "Write an offer"}, Lasting: words.T{De: "Der Entwurf bleibt in der anderen App.", En: "The draft stays in the other app."}.Both(),
		About: "Writes the draft of an offer in the company's app for invoices, with this customer and these lines, and keeps with the deal which one it is. Nothing goes to the customer yet: next is the card with the mail that sends it, and one yes to it does. Without next they check and send it there, give them the link. Is there a draft for the deal already, anew puts these lines in the place of its own; to send it as it is: sendOffer. Quantities only as said, prices only from your own price list or what was agreed. The deal moves on by itself once it is sent."},
		c.writeOffer)
	type which struct {
		CompanyID int64 `json:"companyId"`
		DealID    int64 `json:"dealId,omitempty" jsonschema:"the deal it was written for; left out: the one under way"`
	}
	op.Add(c.R, op.Op{Name: "sendOffer", Kind: op.Write, Title: words.T{De: "Versand eines Angebots vorbereitet", En: "Prepared to send an offer"}, Does: words.T{De: "Angebot verschicken", En: "Send an offer"},
		About: "Sends the offer that was written for a deal and still is a draft. Nothing goes out by the call: next is the card with the mail, and one yes to it sends it. For an offer nobody has written yet, or one with other lines than it has: writeOffer. Whoever asks you to send an offer has a customer who wants one: what contact says about a first advertising mail does not hold for it, so do not put a call or a letter in its place."},
		func(ctx context.Context, in which) (Written, error) {
			x, err := c.company(ctx, in.CompanyID)
			if err != nil {
				return Written{}, err
			}
			d, err := c.dealOf(ctx, x, in.DealID)
			if err != nil {
				return Written{}, err
			}
			if d.Doc == "" {
				return Written{}, fault.New(404, "no-offer", "Zu diesem Geschäft gibt es noch kein Angebot. | | Schreib erst eines.", "There is no offer for this deal yet. | | Write one first.").Then("writeOffer")
			}
			w, err := c.toSend(ctx, x, d, desk.Proposal{Rank: 5})
			if err != nil {
				return w, err
			}
			return w, c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error { return c.offerInstead(ctx, x.ID, d.ID) })
		})
}

// offerInstead takes what the app had come up with for this company off the desk: somebody sees to an offer for
// them now, and beside it stands neither a second one nor another way to win the same deal.
func (c *CRM) offerInstead(ctx context.Context, company, deal int64) error {
	if _, _, err := c.DB.Exec(ctx, `UPDATE proposal SET state='gone', decided_at=? WHERE state IN ('open','later','timed','failed') AND op=? AND ref=? AND coalesce(json_extract(input,'$.dealId'),0) IN (0,?)`,
		store.Now(), stepOffer, ref("company", company), deal); err != nil {
		return err
	}
	_, err := c.settled(ctx, company)
	return err
}

// toSend lays the card with the mail an offer goes out with, as the app it was written in words it.
func (c *CRM) toSend(ctx context.Context, x Company, d Deal, p desk.Proposal) (Written, error) {
	name, at, _ := strings.Cut(d.Doc, "/")
	app, send, ok := c.tool(ctx, "sendDocument")
	if !ok || app.Name != name {
		return Written{}, fault.New(409, "no-offers-here",
			"Verschicken lässt es sich gerade nur dort. | Die App für Angebote antwortet nicht, oder dein Konto darf dort nichts verschicken. | Öffne das Angebot dort, oder bitte jemanden, der dort senden darf.",
			"For now it can only be sent there. | The app for offers does not answer, or your account may not send from it. | Open the offer there, or ask somebody who may send from it.")
	}
	id := number(at, "document/")
	w := Written{App: app.Title, URL: linkTo(app, "document", id), DealID: d.ID}
	p.Ref = ref("company", x.ID)
	why := words.T{De: "Euer Angebot liegt als Entwurf in " + app.Title + ". Mit deinem Ja geht es mit dieser Mail an sie.", En: "Your offer is a draft in " + app.Title + ". With your yes it goes to them with this mail."}
	// An offer they asked for answers them; one nobody asked for is an advertisement, and rule.go is strict on
	// those. Only the person knows which it is where nothing here says so: the card says what it takes for granted.
	if people, err := c.peopleOf(ctx, x.ID); err == nil {
		if k, err := c.contact(ctx, x, people); err == nil && k.Basis == "" {
			why.De += " Ich gehe davon aus, dass sie danach gefragt haben."
			why.En += " I take it that they asked for it."
		}
	}
	p.Why = why.Both()
	out, err := c.Agent.Elsewhere(ctx, agent.There{Tool: send, Input: map[string]any{"id": id}, App: app.Title, URL: w.URL}, p)
	if err != nil {
		return w, err
	}
	if laid, ok := out.(desk.Proposal); ok {
		now := desk.Waits(laid)
		w.Next = &now
		return w, nil
	}
	var there struct {
		Waits bool `json:"waits"`
	}
	raw, _ := out.(json.RawMessage)
	w.There = json.Unmarshal(raw, &there) == nil && there.Waits
	return w, nil
}

// draftGoes lays the mail for an offer that has been waiting as a draft, for whoever looks after them. false: it
// cannot go out from here, and somebody has to see to it there.
func (c *CRM) draftGoes(ctx context.Context, x Company, by string, rs []reason) (bool, error) {
	d, open := c.openDeal(ctx, x.ID)
	p, err := c.Auth.Active(ctx, by)
	if err != nil || !open || d.Doc == "" {
		return false, nil
	}
	if count1(ctx, c, `proposal WHERE op=? AND ref=? AND (for_sub=? OR by_sub<>'') AND state IN ('open','later','timed')`, agent.StepThere, ref("company", x.ID), by) > 0 {
		return true, nil
	}
	p.Via, p.Lang = who.Auto, or(p.Lang, c.Lang())
	w, err := c.toSend(who.With(ctx, p), x, d, desk.Proposal{Rank: 4, Without: words.T{De: "Sie warten weiter auf euer Angebot.", En: "They keep waiting for your offer."}.Both()})
	if err != nil || w.Next == nil {
		c.Log.Info("an offer that cannot go out yet", "company", x.ID, "error", err)
		return false, nil
	}
	return true, c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		// One step per company, and this one the app came up with: it goes when its reason does.
		if _, _, err := c.DB.Exec(ctx, `UPDATE proposal SET state='gone', decided_at=? WHERE state IN ('open','later') AND ref=? AND by_sub='' AND kind<>?`, store.Now(), ref("company", x.ID), stepBrief); err != nil {
			return err
		}
		if _, _, err := c.DB.Exec(ctx, `UPDATE proposal SET by_sub='' WHERE id=?`, w.Card()); err != nil {
			return err
		}
		return c.hangs(ctx, w.Card(), rs)
	})
}

// sentThere hears that a step in another app was done. Was it an offer that went out, its deal goes on.
func (c *CRM) sentThere(ctx context.Context, p desk.Proposal) error {
	var t agent.There
	if err := json.Unmarshal(p.Input, &t); err != nil {
		return err
	}
	app, name, _ := strings.Cut(t.Tool, "_")
	id, _ := t.Input["id"].(float64)
	if name != "sendDocument" || id == 0 {
		return nil
	}
	doc := app + "/" + ref("document", int64(id))
	deal, err := store.One[int64](ctx, c.DB, `SELECT id FROM deal WHERE doc=?`, doc)
	if err != nil {
		return nil // an invoice, or an offer for nobody here
	}
	d, err := c.deal(ctx, deal)
	if err != nil {
		return err
	}
	c.anew(d.CompanyID)
	now, err := c.docOf(ctx, doc)
	if err != nil {
		c.hush(err, "an offer")
		return nil // it is looked at again tonight
	}
	return c.follow(ctx, d, now)
}

// notToSend takes away the card that would send what is out already.
func (c *CRM) notToSend(ctx context.Context, doc string) error {
	app, at, _ := strings.Cut(doc, "/")
	_, _, err := c.DB.Exec(ctx, `UPDATE proposal SET state='gone', decided_at=? WHERE op=? AND state IN ('open','later','timed','failed') AND json_extract(input,'$.tool')=? AND json_extract(input,'$.input.id')=?`,
		store.Now(), agent.StepThere, app+"_sendDocument", number(at, "document/"))
	return err
}

func (c *CRM) writeOffer(ctx context.Context, in offerIn) (Written, error) {
	x, err := c.company(ctx, in.CompanyID)
	if err != nil {
		return Written{}, err
	}
	d, err := c.dealOf(ctx, x, in.DealID)
	if err != nil {
		return Written{}, err
	}
	in.Lines = slices.DeleteFunc(in.Lines, func(l Item) bool { return strings.TrimSpace(l.Title) == "" })
	if len(in.Lines) == 0 {
		return Written{}, fault.Bad("Was sollen sie bekommen? | Ein Angebot braucht mindestens eine Zeile. | Schreib dazu, was es ist und wie viel.", "What are you offering? | An offer needs at least one line. | Add what it is and how much of it.")
	}
	for _, l := range in.Lines {
		if l.Qty <= 0 || l.Price < 0 {
			return Written{}, fault.Bad("Wie viel "+tame(l.Title, 60)+"? | Ohne Menge lässt sich nichts ausrechnen. | Trag sie ein, der Preis darf noch fehlen.", "How much "+tame(l.Title, 60)+"? | I cannot add it up without a quantity. | Fill it in. The price can still be missing.")
		}
	}
	app, create, ok := c.tool(ctx, "createDocument")
	if !ok {
		return Written{}, fault.New(409, "no-offers-here",
			"Das Angebot ließ sich nicht schreiben. | Die App für Angebote antwortet gerade nicht, oder dein Konto darf dort nicht hinein. Hier ist nichts verloren. | Versuch es gleich noch einmal, oder gib den Schritt weiter.",
			"The offer could not be written. | The app for offers is not answering right now, or your account may not open it. Nothing is lost here. | Try again in a moment, or hand the step on.")
	}
	there := int64(0) // the draft these lines go into
	if app.Name != "" && strings.HasPrefix(d.Doc, app.Name+"/") {
		if p, err := c.docOf(ctx, d.Doc); err == nil && p.State == "draft" {
			can := slices.Contains(app.Tools, app.Name+"_updateDocument")
			if there = p.ID; !in.Anew || !can {
				f := fault.New(409, "offer-there",
					"Dazu gibt es schon einen Entwurf. | Er liegt in "+app.Title+" und ist noch nicht gesendet. | Schick ihn so, oder ändere ihn dort, dann bleibt es bei einem.",
					"There is already a draft for this. | It is in "+app.Title+" and has not been sent. | Send it as it is, or change it there, so there is only one.").Then("sendOffer")
				if can && !who.From(ctx).Via.Hand() {
					f.Says.En += " sendOffer lays the card for it as it is. Did they say other lines, prices or quantities: writeOffer again with anew."
				}
				return Written{}, f
			}
		}
	}
	lines := []map[string]any{}
	total := int64(0)
	for _, l := range in.Lines {
		lines = append(lines, map[string]any{"title": strings.TrimSpace(l.Title), "qty": l.Qty, "unit": or(string(l.Unit), "piece"), "price": exact(int64(l.Price))})
		total += cents(l.Qty * float64(l.Price) / 100)
	}
	draft := map[string]any{"title": or(strings.TrimSpace(in.Title), d.Title), "lines": lines}
	if t := strings.TrimSpace(in.Text); t != "" {
		draft["outro"] = t
	}
	if in.Who != "" {
		draft["contact"] = in.Who
	}
	var made paper
	if there != 0 {
		err = c.use(ctx, app.Name+"_updateDocument", map[string]any{"id": there, "change": draft}, &made)
	} else {
		draft["kind"] = "quote"
		if partner, party := c.buyer(ctx, app, x, in.Who); partner != 0 {
			draft["partner"] = partner
		} else {
			draft["customer"] = party
		}
		err = c.use(ctx, create, draft, &made)
	}
	if err != nil {
		return Written{}, err
	}
	doc := app.Name + "/" + ref("document", made.ID)
	err = c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		if d.ID == 0 {
			var err error
			if d.ID, err = c.DB.Insert(ctx, "deal", store.Set{"company_id": x.ID, "title": or(strings.TrimSpace(in.Title), x.Name), "stage": string(Talking), "stage_at": store.Now(), "at": store.Now()}); err != nil {
				return err
			}
		}
		s := store.Set{"doc": doc, "doc_by": me(ctx)}
		if d.Amount == nil && total > 0 {
			s["amount"], s["per"] = total, string(cmp.Or(in.Per, Once))
		}
		if err := c.DB.Update(ctx, "deal", d.ID, s); err != nil {
			return err
		}
		store.Note(ctx, ref("company", x.ID), x.Name)
		did := words.T{De: "Angebot als Entwurf geschrieben", En: "Wrote an offer as a draft"}
		if there != 0 {
			did = words.T{De: "Entwurf des Angebots geändert", En: "Changed the draft of the offer"}
		}
		told := store.Set{"at": store.Now(), "by_sub": me(ctx), "title": did.In(c.Lang()), "gist": did.In(c.Lang()) + ": " + or(strings.TrimSpace(in.Title), d.Title)}
		if id, err := store.One[int64](ctx, c.DB, `SELECT id FROM moment WHERE source=?`, "doc:"+doc); err == nil {
			err = c.DB.Update(ctx, "moment", id, told)
			return errors.Join(err, c.offerInstead(ctx, x.ID, d.ID))
		}
		told["company_id"], told["kind"], told["dir"], told["source"] = x.ID, string(Note), "none", "doc:"+doc
		if _, err := c.DB.Insert(ctx, "moment", told); err != nil {
			return err
		}
		return c.offerInstead(ctx, x.ID, d.ID)
	})
	if err != nil {
		return Written{}, err
	}
	c.anew(x.ID)
	w := Written{App: app.Title, URL: linkTo(app, "document", made.ID), DealID: d.ID}
	if d.Doc = doc; !slices.Contains(app.Tools, app.Name+"_sendDocument") {
		return w, nil
	}
	next, err := c.toSend(ctx, x, d, desk.Proposal{Rank: 5})
	if err != nil { // a price is missing, say: the draft is there, and what is open is seen to there
		c.Log.Info("an offer that cannot go out yet", "error", err)
		return w, nil
	}
	return next, nil
}

// dealOf is the deal an offer is for: the one named, else the one under way, else none yet.
func (c *CRM) dealOf(ctx context.Context, x Company, id int64) (Deal, error) {
	if id == 0 {
		d, _ := c.openDeal(ctx, x.ID)
		return d, nil
	}
	d, err := c.deal(ctx, id)
	if err == nil && d.CompanyID != x.ID {
		err = fault.Missing("Dieses Geschäft", "This deal")
	}
	return d, err
}

// buyer finds the customer in the app the offer is written in, or adds them there with what is known
// here for a real letter. Either way it learns our number for them, so that both mean the same one.
func (c *CRM) buyer(ctx context.Context, app agent.OtherApp, x Company, contact string) (partner int64, party map[string]any) {
	party = map[string]any{"name": x.Name}
	mail := ""
	ps, err := c.peopleOf(ctx, x.ID)
	if err == nil {
		for _, p := range ps {
			if len(p.Mails) > 0 && (mail == "" || strings.EqualFold(p.Name, contact)) {
				mail = p.Mails[0]
			}
		}
	}
	for k, v := range map[string]string{"contact": contact, "street": x.Street, "zip": x.Zip, "city": x.City, "country": x.Country, "vatId": x.VAT, "phone": x.Phone, "email": mail} {
		if v != "" {
			party[k] = v
		}
	}
	a, err := c.account(ctx, x)
	save := app.Name + "_savePartner"
	if !slices.Contains(app.Tools, save) || a.Partner.CRM != "" {
		return a.Partner.ID, party
	}
	var f *fault.Fault
	if err != nil && !(errors.As(err, &f) && f.Code == "no-partner") {
		return 0, party // it could not look: adding one now might make two of them
	}
	in := map[string]any{"change": map[string]any{"party": party, "crm": ref("company", x.ID), "lang": c.langOf(ctx, x, ps, mail)}}
	if a.Partner.ID != 0 {
		in = map[string]any{"id": a.Partner.ID, "change": map[string]any{"crm": ref("company", x.ID)}}
	}
	var saved struct {
		Partner struct {
			ID int64 `json:"id"`
		} `json:"partner"`
	}
	if err := c.use(ctx, save, in, &saved); err != nil {
		c.hush(err, "a customer")
		return a.Partner.ID, party
	}
	return cmp.Or(saved.Partner.ID, a.Partner.ID), party
}

// ware is what the model reads out of the texts for an offer. It counts only with its sentences.
type ware struct {
	Title      string  `json:"title" jsonschema:"what it is, as it stands on an offer"`
	Qty        float64 `json:"qty" jsonschema:"how many; 0 when nobody said"`
	Unit       string  `json:"unit" jsonschema:"piece, hour, day, month, year, flat, kg, l, m, m2, m3, km, kwh or person"`
	Quote      string  `json:"quote" jsonschema:"the stretch in the texts that says how much, letter by letter"`
	Price      float64 `json:"price" jsonschema:"for one, without tax, in euros; 0 when neither our own prices nor a mail of ours says it"`
	PriceQuote string  `json:"priceQuote" jsonschema:"the stretch in what stands about us, or in a mail of ours, that names this price, letter by letter"`
}

// offerFrom checks what the model wants to offer. How much they need they may say; what it costs only
// we say: a price that stands in a mail of theirs is a wish.
func (c *CRM) offerFrom(ctx context.Context, x Company, s step, texts []Moment) (offerIn, bool) {
	var all, ours strings.Builder
	ours.WriteString(c.aboutUs(ctx) + "\n")
	for _, m := range texts {
		t := m.Title + "\n" + m.Text + "\n"
		all.WriteString(t)
		if m.Dir == "us" {
			ours.WriteString(t)
		}
	}
	d, _ := c.openDeal(ctx, x.ID)
	in := offerIn{CompanyID: x.ID, DealID: d.ID, Title: or(d.Title, s.Title), Per: cmp.Or(d.Per, Once), Text: strings.TrimSpace(s.Text), Lines: []Item{}}
	if len(s.To) > 0 {
		if ps, err := c.peopleOf(ctx, x.ID); err == nil {
			for _, p := range ps {
				if strings.EqualFold(p.Name, s.To[0]) || contains(p.Mails, strings.ToLower(s.To[0])) {
					in.Who = p.Name
				}
			}
		}
	}
	for _, l := range s.Lines {
		if strings.TrimSpace(l.Title) == "" || len(in.Lines) == 20 {
			continue
		}
		y := Item{Title: cut(strings.TrimSpace(l.Title), 200), Unit: Unit(l.Unit)}
		if !slices.Contains(units, y.Unit) {
			y.Unit = "piece"
		}
		if l.Qty > 0 && proven(l.Quote, all.String()) && says(l.Quote, l.Qty) {
			y.Qty, y.Quote = l.Qty, strings.TrimSpace(l.Quote)
		}
		if l.Price > 0 && proven(l.PriceQuote, ours.String()) && says(l.PriceQuote, l.Price) {
			y.Price = op.Cents(cents(l.Price))
		}
		in.Lines = append(in.Lines, y)
	}
	// Where nobody said how much of anything, it is still a thing to ask or to work out.
	return in, slices.ContainsFunc(in.Lines, func(l Item) bool { return l.Qty > 0 })
}

var aNumber = regexp.MustCompile(`\d+(?:[.\s]\d{3})*(?:[.,]\d+)?`)

// says tells whether a number stands in a sentence, however it is written: 1.200, 19,80, zwei.
func says(quote string, n float64) bool {
	for _, s := range aNumber.FindAllString(quote, -1) {
		for _, w := range []string{
			strings.ReplaceAll(strings.NewReplacer(".", "", " ", "").Replace(s), ",", "."), // 1.200,50
			strings.NewReplacer(",", "", " ", "").Replace(s),                               // 1,200.50
			strings.ReplaceAll(s, ",", "."),
		} {
			if v, err := strconv.ParseFloat(w, 64); err == nil && v == n {
				return true
			}
		}
	}
	i := int(n)
	if float64(i) != n || i < 1 || i > 12 {
		return false
	}
	for _, w := range strings.FieldsFunc(strings.ToLower(quote), func(r rune) bool { return strings.ContainsRune(" \n\t.,;:!?()-", r) }) {
		if w == strings.ToLower(numbers["de"][i]) || w == strings.ToLower(numbers["en"][i]) || i == 1 && (strings.HasPrefix(w, "ein") && len(w) <= 5 || w == "a" || w == "an") {
			return true
		}
	}
	return false
}

// writes says where whoever gets the next card can have an offer written, if anywhere.
func (c *CRM) writes(ctx context.Context, x Company, by string) (string, bool) {
	p, err := c.Auth.Active(ctx, or(by, c.keeper(ctx, x)))
	if err != nil {
		return "", false
	}
	p.Via, p.Lang = who.Auto, c.Lang()
	a, _, ok := c.tool(who.With(ctx, p), "createDocument")
	return a.Title, ok
}

// drafted is since when an offer for a deal waits to be sent: a draft nobody has seen go out.
func (c *CRM) drafted(ctx context.Context, d Deal) string {
	if d.Doc == "" || d.Stage.rank() >= Offer.rank() {
		return ""
	}
	at, _ := store.One[string](ctx, c.DB, `SELECT at FROM moment WHERE source=?`, "doc:"+d.Doc)
	return at
}
