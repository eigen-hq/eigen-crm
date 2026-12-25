package crm

import (
	"context"
	"strings"

	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/table"
	"github.com/eigen-hq/eigen-kit/who"
)

// Everyone here sees everything and may change it, because a change can be taken back. Two things
// are for whoever looks after a customer and for admins: deleting for good, and taking a customer from
// a colleague. What nobody looks after is everyone's. Taking a table of them along is open to everyone who
// sees them, and stands in the log.

// theirs says whether the person in ctx may do that to a customer of owner; de and en are what they wanted.
func (c *CRM) theirs(ctx context.Context, owner, name, de, en string) *fault.Fault {
	p := who.From(ctx)
	if owner == "" || p.Admin || p.Sub == owner {
		return nil
	}
	var ask []string
	keeper := c.somebody(ctx, owner)
	if x, err := c.Auth.Active(ctx, owner); err == nil {
		ask = append(ask, x.Name)
	}
	if ps, err := c.Auth.People(ctx); err == nil {
		for _, a := range ps {
			if a.Admin && a.Sub != owner && len(ask) < 3 {
				ask = append(ask, a.Name)
			}
		}
	}
	return fault.New(403, "not-yours",
		or(keeper, "Jemand anderes")+" kümmert sich um "+name+". | "+de+" kann nur, wer sich kümmert, oder jemand aus der Verwaltung. | Bitte "+or(strings.Join(ask, " oder "), "jemanden aus der Verwaltung")+" darum.",
		or(keeper, "Someone else")+" looks after "+name+". | Only they or an admin can "+en+". | Ask "+or(strings.Join(ask, " or "), "an admin")+" to do it.")
}

func (c *CRM) mayForgetCompany(ctx context.Context, in one) error {
	x, err := c.company(ctx, in.ID)
	if err != nil {
		return err
	}
	if f := c.theirs(ctx, x.Owner, x.Name, "Für immer löschen", "delete for good"); f != nil {
		return f.Then("leaveOut")
	}
	return nil
}

func (c *CRM) mayForgetPerson(ctx context.Context, in one) error {
	p, err := c.person(ctx, in.ID)
	if err != nil {
		return err
	}
	return c.mayForgetCompany(ctx, one{p.CompanyID})
}

// mayGive is asked before customers go from one colleague to another.
func (c *CRM) mayGive(ctx context.Context, owner, name string) error {
	if f := c.theirs(ctx, owner, name, "Weitergeben", "hand them over"); f != nil {
		return f
	}
	return nil
}

func (c *CRM) mayHandOver(ctx context.Context, in handIn) error {
	if in.CompanyID != 0 {
		x, err := c.company(ctx, in.CompanyID)
		if err != nil {
			return err
		}
		return c.mayGive(ctx, x.Owner, x.Name)
	}
	if string(in.From) == "me" {
		return nil
	}
	return c.mayGive(ctx, string(in.From), said(ctx, "diese Kunden", "these customers"))
}

// mayEndHandover: whoever gave them away takes them back, whoever has them gives them back.
func (c *CRM) mayEndHandover(ctx context.Context, in one) error {
	h, err := store.One[Handover](ctx, c.DB, handoverCols+`WHERE h.id=?`, in.ID)
	if err != nil || h.To == me(ctx) {
		return nil //nolint:nilerr // the operation says what is not there
	}
	return c.mayGive(ctx, h.From, or(h.Company, said(ctx, "diese Kunden", "these customers")))
}

// mayUpdateCompany: naming someone else as the one who looks after them is giving them away.
func (c *CRM) mayUpdateCompany(ctx context.Context, in companyUpdate) error {
	if in.Owner == nil {
		return nil
	}
	x, err := c.company(ctx, in.ID)
	if err != nil || string(*in.Owner) == x.Owner {
		return err
	}
	return c.mayGive(ctx, x.Owner, x.Name)
}

// noted notes in the log when an assistant takes a whole table with it. On the page only the file counts,
// not a look at it, and the kit notes that.
func noted[I any](c *CRM, name string, f func(context.Context, I) (table.Sheet, error)) func(context.Context, I) (table.Sheet, error) {
	return func(ctx context.Context, in I) (table.Sheet, error) {
		s, err := f(ctx, in)
		if err == nil && who.From(ctx).Via == who.Assistant {
			err = c.TookAlong(ctx, name, s)
		}
		return s, err
	}
}
