# Eigen CRM

A CRM that does the work. It reads the mail you write with customers, keeps companies, people, deals
and promises by itself, and lays the next step ready: the answer, the follow-up, the call with what
to say. You read, change a word and say yes.

![Today: the step that matters most is ready to go](docs/today.webp)

The name is a working title. In the code it is only `crm`.

## What it does

- **Reads along.** Mail, meeting invitations, notes, calls you tell it about. Newsletters, private
  mail and suppliers stay out. Every fact shows the sentence it comes from.
- **Takes what you have.** Your customer list as it is: Excel, CSV, a phone's contacts, an export of
  another CRM, the photo of a business card. It works out what each column holds, shows what will come of
  it and whom it knows already, and one undo takes all of it back. Out again as Excel or CSV.
- **Keeps it tidy.** One entry per customer: what is most likely the same it lays down as one card. Any
  way of writing a phone number finds who called.
- **Prepares.** One step per customer when there is a reason: they wrote, a promise is due, an offer
  went quiet, a meeting is tomorrow. Nothing leaves without a yes, and a yes can be taken back for ten
  seconds.
- **Remembers promises.** Ours and theirs, ticked off when it sees they are kept. Yours stand in your
  own calendar with your meetings, if you want.
- **Finds customers.** Say in your words who fits. It searches, reads their pages and shows why each
  one fits. It approaches them only in a way the law of their country allows: a call or a letter where
  a first mail needs consent (`internal/crm/rule.go`).
- **Comes along.** On the phone's home screen it also opens without a network. What you tell it there
  waits on the phone and reaches it later, with the time you said it.
- **Answers.** Ask anything in the line at the bottom, or one question to all customers at once.
- **Takes standing orders.** "Every Monday at 8, tell me who has gone quiet": say it once, and what it
  finds lies on Today.
- **Learns.** What you correct stays corrected. What you decline, it does not bring again.
- **Forgets.** One person or company, for good, from the history too.

What a person can do on a page, their own assistant can do over MCP, and an app over HTTP
(`POST /api/<operation>`, described at `/api/openapi.json`): there is one list of operations behind all three.

## Try it

```
docker run --rm -p 8080:8080 ghcr.io/eigen-hq/eigen-crm demo
```

Then open http://localhost:8080: a made-up coffee roastery with a week behind it. It answers by simple
rules and sends nothing. With a model of your own it really thinks:

```
docker run --rm -p 8080:8080 -e MODEL_URL=https://…/v1 -e MODEL_KEY=… -e MODEL_DEFAULT=… \
  ghcr.io/eigen-hq/eigen-crm demo
```

## Run it

It is made for a cell of [eigen-platform](https://github.com/eigen-hq/eigen-platform), which brings
sign-in, people, the model, mailboxes, web search, backups and updates; [`cell.yaml`](cell.yaml) says
how. Nothing of that is built in here a second time. Anywhere else it needs an OpenID Connect provider
and a model with an OpenAI-compatible address; the variables are the ones in `cell.yaml`.

One program with the page inside, about 20 MB of memory at rest, one SQLite file in `/data`.

## Work on it

```
make setup     # once
make demo      # http://localhost:8080, the made-up roastery
make dev       # the same, the page rebuilt as you type: http://localhost:5230
make check     # everything but the browser, a few seconds
make e2e       # the ways people take, in a browser
```

| Folder | What is in it |
|---|---|
| `internal/crm` | What makes it a CRM: operations, reading, the next step, the law, the example |
| `web` | Its pages, in Svelte 5 with the building blocks of [eigen-ui](https://github.com/eigen-hq/eigen-ui) |
| `kit` | What every app of this kind needs: sign-in, operations, history with undo, jobs, mail, the model, the frame of the page. Other apps carry a copy (`make kit TO=…`); it changes only here |

To release, raise `version` in `package.json` and `cell.yaml` and merge to `main`: the workflow puts
out the image for amd64 and arm64.

## License

[AGPL-3.0](LICENSE). The licenses of everything inside the image are in its `/notices`.
