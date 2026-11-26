# Decisions

product-owner | notes | chose a three-person, three-choice summary demo over the full planning-poker notes | 95% | the user limited this run to a client demo: three people each give one of three choices, and the scrum master views the summary
product-owner | notes | chose fixed seats (Person 1, Person 2, Person 3) and choices 1, 2, 3 over named rooms, Fibonacci, and hidden reveal | 90% | that is the smallest behavior that still shows the demo; rooms, accounts, tasks, averages, persistence, and reveal stay out of scope
product-owner | notes | chose an always-available summary for the scrum master over a reveal step | 85% | the user asked only that the scrum master can view the summary
product-owner | approve R-01, R-02 | approved both demo requirements | 95% | the user asked to build the three-choice summary demo and to run the team without stopping for permission
ui-ux-designer | design | chose separate Vote and Summary screens over one page | 90% | J-01 is submit then view, and each requirement stays on one screen
architect | design | chose plain HTML and no backend over an in-memory Go server | 95% | no requirement needs an API, so the architecture spec skips the backend and the contract
architect | design | chose summary query params over sessionStorage | 90% | file URLs do not share storage between pages, and the demo has no database
architect | design | chose one frontend task for both screens | 90% | there is no API task to split from the UI
product-owner | notes | chose one choice per tab over a combined three-person summary | 95% | the user said each tab is one PC and the MVP must not accumulate votes
ui-ux-designer | design | chose one page over a separate summary screen | 95% | the summary is whatever this tab submitted, so a second screen would imply shared data
architect | design | chose in-page memory over query params | 95% | a query string was handing every choice to one summary, which the user ruled out
architect | notes | chose one localStorage key over a server | 95% | the user said the scrum master must see every tab, and localStorage is the only shared store
