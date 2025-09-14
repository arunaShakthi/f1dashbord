# 🏁 Formula 1 Dashboard

A modern, real-time web application for Formula 1 race data visualization and analytics.

## 🚀 Features

- **Real-time Race Data**: Live timing, positions, and sector times
- **Interactive Visualizations**: Lap time charts, telemetry graphs, and performance analytics
- **Weather-Adaptive UI**: Dynamic themes based on track conditions
- **Responsive Design**: Mobile-friendly interface with collapsible navigation
- **Comprehensive Standings**: Driver and constructor standings with team branding

## 🛠️ Tech Stack

### Frontend
- **Next.js 14** with TypeScript
- **TailwindCSS** for styling
- **Framer Motion** for animations
- **Recharts** for data visualization
- **Radix UI** for accessible components

### Backend
- **Go (Golang)** with Gin framework
- **PostgreSQL** for data storage
- **Redis** for caching
- **RESTful API** with WebSocket support

### Data Integration
- **FastF1** Python library for F1 data
- **Flask** for Python service
- **Real-time data** processing and caching

## 📁 Project Structure

```
f1dashbord/
├── frontend/                 # Next.js frontend application
│   ├── src/
│   │   ├── app/             # App router pages
│   │   ├── components/      # Reusable UI components
│   │   ├── lib/            # Utility functions
│   │   └── types/          # TypeScript type definitions
│   ├── public/             # Static assets
│   └── Dockerfile
├── backend/                 # Go backend API
│   ├── cmd/server/         # Application entry point
│   ├── internal/           # Private application code
│   │   ├── handlers/       # HTTP handlers
│   │   ├── models/         # Data models
│   │   ├── services/       # Business logic
│   │   └── middleware/     # HTTP middleware
│   ├── pkg/                # Public library code
│   └── Dockerfile
├── python-service/         # FastF1 data service
│   ├── app.py             # Flask application
│   ├── requirements.txt   # Python dependencies
│   └── Dockerfile
├── docker-compose.yml     # Development environment
└── README.md
```

## 🚀 Quick Start

### Prerequisites

- Node.js 18+
- Go 1.21+
- Python 3.11+
- Docker & Docker Compose

### Development Setup

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd f1dashbord
   ```

2. **Start with Docker Compose**
   ```bash
   docker-compose up -d
   ```

3. **Or run services individually**

   **Frontend:**
   ```bash
   cd frontend
   npm install
   npm run dev
   ```

   **Backend:**
   ```bash
   cd backend
   go mod tidy
   go run cmd/server/main.go
   ```

   **Python Service:**
   ```bash
   cd python-service
   pip install -r requirements.txt
   python app.py
   ```

### Environment Configuration

Copy `env.example` to `.env` and configure your environment variables:

```bash
cp env.example .env
```

## 🌐 API Endpoints

### Race Data
- `GET /api/v1/races` - List available races
- `GET /api/v1/races/{id}/overview` - Race overview and weather
- `GET /api/v1/races/{id}/laptimes` - Lap time data
- `GET /api/v1/races/{id}/telemetry` - Telemetry data

### Standings
- `GET /api/v1/races/{id}/drivers` - Driver standings
- `GET /api/v1/races/{id}/constructors` - Constructor standings

### Health Check
- `GET /health` - Service health status

## 🎨 Theme System

The application features a weather-adaptive theme system:

- **☀️ Sunny**: Bright, energetic yellow/orange gradients
- **☁️ Cloudy**: Muted gray/blue tones
- **🌧️ Rainy**: Dark blues with animated raindrop effects
- **🌙 Night**: Deep dark with glowing neon accents

## 🧪 Development

### Running Tests

```bash
# Frontend tests
cd frontend
npm run test

# Backend tests
cd backend
go test ./...

# Python service tests
cd python-service
python -m pytest
```

### Code Quality

```bash
# Frontend linting
cd frontend
npm run lint

# Backend formatting
cd backend
go fmt ./...
go vet ./...
```

## 🚀 Deployment

### Production Build

```bash
# Build all services
docker-compose -f docker-compose.prod.yml build

# Deploy
docker-compose -f docker-compose.prod.yml up -d
```

### Environment Variables

Configure production environment variables for:
- Database connection
- Redis configuration
- API keys and secrets
- CORS origins

## 📊 Performance

- **Lighthouse Score**: 90+ for Performance, Accessibility, Best Practices
- **API Response Time**: < 200ms for cached data
- **Real-time Latency**: < 1s for live updates
- **Bundle Size**: < 500KB initial load

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## 📄 License

This project is licensed under the MIT License.

## 🙏 Acknowledgments

- [FastF1](https://github.com/theOehrly/Fast-F1) for Formula 1 data
- [Formula 1](https://www.formula1.com/) for official data
- [Next.js](https://nextjs.org/) and [Gin](https://gin-gonic.com/) communities

---

**Built with ❤️ for Formula 1 fans**
