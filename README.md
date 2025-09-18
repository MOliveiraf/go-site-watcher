# go-site-watcher

A lightweight and generic website monitoring tool built with **Go**, capable of checking website availability and sending **WhatsApp notifications** via Twilio when specific conditions are met (e.g., registrations opening).

## ✨ Features
- Monitor any website by providing its URL.
- Flexible configuration through `.env` file.
- Sends real-time WhatsApp alerts when conditions are met.
- Customizable check interval.
- Lightweight and fast (powered by Go).

---

## 📦 Installation

Clone the repository:

```bash
git clone https://github.com/<seu-usuario>/go-site-watcher.git
cd go-site-watcher
```

## Install dependencies (Go modules):

```bash
go mod tidy

```
## ⚙️ Configuration:
Create a .env file in the root directory with the following variables:

```env
# Twilio Credentials (from https://console.twilio.com/)
TWILIO_ACCOUNT_SID=ACxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
TWILIO_AUTH_TOKEN=your_auth_token_here

# WhatsApp Numbers (E.164 format)
TWILIO_FROM=whatsapp:+14155238886   # Twilio sandbox number
TWILIO_TO=whatsapp:+5511999999999   # Your verified WhatsApp number

# Monitoring Configuration
MONITOR_URL=https://example.com/inscricoes
CHECK_INTERVAL=15   # Interval in seconds

```
## 🔑 Getting Twilio Credentials:

I- Create a free account on Twilio
.

II- Activate the WhatsApp Sandbox.

III- Copy your Account SID and Auth Token from the Twilio Console.

IV- Configure TWILIO_FROM with the sandbox number (+14155238886).

V- Verify your own WhatsApp number in the sandbox and use it as TWILIO_TO.

## ▶️ Usage

Run the monitor:
```
go run main.go
```

You should see logs like:
```
2025/09/17 21:08:26 ⚡ Inscrições abertas!
2025/09/17 21:08:26 Notificação enviada com sucesso para whatsapp:+5511999999999!
```

## 🚀 Build and Run

To build the binary:

```
go build -o go-site-watcher
```

Run it directly:
```
./go-site-watcher
```

## 📂 Project Structure
```
go-site-watcher/
├── main.go        # Entry point
├── go.mod         # Go modules file
├── .env.example   # Example environment configuration
└── README.md      # Project documentation
```