# Getting started with Chorely (for parents)

This guide walks you through setting up Chorely for your family, screen by screen. It assumes Chorely is already installed and running (see the [README](../README.md) for self-hosting). Total time: about ten minutes.

The flow is simple:

1. Open the parent area
2. Add your kids
3. Build your chore catalog
4. Plan the week
5. Set up rewards
6. Show your kids their page

---

## 1. Open the parent area

Go to **`/parent`** on your Chorely site (for example `http://localhost:8080/parent`). The first time, you'll be asked for the 4-digit **parent PIN** you set during install (`chorely setpin`).

The parent area has four tabs: **Weekly plan**, **Kids**, **Chore catalog**, and **Rewards store**. Everything kids see is controlled from here. Kids' pages are open (no PIN) — only this area is locked.

---

## 2. Add your kids

Open the **Kids** tab. A fresh install comes with two demo kids (Sam and Alex) so the app isn't empty — you can edit or remove them and add your own.

![The Kids tab](images/parent-kids.png)

- Click **➕ Add kid** to create a child. Give them a name, an initial for their avatar, an age, a color, and an optional starting points balance.
- Use the **✏️ pencil** on any card to edit a kid, or the **✕** to remove one. Removing a kid also clears their schedule and history.

Each child's color carries through everywhere — their avatar, their page, and their column in the weekly plan — so kids can spot "their" stuff at a glance.

---

## 3. Build your chore catalog

Open the **Chore catalog** tab. This is your reusable list of chores. You define a chore once here, then schedule it on whichever days you like (step 4). The same chore can be assigned to more than one child.

![Editing a chore inline](images/parent-catalog-edit.png)

- Click **➕ Add chore** and give it an emoji, a title, and a points value.
- Use the **−/+** buttons to nudge a chore's points quickly.
- Click the **✏️ pencil** to edit a chore inline — change the emoji, title, or points and hit **Save**.

Tip: points are your economy. Quick everyday chores might be 5 points; bigger or less-fun ones, 10–15. You can always tune them later — and against your rewards in step 5.

---

## 4. Plan the week

Open the **Weekly plan** tab. This is where you decide which chores each child does on each day. There are three views of the same plan — switch between them with the toggle in the top right; use whichever feels natural.

![The weekly plan grid](images/parent-plan.png)

- **Grid** — chores down the side, weekdays across the top. Each cell has a dot per child; tap a dot to assign that chore to that child on that day. Best for seeing the whole week at once.
- **Schedule** — pick one child, see a row per chore with a chip for each weekday. Best for setting up one kid at a time.
- **Board** — pick one child and drag chores onto day columns. Best on a computer.

However you set it up, you're editing one shared plan. Once a chore is on a day, Chorely automatically gives the child that chore every week on that day.

---

## 5. Set up rewards

Open the **Rewards store** tab. These are what kids spend their points on — you decide what's available and what it costs.

![The rewards store](images/parent-rewards.png)

- Click **➕ Add reward** with an emoji, a title, a points cost, and a category (screen, treat, social, time).
- Use **−/+** to adjust a cost, or the **✏️ pencil** to edit a reward inline.

Tip: balance costs against earnings. If a child can earn ~40 points a day, a 50-point reward is an everyday treat and a 200-point reward is a weekend goal.

---

## 6. Show your kids their page

Each child has their own page at **`/their-name`** (for example `/sam`). Send them there on their own device — no PIN needed.

| What your child sees today | Their rewards store |
|---|---|
| ![Child Today](images/child-today.png) | ![Child Rewards](images/child-rewards.png) |

On the **Today** screen they see the day's chores, a progress ring, and how many points they've earned. They tap a chore to check it off — points are credited instantly. The **Rewards** tab shows what they can afford (bright) and what they're still saving for (dimmed). The **Month** tab is a calendar of how each day went.

### Install it as an app

Chorely works great on a phone, and each child's page can be installed to the home screen as its own app — it opens full-screen and works offline.

![Chorely on a phone](images/mobile-child-today.png)

- **iPhone/iPad (Safari):** open the child's page → Share → **Add to Home Screen**.
- **Android (Chrome):** open the child's page → menu → **Install app** / **Add to Home screen**.

---

## The daily rhythm

Once it's set up, there's almost nothing to do:

- **Kids:** open their app, check off chores as they finish them, spend points when they've saved enough.
- **You:** glance at the **Weekly plan** if routines change, and tweak the **Rewards store** to keep it motivating. Chores roll over automatically every night — kids always open to a fresh list.

That's it. Set up the week once, and Chorely keeps the chore chart running for you.
