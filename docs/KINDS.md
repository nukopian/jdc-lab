# What each kind of line is

The kinds a line of a job ad can be, as the sieve places it: one
definition, for every way the lab labels lines, by its rules, by a
classifier ([roadmap 2026-0040](changes/2026-0040-sections-the-rules-cant-place-classified.md)),
by a language model asked to label, and by a person judging. A label
that follows a slightly different convention does more harm than a
missing one, so where a line is hard to place, this says how.

A **line** is a paragraph, a sentence of a wall, or a list item, as the
sieve reads it, with the heading of the section it's in. Its **kind**
says where it goes: into one of six chunks that make the job
description and are embedded, into the details, which are metadata, or
into the boilerplate, which is neither. The examples are made up.

## The kinds

| Kind | Ask of the line | Goes |
|---|---|---|
| `summary` | Does it say what the job is, or where, for whom, at a glance? | embedded, first |
| `role` | Does it describe the job itself, in prose? | embedded |
| `responsibilities` | Is it something the person will do? | embedded |
| `requirements` | Is it something the person must have or be? | embedded |
| `desirable` | Is it something that would help, but isn't needed? | embedded, with the requirements |
| `benefits` | Is it something the job offers the person? | embedded, last |
| `details` | Is it a term of the job, a value to filter on? | metadata |
| `boilerplate` | Would it read the same in an ad for another job? | neither |

### summary

The ad's opening: what the job is, where, and for what kind of
employer, said briefly. "We're looking for a Care Coordinator to join
our team in Hastings." "An exciting opportunity for an experienced
electrician in a busy manufacturing plant."

Also the employer's **setting**, what it is and whom it serves, as it
says what the job is in: "A primary school for pupils aged 3 to 11."
And the employer's account of **what it does**, which tells the reader
the work: "We provide care to people in their own homes."

