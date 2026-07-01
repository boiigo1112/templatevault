# TemplateVault

Premium Web Template Marketplace — Full-stack Go backend with beautiful dark UI.

![Go](https://img.shields.io/badge/Go-00ADD8?style=flat&logo=go&logoColor=white)
![SQLite](https://img.shields.io/badge/SQLite-003B57?style=flat&logo=sqlite&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-green)

## 🚀 Features

### Customer Features
- **Browse & Search** — 10 premium templates across 6 categories
- **Shopping Cart** — Add/remove items, quantity management
- **Checkout** — PromptPay QR payment integration
- **Order History** — View all past orders with status
- **Digital Downloads** — Secure download tokens for purchased templates
- **User Profile** — Edit display name, email, view stats
- **Account Settings** — Change password, manage account

### Authentication
- **Email/Password** — Traditional registration & login
- **Google OAuth** — One-click sign-in with Google
- **GitHub OAuth** — One-click sign-in with GitHub
- **JWT Tokens** — Secure session management

### Admin Features
- **Dashboard** — Revenue stats, order counts, user metrics
- **Order Management** — View all orders, mark as paid
- **Product Management** — View all products with sales data

### UI/UX
- **Dark Theme** — Premium glassmorphism design
- **Responsive** — Works on desktop, tablet, mobile
- **Smooth Animations** — 150-300ms transitions
- **Inter Font** — Clean, modern typography

## 📁 Project Structure

```
template-marketplace/
├── backend/
│   ├── main.go          # Go/Gin backend (880+ lines)
│   ├── go.mod           # Go module dependencies
│   └── go.sum           # Dependency checksums
├── dist/                # Frontend (17 HTML pages)
│   ├── index.html       # Homepage with featured templates
│   ├── login.html       # Login with OAuth buttons
│   ├── register.html    # Registration with password strength
│   ├── dashboard.html   # Member dashboard
│   ├── profile.html     # User profile management
│   ├── settings.html    # Account settings
│   ├── product.html     # Product detail page
│   ├── cart.html        # Shopping cart
│   ├── checkout.html    # Checkout with PromptPay
│   ├── orders.html      # Order history + downloads
│   ├── admin.html       # Admin dashboard
│   ├── forgot-password.html
│   ├── terms.html       # Terms of Service
│   ├── privacy.html     # Privacy Policy
│   ├── contact.html     # Contact Us
│   ├── faq.html         # FAQ with accordion
│   ├── 404.html         # Page not found
│   └── nav.js           # Shared navigation script
├── Caddyfile            # Reverse proxy config
└── README.md
```

## 🛠 Tech Stack

| Layer | Technology |
|-------|-----------|
| Backend | Go 1.21 + Gin framework |
| Database | SQLite (modernc.org/sqlite - pure Go) |
| Auth | JWT + bcrypt + OAuth 2.0 |
| Frontend | Vanilla HTML/CSS/JS |
| Proxy | Caddy reverse proxy |
| Payment | PromptPay QR integration |

## ⚡ Quick Start

### Prerequisites
- Go 1.21+
- Caddy (optional, for reverse proxy)

### 1. Build & Run

```bash
cd backend
go build -o templatevault main.go
./templatevault
```

Server runs on `http://localhost:8080`

### 2. With Caddy (Production)

```bash
# Install Caddy
sudo apt install caddy

# Copy Caddyfile
sudo cp Caddyfile /etc/caddy/Caddyfile

# Restart Caddy
sudo systemctl restart caddy
```

Site available at `http://your-domain:8888`

### 3. Environment Variables (Optional)

```bash
# OAuth (optional)
export GOOGLE_CLIENT_ID="your-google-client-id"
export GITHUB_CLIENT_ID="your-github-client-id"
```

## 🔐 Demo Accounts

| Role | Username | Password |
|------|----------|----------|
| Admin | `admin` | `admin123` |
| Customer | `demo` | `demo123` |

## 📡 API Endpoints

### Auth
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/auth/register` | Register new user |
| POST | `/api/auth/login` | Login |
| GET | `/api/auth/me` | Get current user |
| PUT | `/api/auth/me` | Update profile |
| PUT | `/api/auth/password` | Change password |
| POST | `/api/auth/forgot-password` | Forgot password |
| GET | `/api/auth/oauth-config` | Get OAuth config |

### Products
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/products` | List all products |
| GET | `/api/products/:slug` | Get product detail |

### Cart
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/cart` | Add to cart |
| GET | `/api/cart` | View cart |
| DELETE | `/api/cart/:id` | Remove from cart |

### Orders
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/orders` | Create order |
| GET | `/api/orders` | View orders |
| PUT | `/api/orders/:id/pay` | Mark as paid (admin) |

### Downloads
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/download/:token` | Download purchased template |

## 🎨 Design System

- **Background**: #0B0F19 (deep dark)
- **Cards**: rgba(17,24,39,0.6) with backdrop-filter blur
- **Accent**: #DC2626 (red)
- **Text**: #F8FAFC (primary), #94A3B8 (muted)
- **Font**: Inter (Google Fonts)
- **Radius**: 20px (cards), 12px (buttons)
- **Animations**: 150-300ms cubic-bezier transitions

## 📦 Deployment

### VPS (Recommended)
```bash
# Build
cd backend && go build -o templatevault main.go

# Run with systemd
sudo tee /etc/systemd/system/templatevault.service <<EOF
[Unit]
Description=TemplateVault Backend
After=network.target

[Service]
ExecStart=/root/template-marketplace/backend/templatevault
WorkingDirectory=/root/template-marketplace/backend
Restart=always

[Install]
WantedBy=multi-user.target
EOF

sudo systemctl enable templatevault
sudo systemctl start templatevault
```

### Docker (Coming Soon)
```bash
docker build -t templatevault .
docker run -p 8080:8080 templatevault
```

## 🤝 Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 💬 Support

- **Email**: support@templatevault.com
- **GitHub**: [Issues](https://github.com/boiigo1112/templatevault/issues)

---

Built with ❤️ by [boiigo1112](https://github.com/boiigo1112)
