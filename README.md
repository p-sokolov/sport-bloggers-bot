# Sport Bloggers Bot

Telegram bot for collecting registration applications from sports bloggers.

The bot guides users through a multi-step registration flow, validates input, stores user state during the conversation and collects application data for further processing.

## Features

- Multi-step registration workflow
- Finite State Machine (FSM) based conversation handling
- Inline keyboard interactions
- Contact sharing support
- User session management
- Dockerized deployment
- Environment-based configuration

## Registration Flow

```text
/start
   │
   ▼
Full Name
   │
   ▼
Phone Number
   │
   ▼
Email
   │
   ▼
Subscribers Count
   │
   ▼
Blog Topic
   │
   ▼
Confirmation
```

## Tech Stack

- Go
- Telegram Bot API
- Docker
- Environment Variables (.env)

## Project Structure

```text
cmd/bot
 └── application entrypoint

internal/bot
 ├── handlers
 ├── session management
 └── FSM states

internal/models
 └── application model
```

## Run

Create `.env` file:

```env
TOKEN=<telegram_bot_token>
```

Start the bot:

```bash
go run ./cmd/bot
```

or

```bash
docker build -t sport-bloggers-bot .
docker run --env-file .env sport-bloggers-bot
```

## Notes

The project demonstrates implementation of a Telegram bot with a state-driven user workflow and session management for collecting structured registration data.
