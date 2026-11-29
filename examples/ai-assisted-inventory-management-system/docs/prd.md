# PRD: Smart Shop Inventory

## 1. Overview
- Problem: The owner of a small grocery shop keeps stock in memory and a notebook, so they often find a product is gone only when a customer asks for it.
- Target user: The owner of a small grocery or general store, who uses the installed website on the phone.
- Platform: web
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
- R-11 Sign out [MVP] [MUST] [APPROVED]
- R-12 Keep stock with the account [MVP] [MUST] [APPROVED]
- R-13 Create an account [MVP] [MUST] [APPROVED]
- R-14 Sign in [MVP] [MUST] [APPROVED]
- R-15 Set a new password [MVP] [MUST] [APPROVED]
- R-16 Keep the account in this shop [MVP] [MUST] [APPROVED]
- R-17 Use the installed website on the phone [MVP] [MUST] [APPROVED]

## 5. Key journeys
- J-01 Keep stock current: R-01 -> R-02 -> R-04 -> R-05 -> R-03
- J-02 Spot shortages: R-06 -> R-07 -> R-08
- J-03 Ask what to buy: R-09 -> R-10
- J-04 Leave the account: R-11
- J-05 Come back to the same stock: R-12
- J-06 Create the account and sign in: R-13 -> R-16 -> R-14
- J-07 Set a new password: R-15 -> R-14
- J-08 Use the shop on the phone: R-17

## 6. Out of scope
- Customers using the system or shopping through it.
- Anyone other than the shop owner using the system.
- Recording a sale as its own step that changes stock by itself.
- An Android app.

## 7. Open questions
- None
