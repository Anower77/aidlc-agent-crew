# **Client Discovery Meeting**

Discovery / Inception

2 participants

**Project:** Collaborative Agile Estimation Platform

**Participants:**

- **Client:** Alex Morgan — Engineering Manager at a software company.
- **Product Owner:** Sarah — AI Product Owner Agent.

**Meeting objective:** Understand what the client wants to build without prematurely jumping into implementation.

## **00:00–01:00 — Introduction and initial idea**

**PO (Sarah):** Hi Alex! Thanks for joining. Before we get started, could you tell me a little about what you're looking to build?

**Client (Alex):** Hey Sarah! Sure. We are a software development team, and we're looking for something like Planning Poker. You know, the tool agile teams use to estimate user stories.

**PO:** Yes, I'm familiar with Planning Poker. Are you looking to build your own platform, or are you trying to solve a particular problem with the existing tools?

**Client:** Actually, we currently use a few online tools, but none of them really fit our workflow. Some are too complicated, and others lack features we need.

**PO:** Interesting. What are the biggest frustrations your team experiences with those tools?

**Client:** Mainly, we want something simple. Our developers should be able to join a room, see a task, select an estimation card, and reveal everyone's votes. That's pretty much it.

## **01:00–02:30 — Understanding users and workflow**

**PO:** Got it. Who will primarily use this application? Just developers, or will Scrum Masters and Product Owners use it too?

**Client:** All of them. Usually, our Scrum Master hosts the session. Developers estimate the tasks, and the Product Owner explains the requirements.

**PO:** How many people typically participate in one estimation session?

**Client:** Usually 5–8 people. Sometimes we have 12 or 15.

**PO:** Do you want participants to create accounts before joining, or should they be able to join quickly?

**Client:** I'd prefer no mandatory registration. The Scrum Master should create a room and share a link or room code. Participants enter their names and join.

**PO:** That makes sense. Should participants be able to join from different devices, including mobile phones?

**Client:** Absolutely. Some of our developers prefer using their phones during meetings.

## **02:30–04:00 — Discovering the core features**

**PO:** Let's talk about the estimation process. How do you currently estimate tasks?

**Client:** We use Fibonacci numbers: 1, 2, 3, 5, 8, 13 and sometimes 21.

**PO:** Should every participant see the selected votes immediately, or should votes remain hidden until everyone has submitted?

**Client:** Hidden until the Scrum Master reveals them. Otherwise, people influence each other's decisions.

**PO:** Excellent point. Who should have permission to reveal the votes?

**Client:** Only the room creator or Scrum Master.

**PO:** After revealing the votes, should the application calculate an average estimation automatically?

**Client:** Yes, but I also want everyone to see the individual votes. Sometimes we need to discuss why someone selected 13 while everyone else selected 3.

**PO:** Understood. What happens after discussing the results?

**Client:** We should be able to start another round for the same task or move to the next task.

## **04:00–05:30 — Managing user stories**

**PO:** How do you want to provide the tasks that need estimation?

**Client:** Ideally, the Scrum Master can add tasks before the meeting. Each task should have a title and description.

**PO:** Should we support importing tasks from Jira or other project management tools?

**Client:** Eventually, yes. But that's not something we need immediately. Let's start with manually adding tasks.

**PO:** Good. Would you like participants to see the list of upcoming tasks and the current task being estimated?

**Client:** Yes. It would be useful to show the task queue and highlight the current one.

**PO:** Should the Scrum Master be able to skip a task or return to a previously estimated task?

**Client:** Yes, that would be helpful.

## **05:30–07:00 — Edge cases and business rules**

**PO:** Let's consider a few situations. What if someone joins after voting has already started?

**Client:** They should be allowed to join, but they shouldn't affect votes already submitted.

**PO:** What if someone changes their mind before the votes are revealed?

**Client:** They should be able to change their vote until the Scrum Master reveals the results.

**PO:** And what if someone doesn't vote at all?

**Client:** The Scrum Master should still be able to reveal the votes. We shouldn't force everyone to vote.

**PO:** Should we support spectators who can watch the session but cannot vote?

**Client:** That's a nice feature, but not essential for the first version.

## **07:00–08:30 — Reporting and expectations**

**PO:** Do you need to save the estimation results after the meeting?

**Client:** Definitely. We don't want to lose our estimates when the room closes.

**PO:** Should the application maintain a history of estimated tasks and their final estimates?

**Client:** Yes. At least the room creator should be able to access the session summary.

**PO:** Would exporting the results as CSV be useful?

**Client:** Yes, but again, that can come later. A simple summary page is enough initially.

**PO:** Do you have any expectations around the visual design?

**Client:** Something modern, clean and professional. I don't want a dashboard overloaded with information. The voting cards should be prominent, and the interface should be easy to understand without instructions.

## **08:30–10:00 — Scope confirmation and closing**

**PO:** Let me summarize what I've understood.

We're building a lightweight, collaborative Planning Poker platform for agile development teams.

A Scrum Master creates a room and shares an invitation link or code. Participants join using their names without mandatory registration. The Scrum Master adds user stories, selects the current task, and participants independently submit Fibonacci estimates.

Votes remain hidden until the Scrum Master reveals them. After revealing, everyone can see individual votes and the calculated average. The team can discuss the results, repeat estimation or move to the next story.

We also need to save session results so they can be reviewed later.

For the first release, we'll exclude Jira integration, CSV export and spectator mode.

Does that accurately capture what you have in mind?

**Client:** Yes! That's exactly what we're looking for.

**PO:** Great. One last question: Do you have a preferred timeline for the first usable version?

**Client:** We'd like to see a working MVP within two weeks. We don't need everything perfect, but the core estimation workflow must work reliably.

**PO:** Perfect. I'll translate today's discussion into product requirements, user stories and acceptance criteria. I'll also identify any remaining assumptions so we can validate them before moving into design.

**Client:** Sounds good. Looking forward to seeing what your team comes up with!

**PO:** Thank you, Alex. Have a great day!
