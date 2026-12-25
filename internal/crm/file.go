package crm

import (
	"context"

	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/files"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
)

// mayFile says who may open a file. What stands with a customer, on a card or among our papers is for
// everyone here, as all of that is. What somebody only brought along, into their own talk or a form they
// have not sent, is theirs until they put it somewhere.
func (c *CRM) mayFile(ctx context.Context, f files.File) error {
	p := who.From(ctx)
	if p.Sub == "" || f.By == "" || f.By == p.Sub {
		return nil
	}
	stands, err := store.One[bool](ctx, c.DB, `SELECT EXISTS (SELECT 1 FROM edition WHERE file_id=?1)
		OR EXISTS (SELECT 1 FROM moment m, json_each(m.files) j WHERE m.files<>'[]' AND json_extract(j.value,'$.id')=?1)
		OR EXISTS (SELECT 1 FROM many m, json_each(m.files) j WHERE m.files<>'[]' AND json_extract(j.value,'$.id')=?1)
		OR EXISTS (SELECT 1 FROM proposal p WHERE json_extract(p.input,'$.fileId')=?1 OR EXISTS (SELECT 1 FROM json_each(p.input,'$.fileIds') j WHERE j.value=?1))`, f.ID)
	if err != nil {
		return err
	}
	if !stands {
		return fault.Missing("Diese Datei", "This file")
	}
	return nil
}

// brought is a file by the number somebody gave, with what is in it.
func (c *CRM) brought(ctx context.Context, id int64) (files.File, []byte, error) {
	if _, err := c.File(ctx, id); err != nil {
		return files.File{}, nil, err
	}
	return c.Files.Read(ctx, id)
}
