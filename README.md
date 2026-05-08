# 🧠 FeedMind

> **Stop doomscrolling. Start knowing.**
> FeedMind is a self-hosted, open-source AI-powered RSS briefing tool that reads all your feeds and delivers a clean, personalized 5-minute daily digest to your Telegram or email — every morning, zero noise.

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat-square&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green?style=flat-square)](LICENSE)
[![Docker](https://img.shields.io/badge/Docker-ready-2496ED?style=flat-square&logo=docker)](docker-compose.yml)
[![Self-Hosted](https://img.shields.io/badge/Self--Hosted-✓-blueviolet?style=flat-square)](#quick-start)
[![Privacy First](https://img.shields.io/badge/Privacy-First-critical?style=flat-square)](#privacy)

---

## 🎯 What is FeedMind?

You follow 50+ sources — security blogs, CVE feeds, GitHub releases, newsletters, tech news.
You can't read them all. You shouldn't have to.

**FeedMind reads everything for you. You get the summary.**

Every morning at 7:00 AM:
```
🛡️ FeedMind Daily Briefing — May 9, 2026

🔴 CVE-2026-12345 (CVSS 9.8): RCE in Apache Log4j2 — Patch NOW
🟡 Cisco ASA Advisory: Privilege escalation — patch available
📌 Krebs on Security: New EDR evasion technique in the wild
🐙 Trivy v0.45.0 released — improved SBOM support for containers
🐙 Vault v1.16.1 — patches CVE-2026-XXXX in token renewal

→ 5 sources · 4 min read
```

No apps to open. No tabs to check. Just what matters, in your Telegram.

---

## ✨ Features

- 📡 **Reads any RSS/Atom feed** — blogs, CVE databases, GitHub releases, newsletters
- 🧠 **AI-powered summarization** — uses a local LLM (Ollama) or cheap API (GPT-4o mini)
- 📱 **Telegram delivery** — briefing arrives in your chat every morning
- 🔒 **Privacy-first** — everything runs on your server; your feeds never leave your machine
- 🐳 **Docker-ready** — up and running in under 60 seconds
- 🛡️ **Security mode built-in** — pre-configured feeds for CVEs, CISA advisories & threat intel
- 💸 **Near-zero cost** — RSS is plain text; local LLMs cost fractions of a cent per summary
- 🔓 **Open-source** — MIT license, no vendor lock-in, yours forever

---

## ⚡ Quick Start

### Prerequisites
- Docker & Docker Compose
- A Telegram bot token ([get one from @BotFather](https://t.me/BotFather))
- Your Telegram chat ID ([get it from @userinfobot](https://t.me/userinfobot))
- Ollama running locally ([install Ollama](https://ollama.ai)) **or** an OpenAI API key

### 1. Clone the repo
```bash
git clone https://github.com/black-hak/feedmind.git
cd feedmind
```

### 2. Configure
```bash
cp .env.example .env
cp feeds.txt.example feeds.txt
```

Edit `.env` with your Telegram token, chat ID, and LLM settings.
Edit `feeds.txt` to add your RSS sources (one URL per line).

### 3. Launch
```bash
docker-compose up -d
```

That's it. **FeedMind will deliver your first briefing at the time you configured.**

---

## 🛡️ Security Mode

FeedMind ships with a **pre-configured security bundle** — perfect for security professionals, SOC teams, and developers who need to stay on top of threats without drowning in noise.

Just use `feeds.txt.example` as-is and you'll get daily briefings covering:

| Source | What you get |
|--------|-------------|
| [NVD](https://nvd.nist.gov/) | All new CVEs, filtered by CVSS score |
| [CISA Advisories](https://www.cisa.gov/cybersecurity-advisories) | Actionable alerts from US Cyber Defense |
| [Krebs on Security](https://krebsonsecurity.com/) | Trusted threat intel & deep analysis |
| [Bleeping Computer](https://www.bleepingcomputer.com/) | Breaking security news |
| [Exploit-DB](https://www.exploit-db.com/) | Active exploits published today |
| [Packet Storm](https://packetstormsecurity.com/) | Vulnerability disclosures & PoCs |
| GitHub Releases | Updates for tools you depend on (Trivy, Vault, etc.) |

The default LLM prompt is tuned to highlight **only what requires action**: critical CVEs (CVSS ≥ 9.0), active exploits, and advisories with patches available.

---

## ⚙️ Configuration

### `.env` reference

```env
# ─── Telegram ──────────────────────────────────────────
TELEGRAM_BOT_TOKEN=your_bot_token_here
TELEGRAM_CHAT_ID=your_chat_id_here

# ─── LLM Provider ──────────────────────────────────────
# Options: ollama (local, free) | openai (cloud, cheap)
LLM_PROVIDER=ollama
LLM_BASE_URL=http://localhost:11434
LLM_MODEL=llama3:8b

# ─── AI Prompt ─────────────────────────────────────────
# Customize what the LLM focuses on.
# Default is tuned for security teams.
LLM_PROMPT="You are a senior security analyst. From the following feed items, extract ONLY: 1) Critical vulnerabilities (CVSS ≥ 9.0) published in the last 24h, 2) Advisories requiring immediate action (patch available), 3) Active exploits published today, 4) Notable tool releases from trusted sources. Use 🔴 for critical, 🟡 for medium, 🐙 for releases. Be concise. Max 600 characters. Ignore marketing, events, and non-actionable content."

# ─── Scheduling ────────────────────────────────────────
FEEDS_FILE=./feeds.txt
DAEMON_HOUR=7        # Delivery hour (0–23, local time)
FETCH_INTERVAL=1h    # How often to poll feeds in background
SQLITE_DB=./data/feedmind.db
```

### `feeds.txt` format

One URL per line. Lines starting with `#` are comments.

```text
# Security feeds
https://nvd.nist.gov/vuln/data-feeds/JSON_FEED
https://www.cisa.gov/cybersecurity-advisories/feed
https://krebsonsecurity.com/feed/

# GitHub releases (any repo you care about)
https://github.com/aquasecurity/trivy/releases.atom
https://github.com/hashicorp/vault/releases.atom

# Tech blogs
https://news.ycombinator.com/rss
```

---

## 🏗️ Architecture

```
feedmind/
├── cmd/                    # CLI entrypoint
│   └── main.go
├── internal/
│   ├── feeds/              # RSS/Atom parser & storage
│   │   └── parser.go
│   ├── llm/                # LLM integration (Ollama / OpenAI)
│   │   └── summarizer.go
│   ├── notify/             # Delivery channels (Telegram, email)
│   │   └── telegram.go
│   └── scheduler/          # Cron-based daemon
│       └── daemon.go
├── data/                   # SQLite DB (auto-created, gitignored)
├── feeds.txt.example       # Pre-configured security feeds
├── .env.example            # Configuration template
├── Dockerfile
├── docker-compose.yml
go.mod
go.sum
```

---

## 🔒 Privacy

FeedMind is designed so **your data never has to leave your machine**:

- All feed data is stored in a local **SQLite database** (or your own Postgres instance)
- When using **Ollama**, LLM inference runs 100% locally — no data sent to any API
- Even when using OpenAI/Anthropic, only the feed *summaries* (not raw content) are sent
- No telemetry, no analytics, no accounts required for self-hosted mode

---

## 🗺️ Roadmap

- [x] Core RSS/Atom parser
- [x] LLM summarization (Ollama + OpenAI)
- [x] Telegram delivery
- [x] Docker + self-hosted support
- [ ] Email delivery (SMTP)
- [ ] Interactive Telegram bot (`/addfeed`, `/setprompt`, `/brief`)
- [ ] Web UI for feed management
- [ ] Cloud-hosted version — [feedmind.app](https://feedmind.app) ($8/month, no server needed)
- [ ] B2B security teams plan ($49/month, shared briefings + Slack integration)
- [ ] Voice briefing via TTS (listen while you make coffee)

---

## 🤝 Contributing

Pull requests are welcome. For major changes, please open an issue first.

1. Fork the repo
2. Create your branch: `git checkout -b feat/your-feature`
3. Commit your changes: `git commit -m 'feat: add your feature'`
4. Push to the branch: `git push origin feat/your-feature`
5. Open a Pull Request

---

## 📄 License

[MIT](LICENSE) — free to use, modify, and distribute.

---

<p align="center">
  Built with ☕ and 🧠 for the people who need to know everything but have time for nothing.
</p>
