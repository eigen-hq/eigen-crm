# Rules for coding agents

`AGENTS.md` is the same file. The README says what this is and how to run it; `make help` lists what
there is to run.

## What it is for

People who sell and have no time for a CRM. The AI does the work and recommends like a doctor; people
review and steer. Before a feature, ask: can it do this by itself? Then it does and says so. What is
left to a person comes as one ready step with its reason, a yes that carries it out, and what happens
without it. Never a form to keep up, never a menu of choices without a recommendation.

- **A fact needs its sentence.** What the model reads out of a mail counts only with a quote that is
  really in it (`read.go`). Numbers are counted by the program, never by the model.
- **A person's correction wins** over anything read later (`fixed`).
- **Nothing goes out without a yes.** Operations of kind `op.Reach` and `op.Final` become a card when
  an agent calls them. A page's click is the yes.
- **Everything can be taken back.** Changes run inside `store.Begin`/`op`, which logs them and undoes
  them. What cannot be undone says so (`Lasting`).
- **The law comes first** (`rule.go`): no first mail where consent is needed. A change there needs its
  source in the comment.
- **Pictures before lists**, one thing at a time, both tones, a phone at 390 px, keyboard, English and
  German (`t("…", "…")`). A message says what happened, why, and what now (`fault.New`).
- **What the platform has is not built again:** sign-in, people, models, search, mailboxes, knowledge,
  backups. What another app knows comes from its tools (`k.Cell.Use`).

## How it is built

- A new capability is one `op.Add` in `internal/crm`. The page, the assistant's tool, the own agent's
  tool and the OpenAPI document come from it. After a change: `make gen`.
- `kit/` knows nothing of customers. A change there reaches the other apps, so it has to make sense for
  a bookkeeping app too. They copy it with `make kit`; it is never changed in a copy.
- Money is whole cents, times are UTC, days are `2006-01-02`.
- What the model must decide goes through `ai.Ask` with a struct; what a rule can decide does not.
- `internal/crm/demomodel.go` answers in the example and in the tests, by rules. A new prompt needs an
  answer there.
- Database changes are a new file in `internal/crm/migrations`; one that is out is never edited.

## Before you hand over

`make check`, and `make e2e` when a page changed. After a change to a prompt, `make evals` with a real
model, if there is a key and someone agreed to what it costs. Then walk it in `make demo` as the person would.
Commits: Conventional Commits, small. Code, docs and commits are in English.
