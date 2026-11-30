# PRD: AI Inventory Assistant

## 1. Overview
- Problem: The shop records goods received and goods sold in separate spreadsheets, so the owner notices empty shelves too late and sometimes orders more than is selling.
- Target user: Owner of a small grocery and household shop.
- Platform: web
- Pitch: Ask one prepared example shop what is running out and what to reorder, in plain language.

## 2. Goals and non-goals
- Goals (max 3): Show stockouts and low stock without searching spreadsheets. Show what to reorder from stock on hand and how fast products have sold. Let the owner ask in everyday language.
- Non-goals: Replacing the owner's spreadsheets in this delivery. Changing stock from the assistant. Treating a sell-through estimate as a promise.

## 3. Roles
- Shop owner: The person who asks questions about the shop's stock.

## 4. Requirements
- R-01 Ask in everyday language [MVP] [MUST] [DRAFT]
- R-02 See out-of-stock products [MVP] [MUST] [DRAFT]
- R-03 See products running low [MVP] [MUST] [DRAFT]
- R-04 See products that may run out in three days [MVP] [MUST] [DRAFT]
- R-05 See this week's top sellers [MVP] [MUST] [DRAFT]
- R-06 See how much of a product is left [MVP] [MUST] [DRAFT]
- R-07 See what to reorder first [MVP] [MUST] [DRAFT]
- R-08 Ask a follow-up question [MVP] [MUST] [DRAFT]

## 5. Key journeys
- J-01 Check what needs attention: R-01 -> R-02 -> R-03 -> R-04
- J-02 Decide today's reorder: R-05 -> R-08 -> R-06 -> R-07

## 6. Out of scope
- Recording newly purchased stock.
- Recording sales.
- Changing products or their minimum levels.
- Loading the owner's existing spreadsheets.
- Answering from the owner's live shelves instead of the prepared example.
- Promising that an estimated run-out will happen.

## 7. Open questions
- None
