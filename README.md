# Eigen CRM

A CRM that does the work. It reads the mail you write with customers, keeps companies, people, deals
and promises by itself, and lays the next step ready: the answer, the follow-up, the call with what
to say. You read, change a word and say yes.

![Today: the step that matters most is ready to go](docs/today.webp)

The name is a working title. In the code it is only `crm`.

## What it does

- **Reads along.** Mail, meeting invitations, notes, calls you tell it about. Newsletters, private
  mail and suppliers stay out; whom it left out and why you can look up, and take in after all. Every
  fact shows the sentence it comes from.
- **Reads what they send.** The PDF, Word, Excel or photo that comes with a mail is read with it: a
  requirement, an order, a signed offer. What stands in it is found like what stands in a mail.
- **Has your papers at hand.** The price list, the certificate, the terms: what goes to customers again
  and again it keeps by itself. When somebody asks for one, the answer has it attached. Give it a new
  version, and it knows who still has the old one.
- **Takes what you have.** Your customer list as it is: Excel, CSV, a phone's contacts, the photo of a
  business card, or all files of your old CRM at once, with its deals and what was said. It works out what
  each file and column holds and shows what will come of it. Then it gives you the sums to compare and
  names whom somebody should call. One undo takes all of it back. Out again as Excel or
  CSV, with your own details, and every note if you want.
- **Fills itself.** A name or a web address is enough, or a first mail: it reads the company's own website
  once, the way a guest would, and adds what stands there, each with the page it is from.
- **Finds them the way you say it.** "Frau Sommer from the hotel", half a name, a street, a word
  somebody wrote. Or a sentence: "customers in Hamburg above €1,000 a month nobody spoke
  to since October" becomes a list, one message to all of them, or a spreadsheet, always of the same ones.
- **Keeps it tidy.** One entry per customer: what is most likely the same it lays down as one card. Any
  way of writing a phone number finds who called, and a phone system that opens `/companies?phone=<number>`
  shows the customer before you pick up.
- **Prepares.** One step per customer when there is a reason: they wrote, a promise is due, an offer
  went quiet, a meeting is tomorrow. Nothing leaves without a yes, and a yes can be taken back for ten
  seconds. Ill, or too much for one day? All of it moves in one go, and comes back in one go.
- **Knows what the other apps know.** An overdue invoice or an open complaint stands beside the call and
  the mail, for whoever may see it, and is stored nowhere here. When they ask for an offer, one yes writes
  the draft in Eigen ERP, and the deal moves along with it. So it does when somebody wrote the offer there.
- **Tells everyone.** "Tell all customers that we are closed from 24 December": one card with the text,
  who gets it and who does not and why. Each gets a mail of their own, greeted as you always greet them,
  from your own mailbox, one after another. The law decides whom news and whom advertising may reach
  (`internal/crm/manylaw.go`), and nobody is watched opening it.
- **Remembers promises.** Ours and theirs, ticked off when it sees they are kept. Yours stand in your
  own calendar with your meetings, if you want.
- **Answers info@ together.** A mailbox like info@ or sales@ belongs to everybody: whoever writes to a
  customer from there writes from the company, and nothing gets lost when somebody is away or has left.
- **Reads your calendar along.** Dates at Google, Outlook or Apple? Paste its secret address once. Nobody
  books a time that is taken, and a meeting there with a customer is prepared like one from here. Of
  everything else it keeps only when you have no time.
- **Stands beside you in the field.** Before a meeting: who comes, what was said, what is owed, what to
  reach. After it, one field to say how it went. Tap a number to call; when nobody picks up, the call
  comes back by itself at another time of day.
- **Keeps the team together.** Every customer has somebody responsible. Going on leave? "Anna is away
  from Monday, Ben takes over": her customers and what is open go to him, and come back by themselves,
  or when she says she is back. When somebody leaves for good, it says who knows whom and who has
  room, and one yes shares them out.
- **Says how business stands.** What is likely to come in, as an honest range, what is stuck, and why
  deals were lost. The program counts, not the model.
- **Finds customers.** Say in your words who fits. It searches, reads their pages and shows why each
  one fits. It approaches them only in a way the law of their country allows: a call or a letter where
  a first mail needs consent (`internal/crm/rule.go`).
- **Has a door for people from outside.** A page for enquiries to link, print as a code or put into your
  website, and a link for each person where a customer picks a free time. Seconds later it lies on
  Today, with who that is and an answer ready to send. Advertising stays out, without a puzzle to solve.
  Your website has a form of its own, and it sends mails? They count as enquiries too.
- **Comes along.** On the phone's home screen it also opens without a network, with your day, your
  meetings of today and tomorrow and everything about whom you meet. Speak for up to an hour, or give
  it the recording your phone made. What you tell it there, how a
  meeting went included, waits on the phone and reaches it later, with the time you said it. What you
  began to type is still there when you come back.
- **Answers.** Ask anything in the line at the bottom, or one question to all customers at once.
- **Takes standing orders.** "Every Monday at 8, tell me who has gone quiet": say it once, and what it
  finds lies on Today.
- **Learns.** What you correct stays corrected. What you decline, it does not bring again.
- **Forgets.** One person or company, for good, from the history too. Once a year it lays down whom
  nobody has heard of for so long that the law wants them gone, and one yes deletes them.
- **Is for everyone.** By keyboard alone, by ear, with letters twice as large, on a phone (WCAG 2.2 AA,
  tested on every page), in German and English.

What a person can do on a page, their own assistant can do over MCP, files included, and an app over HTTP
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
