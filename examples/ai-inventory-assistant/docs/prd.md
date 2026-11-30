# PRD: AI Inventory Assistant

## 1. Overview
- Problem: The shop records goods received and goods sold in separate spreadsheets, so the owner notices empty shelves too late and sometimes orders more than is selling.
- Target user: Owner of a small grocery and household shop.
- Platform: web
- Pitch: See one prepared example shop's goods in and out, then ask what is running out and what to reorder.

## 2. Goals and non-goals
- Goals (max 3): Show one realistic example shop, including goods received and goods sold. Show stockouts, low stock, and what to reorder from that same shop. Let the owner ask in everyday language.
- Non-goals: Replacing the owner's spreadsheets in this delivery. Changing stock from the assistant. Treating a sell-through estimate as a promise.

## 3. Roles
- Shop owner: The person who looks at the example shop and asks questions about its stock.

## 4. Requirements
- R-01 See the example shop's goods in and out [MVP] [MUST] [APPROVED]
- R-02 Ask in everyday language [MVP] [MUST] [APPROVED]
- R-03 See out-of-stock products [MVP] [MUST] [APPROVED]
- R-04 See products running low [MVP] [MUST] [APPROVED]
- R-05 See products that may run out in three days [MVP] [MUST] [APPROVED]
- R-06 See top sellers from the last 7 days [MVP] [MUST] [APPROVED]
- R-07 See how much of a product is left [MVP] [MUST] [APPROVED]
- R-08 See what to reorder first [MVP] [MUST] [APPROVED]
- R-09 Ask a follow-up question [MVP] [MUST] [APPROVED]

## 5. Key journeys
- J-01 Check what needs attention: R-01 -> R-02 -> R-03 -> R-04 -> R-05
- J-02 Decide today's reorder: R-06 -> R-09 -> R-07 -> R-08

## 6. Out of scope
- Recording newly purchased stock.
- Recording sales.
- Changing products or their minimum levels.
- Loading the owner's existing spreadsheets.
- Answering from the owner's live shelves instead of the prepared example.
- Promising that an estimated run-out will happen.
- Answering a question that is not one of the common stock questions by inventing a new lookup. This demo only answers the common stock questions.

## 7. Open questions
- None
