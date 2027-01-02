# Song Cloud

<p align="center">
  <img src=".github/assets/banner.webp" alt="Song Cloud: a panda with headphones lies on a cloud beside floating records" width="880">
</p>

<p align="center">
  <a href="https://github.com/1995parham-teaching/song_cloud/actions/workflows/test.yaml"><img src="https://img.shields.io/github/actions/workflow/status/1995parham-teaching/song_cloud/test.yaml?branch=main&style=flat-square&label=ci" alt="ci"></a>
  <a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/1995parham-teaching/song_cloud?style=flat-square&color=ec4899" alt="Go"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-GPL--3.0-f59e0b?style=flat-square" alt="license"></a>
  <a href="https://github.com/1995parham-teaching/song_cloud"><img src="https://img.shields.io/github/stars/1995parham-teaching/song_cloud?style=flat-square&color=a855f7" alt="stars"></a>
</p>

A small music service, written to have fun with SQL. Elahe Dastan wrote the first version. Users sign up, buy songs, like them and share playlists, and most of the rules live **in the database**: in procedures, triggers, checks and roles.

- 🎵 **Songs** are free or paid, and have categories.
- 💳 **A wallet** for each user, with transfers, and 50 credits for bringing a friend.
- ⭐ **Premium users** play everything until their time is over.
- 📜 **Playlists** that only the owner can change, and that friends can read.
- 🧠 **SQL to learn from**: PL/pgSQL procedures, triggers that write a log, check constraints, and a role for each team.

> [!WARNING]
> This is a demonstration. Passwords are stored as plain text and no request needs a login, so don't put it on the internet.

## 🚀 Quick start

You need Go, Docker and [just](https://github.com/casey/just).

1. Start PostgreSQL and create the tables:

   ```bash
   just migrate
   ```

2. Run the server on port 8080:

   ```bash
   go run main.go serve
   ```

3. In another terminal, make a user and a song, and buy it:

   ```bash
   api() { curl -sS -H 'Content-Type: application/json' "127.0.0.1:8080/api$1" -d "$2"; }

   api /signup '{"username": "elahe", "password": "123456abc", "first_name": "Elahe", "last_name": "Dastan", "email": "elahe@example.com"}'
   api /song '{"name": "blue", "file": "blue.mp3", "production_year": 2021, "price": 100}'
   api /wallet '{"username": "elahe", "credit": 100}'
   api /buy '{"username": "elahe", "song": 1}'
   api /play '{"username": "elahe", "id": 1}'
   ```

   No output means it worked. Try `/play` before `/buy`, and the database refuses: `user elahe cannot play 1`.

`just setup` starts everything and fills it with some data. [`api.http`](api.http) has the requests for an editor that can send them.

## 🔌 The API

Every path starts with `/api`, and every body is JSON.

| Request | Body | What it does |
| --- | --- | --- |
| `POST /signup` | `username`, `password`, `first_name`, `last_name`, `email`, `introducer` | make a user; the introducer is optional and gets 50 credits |
| `POST /login` | `username`, `password` | get the profile |
| `POST /edit` | `username` and the fields to change | change the profile |
| `POST /extend` | `username`, `duration` | premium for this many days |
| `POST /wallet` | `username`, `credit` | add credit |
| `POST /transfer` | `username`, `end_user`, `credit` | send credit to another user |
| `POST /song` | `name`, `file`, `production_year`, `explanation`, `price` | add a song; without a price it is free |
| `POST /play` | `username`, `id` | play a song |
| `POST /buy` | `username`, `song` | buy a song |
| `POST /like` | `username`, `id` | like a song |
| `GET /category/<name>` | | make a category |
| `POST /category` | `id`, `category` | put a song in a category |

<details>
<summary><b>Playlists</b></summary>

Only the owner can change or share a playlist. Users it is shared with can read it.

| Request | Body | What it does |
| --- | --- | --- |
| `POST /playlist` | `username`, `name` | make a playlist |
| `GET /playlist?username=<user>` | | list your playlists and those shared with you |
| `GET /playlist/<id>?username=<user>` | | get a playlist with its songs |
| `POST /playlist/<id>/song` | `username`, `song` | add a song |
| `DELETE /playlist/<id>/song/<song>?username=<user>` | | remove a song |
| `POST /playlist/<id>/share` | `username`, `with` | share it with another user |

</details>

## 🧠 What the database does

```mermaid
flowchart LR
    play([play a song]):::ask --> free{free?}:::rule
    free -- yes --> ok([count the view]):::good
    free -- no --> prem{premium<br>user?}:::rule
    prem -- yes --> ok
    prem -- no --> paid{bought<br>before?}:::rule
    paid -- yes --> ok
    paid -- no --> no([refuse]):::bad
    classDef ask fill:#7c3aed,stroke:#5b21b6,color:#fff
    classDef rule fill:#0ea5e9,stroke:#0369a1,color:#fff
    classDef good fill:#10b981,stroke:#047857,color:#fff
    classDef bad fill:#f43f5e,stroke:#be123c,color:#fff
```

All of this is one procedure, `play`, in [`migration/`](migration). `pay` takes the money and writes the purchase, and triggers write each purchase and each like to `log`.

## 📊 Questions to ask it

Open the database with `just database`, and try:

```sql
-- how much did each user spend?
select username, sum(purchased_price) from purchase group by username;

-- what was bought in the last 3 hours?
select * from log where log_message like '%purchased%' and time > now() - interval '3 hours';

-- who brought two friends or more?
select introducer from introduce group by introducer having count(*) >= 2;

-- how much did we sell in the last year?
select sum(purchased_price) from purchase where purchased_date > now() - interval '1 year';

-- which song sold best in the last year?
select song.name, count(*)
from purchase join song on song.id = purchase.song_id
where purchased_date > now() - interval '1 year'
group by song.id order by count(*) desc limit 1;
```

## 🛠️ Development

```bash
just migrate   # the database tests need it
just test
just lint
```

Without a database, the tests that need one are skipped; on CI they fail instead. `SONG_DB_HOST`, `SONG_DB_PORT`, `SONG_DB_USER`, `SONG_DB_PASSWORD` and `SONG_DB_DBNAME` point the program at another one.

## 📄 License

[GPL-3.0](LICENSE). The illustration in the banner was made with an image model.
