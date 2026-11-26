# Planning Poker Demo

One static page. No install and no server of its own. Tabs on this origin share one localStorage key, `votes`.

## Local
```
cd web
python3 -m http.server 8765
```
Open http://localhost:8765/ in three tabs. Each tab is one PC.

On a voter tab, pick Person 1, 2, or 3, pick 1, 2, or 3, and press Submit. On another tab, press Scrum master view. That view lists who picked what, and who has not submitted.

## Production
Put this folder on any static host and serve it with HTTPS. Tabs share votes only when they use the same origin.