Not the employer's pitch about itself (boilerplate), nor a term of the
job written as a sentence (details, if it's only that).

### role

What the job is, described in prose: its purpose, its place in the
team, what a day is like. "You'll lead a team of four engineers
maintaining the site's packaging lines." Often under "The role" or
"Job description".

Not a single task (responsibilities), nor what the person needs
(requirements). A paragraph that does all three is the role.

### responsibilities

A task or duty, usually a list item, usually opening with a verb:
"Carry out planned maintenance", "Manage the rota", "Liaise with
families". Things the person will do.

### requirements

What the person must have or be: experience, skills, qualifications,
licences, checks, qualities. "Full UK driving licence", "Experience of
MIG welding", "A team player". Things the person brings.

A line marked as needed ("essential", "must have", "required") is a
requirement, wherever it is.

### desirable

What would help, but isn't needed: "Forklift licence desirable",
"Ideally, experience in schools", "Nice to have: Python". Said as
optional, by its words or its heading.

### benefits

What the job offers the person: pay said as a perk, holiday, pension,
training, progression, the team, flexibility, the chance to do some
work. "25 days' holiday plus bank holidays", "Ongoing training and
development", "The opportunity to work on landmark projects". A perk is
a benefit however often its employer repeats it in its ads.

Not a bare term of the job ("£14.00 per hour", details), nor a reward
for referring someone (boilerplate).

### details

A term of the job, as a value to filter on rather than text to embed:
pay, hours, schedule, contract, work pattern, place, start date,
reference. "£32,000 - £36,000 per annum", "Monday to Friday, 8am to
5pm", "Permanent, full time", "Warrington", "Immediate start",
"Ref: 54374". A line that is only such terms, or a field ("Hours:
37.5 per week").

A sentence that states a term among other things ("You'll work days,
supporting a friendly team") is its other kind; the term is read from it
as a fact all the same.

### boilerplate

What isn't about this job: text that would read the same in an ad for
another job, or that only the advertiser needs.

- **Applying:** "Click apply now", "Send your CV to …", "If you're
  interested, get in touch".
- **Notices:** equal opportunities, data and privacy, safeguarding
  statements, the employer's own inclusion statement in prose ("We
  celebrate diversity and want everyone to feel welcome"), an agency's notice of what it is ("… acts as an
  employment business"), and its range of work ("temporary, contract
  and permanent roles", "daily supply, long-term and permanent
  opportunities").
- **The employer's pitch about itself:** "We're committed to
  excellence and our people are at the heart of everything we do."
  (What it does, or its setting, is the summary: see above.)
- **Referral schemes:** "£100 Refer a Friend Scheme", the reward no pay.
- **Labels and repeats:** the title written again, the advertiser's
  name alone on a line, a heading that only names its section
  ("Requirements"), a line the ad says twice.

## Hard cases

Each of these was found in roadmap 2026-0071's first round, and is
placed so by the rules where they can.

| The line | Its kind | Why |
|---|---|---|
| The title again, alone ("Welder" under "Welder") | boilerplate | the title is embedded once, on its own |
| A place alone atop the ad ("Warrington") | details | the job's location |
| A list of short terms atop the ad ("Immediate start", "Central London", "Part time, 3 days a week") | details, each | its terms; a perk or requirement among them is its own kind |
| A sentence saying who's sought ("… are recruiting for a Teaching Assistant to support pupils in Boston") | summary | it says what the job is, though an agency repeats it |
| The employer saying what it does ("We provide care to people in their own homes") | summary | it tells the reader the work |
| The employer's pitch ("We pride ourselves on our values") | boilerplate | it reads the same in any of its ads |
| Prose under "Why join us?" speaking as the employer | boilerplate, if a pitch; benefits, if it offers something | the heading doesn't decide it |
| "Essential" or "Desirable" over a list | requirements or desirable | it marks a sub-list |
| A line about applying among the benefits | boilerplate | applying, wherever it is |
| A duty among the benefits, or a requirement in the summary | responsibilities, requirements | a line's kind is its own, not its section's |
| A task listed under a role heading ("The Role:", then "Carry out routine servicing") | responsibilities | a task is a task, whatever its heading; a reader may file it under the role, so a test scores either as ambiguous, not wrong |
| Who'd suit, then a call to apply ("If you're an experienced SEN Teaching Assistant looking for a permanent role in Croydon, we'd love to hear from you") | desirable | it says who'd suit the job; the call to act doesn't make it applying. A line that says nothing of who'd suit ("If you're interested, apply today") is applying, boilerplate |
| A welcome naming people ("We welcome applications from candidates with experience in reception or administration", "We particularly welcome applications from Black, Asian and Minority Ethnic candidates") | desirable, if it names experience; boilerplate, if it names groups | experience says who'd suit the job; groups are the employer's policy. A welcome ending in a colon stays with the list it introduces (roadmap 2026-0085) |
| A heading naming only the advertiser ("About [Agency]", "Who are [Agency]?", "Why [Agency]?", "Safeguarding Statement") | left out | it says nothing of the job; the lines under it keep their own kinds. "Why This Role?" and "About you" name the job, and stay (roadmap 2026-0103) |
| The employer's vision, mission or values, its motto, its awards and rankings ("ranked 11th in the top 20 Best… Companies") | boilerplate | the employer's pitch; a school's Ofsted rating is the setting's, and stays |
| An employer's closing invitation that opens as who'd suit ("If you are looking to work with an organisation that…, [Employer] is a rewarding and empowering place to be") | boilerplate | it's the pitch, not who'd suit the job |
| Training or qualifications the employer offers, in the role ("Our Learning and Development team offer… apprenticeships") | benefits | a perk, at the end of the benefits (roadmap 2026-0104) |
| What's required, or a benefits list, under the role's heading or in the summary ("We require a highly organised individual…", "In return…, you'll get:") | requirements; benefits | a line's kind is its own; a line introducing a list moves with it |
| A sentence the ad has already said | boilerplate, the second time | embedded once; a list item among list items is kept over a lone line it repeats (roadmap 2026-0096) |
| A line introducing a list, in the summary ("Key responsibilities…:", "To be considered…, you will have:") | the chunk it names, with its list | one that names none stays with its list (roadmap 2026-0099) |
| A short line of pay under another heading ("Basic Salary = £48000 + Overtime = £50000 plus.") | benefits | pay, whatever its heading; a sentence naming pay among other things is the classifier's |
| A line only naming the role ("The HGV Technician Role", "About this Role") | left out | the chunk says it; a line ending in a colon, or a sentence about the role, stays |
| "What you'll need to succeed:" opening the requirements; a bare label over more of them ("Personal Attributes") | "Essential"; left out | they only name the requirements |
| A list item ending in a colon over a lettered list ("a) Achieves business results…") | prose, then a list | layout: the lettered lines become their own list, and one blank line sets two lists apart |
| An employer's closing invitation naming only generic skills ("If you'd like to use your people skills in an organisation that provides the quality care you'd expect for your loved ones, this is a rewarding place to be") | boilerplate | it reads the same in every one of the employer's ads but for the skill it names, so it says nothing of who'd suit this job; the maintainer, reading the 2026-12-01 sample's run, 2026-12-10 |
| A statement of safeguarding ("The school is committed to safeguarding and promoting the welfare of children and young people… All appointments are subject to an enhanced DBS check") | requirements | it brings checks the person must pass, whatever the heading over it ("The school offers:"); equal opportunities and diversity statements stay boilerplate (roadmap 2026-0079, D15) |
| A check the candidate must pass ("All successful applicants must pass a drug and alcohol test", "you do not hold a criminal record", "exempt from the Rehabilitation of Offenders Act") | requirements | like safeguarding, a need the candidate must meet; a duty doing checks ("Carry out background checks") is the role's, and a policy welcoming applicants with convictions boilerplate (roadmap 2026-0107) |
| Pay above the job's rate ("Premium overtime rates at an additional £1 per hour", "Enhanced evening and weekend pay") | benefits | a perk of pay, wherever it is; the job's own rate is the details (roadmap 2026-0079, D16) |
| The right to work, or sponsorship not offered ("Only candidates with permanent, unrestricted UK working rights will be considered, as visa sponsorship is not offered", "Right to work in the UK") | requirements | a need of the candidate's, whatever the heading over it, and its "permanent" or "full" the right's, not the job's work pattern; visa sponsorship offered is benefits (roadmap 2026-0079, D17) |
| Pay ("Salary £50K", "£13.45 per hour", "£45,000 + Car Allowance + Fuel Card") | benefits | what the job offers, embedded, a bare figure too, and a field of pay ("Salary: £28,000"); its figures are facts in the details as well, to filter on (roadmap 2026-0087, 2026-0088). A line of terms naming the job's reference is the recruiter's |

## When a line is two kinds

A line is the kind of its **main** point, what a reader would file it
under. When that's a tie, the first of these that fits:

1. **requirements** or **desirable**, if it says what the person needs;
2. **responsibilities**, if it's a task;
3. **benefits**, if it's an offer;
4. **details**, if it's only terms;
5. **role**, if it describes the job;
6. **summary**, if it says what the job is at a glance;
7. **boilerplate**, only if nothing in it is about this job.

A line is never split: a paragraph that's half pitch, half role is the
role, as it says something of the job, and an employer's account of
the role isn't boilerplate however often it's repeated
([roadmap 2026-0050](changes/2026-0050-an-employers-own-account-of-the-role.md)).

## Six kinds, for the sieve

[Roadmap 2026-0079](changes/2026-0079-a-sieve-beside-the-chunker.md)'s
sieve places lines in six kinds, not eight: the **role** takes in the
responsibilities, and the **requirements** the desirable, each filled
out with every line of its pair in the order they come. Telling those
pairs apart line by line was the hardest call in judging, for people
and models alike, so [roadmap 2026-0080](changes/2026-0080-role-and-requirements-subheaded.md)
tells them apart by the shape of the chunk instead: where the role's
prose gives way to its responsibilities, headed or listed, they go
under the subheading "Responsibilities", and the desirable at the end
of the requirements, headed or worded so, under "Desirable" (and a
role that is only a list under "Responsibilities" too), the
essential under "Essential" where the requirements open with prose and
the ad heads them so, and where they're a list alone, up to any
"Desirable". The right to work and safeguarding close the
requirements as a paragraph of prose. Where the role is a list alone,
the summary's last paragraphs about the task are the role's, at its
head (roadmap 2026-0098); where an ad has no summary, the role's
opening lines that frame the job, at most two, are its summary
(roadmap 2026-0100); a summary line labelled "Benefits:" is the
benefits; and a role line ending with a colon heads its list in place
of "Responsibilities". A heading that only names its
chunk's kind, however it's worded ("Duties will include:", "Skills &
Experience"), is left out, as the normalised view heads each part with
its kind; one that names the work ("Your Day-to-Day") is
"Responsibilities" over what it heads. The subheadings stand apart, a
blank line before and after, and the normalised view shows them under
their kind's heading (roadmap 2026-0091). The chunker, the sieve's
forerunner, kept the eight, and the classifier was first trained in
them.

| Eight kinds | Six kinds |
|---|---|
| `role`, `responsibilities` | `role` |
| `requirements`, `desirable` | `requirements` |
| the rest | the same |

Labels and judgements given in eight kinds are scored in six by
mapping them so, not by judging again, as `cmd/testscore -kinds 6` did
until it was retired with the chunker (roadmap 2026-0111).
