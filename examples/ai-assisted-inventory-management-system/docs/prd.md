# PRD: Smart Shop Inventory

## 1. Overview
- Problem: The owner of a small grocery shop keeps stock in memory and a notebook, so they often find a product is gone only when a customer asks for it.
- Target user: The owner of a small grocery or general store.
- Platform: android, web
- Pitch: See real stock, spot what is running out, and ask what to buy in Bangla or English.

## 2. Goals and non-goals
- Goals (max 3): Know the real quantity on hand for every product; see what is finished and what is running low; learn what to purchase by asking in Bangla or English.
- Non-goals: Customers shopping through the system; staff other than the shop owner using the system; a separate sales record that changes stock by itself.

## 3. Roles
- Shop owner: the person who runs the shop and keeps its stock.

## 4. Requirements
- R-01 Add a product [MVP] [MUST] [APPROVED]
- R-02 Update product details [MVP] [MUST] [APPROVED]
- R-03 See quantities on hand [MVP] [MUST] [APPROVED]
- R-04 Receive stock [MVP] [MUST] [APPROVED]
- R-05 Record units sold [MVP] [MUST] [APPROVED]
- R-06 Set a minimum quantity [MVP] [MUST] [APPROVED]
- R-07 See out-of-stock products [MVP] [MUST] [APPROVED]
- R-08 See low-stock products [MVP] [MUST] [APPROVED]
- R-09 Ask about inventory [MVP] [MUST] [APPROVED]
- R-10 Get a purchase suggestion [MVP] [MUST] [APPROVED]

## 5. Key journeys
- J-01 Keep stock current: R-01 -> R-02 -> R-04 -> R-05 -> R-03
- J-02 Spot shortages: R-06 -> R-07 -> R-08
- J-03 Ask what to buy: R-09 -> R-10

## 6. Out of scope
- Customers using the system or shopping through it.
- Anyone other than the shop owner using the system.
- Recording a sale as its own step that changes stock by itself.

## 7. Open questions
- What should stay in the menu on the right of "Your Shop"? Until this is answered, that menu stays empty.
- How should the shop owner's products, prices, and stock counts stay available after they leave and come back later, so those records are not lost?
